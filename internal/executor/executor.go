package executor

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/theDeemoonn/DevOrchestrator/internal/platform"
)

// ExecOptions configures execution concurrency, dry-run mode, and progress hooks.
type ExecOptions struct {
	Concurrency int
	DryRun      bool
	OnStart     func(step Step)
	OnFinish    func(res StepResult)
	OnLine      func(toolID, stream, line string)
}

// StepResult records the execution result of one Step.
type StepResult struct {
	Step     Step          `json:"-"`
	ToolID   string        `json:"tool_id"`
	ToolName string        `json:"tool_name"`
	Status   StepStatus    `json:"status"`
	Commands []string      `json:"commands,omitempty"`
	Duration time.Duration `json:"duration"`
	Reason   string        `json:"reason,omitempty"`
	Error    string        `json:"error,omitempty"`
}

// Report aggregates results from executing a Plan.
type Report struct {
	Action           platform.Action `json:"action"`
	PreCommands      []string        `json:"pre_commands,omitempty"`
	PreError         string          `json:"pre_error,omitempty"`
	Installed        []StepResult    `json:"installed,omitempty"`
	Updated          []StepResult    `json:"updated,omitempty"`
	Uninstalled      []StepResult    `json:"uninstalled,omitempty"`
	AlreadyInstalled []StepResult    `json:"already_installed,omitempty"`
	Skipped          []StepResult    `json:"skipped,omitempty"`
	DryRun           []StepResult    `json:"dry_run,omitempty"`
	Unsupported      []StepResult    `json:"unsupported,omitempty"`
	Failed           []StepResult    `json:"failed,omitempty"`
	Duration         time.Duration   `json:"duration"`
}

// HasErrors returns true if any pre-command or step failed.
func (r *Report) HasErrors() bool {
	return r.PreError != "" || len(r.Failed) > 0
}

// Execute runs all waves in order, parallelizing independent steps inside each wave
// while serializing steps that share the same LockGroup (e.g. pm:apt, go, npm, uv, cargo).
func Execute(ctx context.Context, plan *Plan, runner Runner, opts ExecOptions) *Report {
	startAll := time.Now()
	rep := &Report{
		Action:      plan.Action,
		PreCommands: append([]string(nil), plan.PreCommands...),
	}
	if opts.Concurrency <= 0 {
		opts.Concurrency = 4
	}
	if runner == nil {
		runner = SystemRunner{}
	}

	// Execute one-time pre-commands (e.g. `sudo apt-get update`).
	if !opts.DryRun {
		for _, cmd := range plan.PreCommands {
			if _, err := runner.Run(ctx, CommandSpec{
				Command: cmd,
				Env:     plan.Env,
				OnLine: func(stream, line string) {
					if opts.OnLine != nil {
						opts.OnLine("pre", stream, line)
					}
				},
			}); err != nil {
				rep.PreError = fmt.Sprintf("%s: %v", cmd, err)
				break
			}
		}
	}

	var lockMu sync.Mutex
	locks := make(map[string]*sync.Mutex)
	getLock := func(group string) *sync.Mutex {
		if group == "" {
			return nil
		}
		lockMu.Lock()
		defer lockMu.Unlock()
		m, ok := locks[group]
		if !ok {
			m = &sync.Mutex{}
			locks[group] = m
		}
		return m
	}

	var cbMu sync.Mutex
	var failedIDs sync.Map

	for _, wave := range plan.Waves {
		waveResults := make([]StepResult, len(wave))
		sem := make(chan struct{}, opts.Concurrency)
		var wg sync.WaitGroup

		for idx, step := range wave {
			idx, step := idx, step
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				stepOpts := opts
				if opts.OnStart != nil {
					origStart := opts.OnStart
					stepOpts.OnStart = func(s Step) {
						cbMu.Lock()
						defer cbMu.Unlock()
						origStart(s)
					}
				}
				if opts.OnLine != nil {
					origLine := opts.OnLine
					stepOpts.OnLine = func(toolID, stream, line string) {
						cbMu.Lock()
						defer cbMu.Unlock()
						origLine(toolID, stream, line)
					}
				}

				res := runStep(ctx, plan.Action, plan.Env, step, runner, stepOpts, getLock, &failedIDs)
				waveResults[idx] = res
				if res.Status == StatusFailed {
					failedIDs.Store(step.Tool.ID, true)
				}
				if opts.OnFinish != nil {
					cbMu.Lock()
					opts.OnFinish(res)
					cbMu.Unlock()
				}
			}()
		}
		wg.Wait()

		for _, res := range waveResults {
			switch res.Status {
			case StatusInstalled:
				rep.Installed = append(rep.Installed, res)
			case StatusUpdated:
				rep.Updated = append(rep.Updated, res)
			case StatusUninstalled:
				rep.Uninstalled = append(rep.Uninstalled, res)
			case StatusAlreadyInstalled:
				rep.AlreadyInstalled = append(rep.AlreadyInstalled, res)
			case StatusDryRun:
				rep.DryRun = append(rep.DryRun, res)
			case StatusUnsupported:
				rep.Unsupported = append(rep.Unsupported, res)
			case StatusFailed:
				rep.Failed = append(rep.Failed, res)
			default:
				rep.Skipped = append(rep.Skipped, res)
			}
		}
	}

	rep.Duration = time.Since(startAll)
	return rep
}

func runStep(
	ctx context.Context,
	action platform.Action,
	env platform.Env,
	step Step,
	runner Runner,
	opts ExecOptions,
	getLock func(string) *sync.Mutex,
	failedIDs *sync.Map,
) StepResult {
	start := time.Now()
	res := StepResult{
		Step:     step,
		ToolID:   step.Tool.ID,
		ToolName: step.Tool.Name,
		Status:   step.Status,
		Reason:   step.Reason,
		Commands: append(append([]string(nil), step.Commands...), step.PostInstall...),
	}

	if opts.OnStart != nil {
		opts.OnStart(step)
	}

	switch step.Status {
	case StatusAlreadyInstalled, StatusNotInstalled, StatusUnsupported, StatusSkipped:
		res.Duration = time.Since(start)
		return res
	}

	// Skip steps whose prerequisites failed.
	for _, dep := range step.DependsOn {
		if _, failed := failedIDs.Load(dep); failed {
			res.Status = StatusSkipped
			res.Reason = fmt.Sprintf("prerequisite %q failed", dep)
			res.Duration = time.Since(start)
			return res
		}
	}

	if opts.DryRun {
		for _, cmd := range res.Commands {
			_, _ = runner.Run(ctx, CommandSpec{Command: cmd, Env: env})
		}
		res.Status = StatusDryRun
		res.Duration = time.Since(start)
		return res
	}

	if err := ctx.Err(); err != nil {
		res.Status = StatusFailed
		res.Error = err.Error()
		res.Duration = time.Since(start)
		return res
	}

	if m := getLock(step.LockGroup); m != nil {
		m.Lock()
		defer m.Unlock()
	}

	for _, cmd := range step.Commands {
		if _, err := runner.Run(ctx, CommandSpec{
			Command: cmd,
			Env:     env,
			OnLine: func(stream, line string) {
				if opts.OnLine != nil {
					opts.OnLine(step.Tool.ID, stream, line)
				}
			},
		}); err != nil {
			res.Status = StatusFailed
			res.Error = err.Error()
			res.Duration = time.Since(start)
			return res
		}
	}

	for _, post := range step.PostInstall {
		if _, err := runner.Run(ctx, CommandSpec{
			Command: post,
			Env:     env,
			OnLine: func(stream, line string) {
				if opts.OnLine != nil {
					opts.OnLine(step.Tool.ID, stream, line)
				}
			},
		}); err != nil {
			res.Status = StatusFailed
			res.Error = fmt.Sprintf("post-install: %v", err)
			res.Duration = time.Since(start)
			return res
		}
	}

	switch action {
	case platform.ActionInstall:
		res.Status = StatusInstalled
	case platform.ActionUpdate:
		res.Status = StatusUpdated
	case platform.ActionUninstall:
		res.Status = StatusUninstalled
	}
	res.Duration = time.Since(start)
	return res
}
