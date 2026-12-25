package executor

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/theDeemoonn/DevOrchestrator/internal/catalog"
	"github.com/theDeemoonn/DevOrchestrator/internal/platform"
)

type fakeRunner struct {
	mu      sync.Mutex
	calls   []string
	failFor string
	active  map[string]*atomic.Int32
	maxSeen map[string]*atomic.Int32
	delay   time.Duration
}

func (f *fakeRunner) Run(_ context.Context, spec CommandSpec) (string, error) {
	f.mu.Lock()
	f.calls = append(f.calls, spec.Command)
	fail := f.failFor != "" && strings.Contains(spec.Command, f.failFor)
	var group string
	if strings.Contains(spec.Command, "apt-get install") {
		group = "pm:apt"
	} else if strings.Contains(spec.Command, "go install") {
		group = "go"
	}
	var act, mx *atomic.Int32
	if group != "" && f.active != nil {
		act = f.active[group]
		mx = f.maxSeen[group]
	}
	f.mu.Unlock()

	if act != nil {
		cur := act.Add(1)
		for {
			prev := mx.Load()
			if cur <= prev || mx.CompareAndSwap(prev, cur) {
				break
			}
		}
		defer act.Add(-1)
	}
	if f.delay > 0 {
		time.Sleep(f.delay)
	}
	if fail {
		return "boom", errors.New("exit status 1")
	}
	return "ok", nil
}

func emptyEnv(pm platform.PackageManager) platform.Env {
	return platform.Env{
		OS:             platform.OSLinux,
		PackageManager: pm,
		LookPath:       func(string) (string, error) { return "", os.ErrNotExist },
		Stat:           func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
	}
}

func TestBuildPlanWavesAndPrerequisites(t *testing.T) {
	cat := catalog.Default()
	env := emptyEnv(platform.PMApt)

	plan, err := BuildPlan(cat, env, platform.ActionInstall, []string{"gopls", "ruff", "pi", "gopls"}, PlanOptions{})
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}
	if len(plan.PreCommands) != 1 || plan.PreCommands[0] != "sudo apt-get update" {
		t.Fatalf("expected apt-get update pre-command, got %v", plan.PreCommands)
	}

	waveOf := make(map[string]int)
	for wi, w := range plan.Waves {
		for _, s := range w {
			if _, dup := waveOf[s.Tool.ID]; dup {
				t.Fatalf("duplicate tool %s in plan", s.Tool.ID)
			}
			waveOf[s.Tool.ID] = wi
		}
	}

	assertBefore := func(prereq, target string) {
		pw, ok1 := waveOf[prereq]
		tw, ok2 := waveOf[target]
		if !ok1 || !ok2 {
			t.Fatalf("missing %s (%v) or %s (%v) in plan %v", prereq, ok1, target, ok2, waveOf)
		}
		if pw >= tw {
			t.Fatalf("expected %s (wave %d) before %s (wave %d)", prereq, pw, target, tw)
		}
	}

	assertBefore("go", "gopls")
	assertBefore("uv", "ruff")
	assertBefore("node", "pi")
}

func TestAlreadyInstalledAndForce(t *testing.T) {
	cat := catalog.Default()
	env := platform.Env{
		OS:             platform.OSLinux,
		PackageManager: platform.PMApt,
		LookPath: func(bin string) (string, error) {
			if bin == "git" {
				return "/usr/bin/git", nil
			}
			return "", os.ErrNotExist
		},
		Stat: func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
	}

	plan, err := BuildPlan(cat, env, platform.ActionInstall, []string{"git"}, PlanOptions{Force: false})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.PreCommands) != 0 {
		t.Fatalf("expected no apt update when nothing needs install, got %v", plan.PreCommands)
	}
	rep := Execute(context.Background(), plan, &fakeRunner{}, ExecOptions{})
	if len(rep.AlreadyInstalled) != 1 || len(rep.Installed) != 0 {
		t.Fatalf("expected git already installed, got %+v", rep)
	}

	planForce, err := BuildPlan(cat, env, platform.ActionInstall, []string{"git"}, PlanOptions{Force: true})
	if err != nil {
		t.Fatal(err)
	}
	r := &fakeRunner{}
	repForce := Execute(context.Background(), planForce, r, ExecOptions{})
	if len(repForce.Installed) != 1 {
		t.Fatalf("expected git reinstalled with force, got %+v", repForce)
	}
}

func TestLockGroupSerializationAndFailurePropagation(t *testing.T) {
	cat := catalog.Default()
	env := emptyEnv(platform.PMApt)

	// Concurrently install multiple apt packages and verify pm:apt max concurrency == 1.
	plan, err := BuildPlan(cat, env, platform.ActionInstall, []string{"git", "jq", "curl", "fzf"}, PlanOptions{})
	if err != nil {
		t.Fatal(err)
	}
	r := &fakeRunner{
		active:  map[string]*atomic.Int32{"pm:apt": {}, "go": {}},
		maxSeen: map[string]*atomic.Int32{"pm:apt": {}, "go": {}},
		delay:   15 * time.Millisecond,
	}
	rep := Execute(context.Background(), plan, r, ExecOptions{Concurrency: 4})
	if rep.HasErrors() || len(rep.Installed) != 4 {
		t.Fatalf("expected 4 installed without errors, got %+v", rep)
	}
	if got := r.maxSeen["pm:apt"].Load(); got > 1 {
		t.Fatalf("expected pm:apt lock group serialized (max=1), got %d", got)
	}

	// Failure in prerequisite skips dependent step.
	depPlan, err := BuildPlan(cat, env, platform.ActionInstall, []string{"gopls"}, PlanOptions{})
	if err != nil {
		t.Fatal(err)
	}
	failRunner := &fakeRunner{failFor: "golang-go"}
	failRep := Execute(context.Background(), depPlan, failRunner, ExecOptions{Concurrency: 2})
	if len(failRep.Failed) != 1 || failRep.Failed[0].ToolID != "go" {
		t.Fatalf("expected go to fail, got %+v", failRep)
	}
	if len(failRep.Skipped) != 1 || failRep.Skipped[0].ToolID != "gopls" {
		t.Fatalf("expected gopls to be skipped, got %+v", failRep)
	}
}

func TestDryRunHasNoSideEffects(t *testing.T) {
	cat := catalog.Default()
	env := emptyEnv(platform.PMApt)
	plan, err := BuildPlan(cat, env, platform.ActionInstall, []string{"rex", "zed", "claude-code"}, PlanOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	dr := &DryRunRunner{}
	rep := Execute(context.Background(), plan, dr, ExecOptions{DryRun: true})
	if len(rep.DryRun) != 3 || len(rep.Installed) != 0 {
		t.Fatalf("unexpected dry-run report: %+v", rep)
	}
	if len(dr.Recorded()) == 0 {
		t.Fatalf("expected dry-run commands to be recorded")
	}
}
