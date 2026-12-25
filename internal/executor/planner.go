package executor

import (
	"fmt"
	"os"
	"sort"

	"github.com/theDeemoonn/DevOrchestrator/internal/catalog"
	"github.com/theDeemoonn/DevOrchestrator/internal/platform"
)

// StepStatus describes the planned or final status of a tool step.
type StepStatus string

const (
	StatusPending          StepStatus = "pending"
	StatusAlreadyInstalled StepStatus = "already-installed"
	StatusNotInstalled     StepStatus = "not-installed"
	StatusUnsupported      StepStatus = "unsupported"
	StatusInstalled        StepStatus = "installed"
	StatusUpdated          StepStatus = "updated"
	StatusUninstalled      StepStatus = "uninstalled"
	StatusDryRun           StepStatus = "dry-run"
	StatusSkipped          StepStatus = "skipped"
	StatusFailed           StepStatus = "failed"
)

// PlanOptions controls how BuildPlan constructs waves.
type PlanOptions struct {
	Force  bool
	DryRun bool
}

// Step represents a single tool operation inside an execution wave.
type Step struct {
	Tool        catalog.Tool
	Status      StepStatus
	Reason      string
	Commands    []string
	PostInstall []string
	UsesPM      platform.PackageManager
	LockGroup   string
	DependsOn   []string
	Wave        int
	AutoAdded   bool
}

// Plan holds pre-commands and topologically ordered execution waves.
type Plan struct {
	Action      platform.Action
	Env         platform.Env
	PreCommands []string
	Waves       [][]Step
}

// AllSteps flattens waves in execution order.
func (p *Plan) AllSteps() []Step {
	var out []Step
	for _, w := range p.Waves {
		out = append(out, w...)
	}
	return out
}

// IsToolInstalled checks whether a tool exists via CheckBin or CheckPaths.
func IsToolInstalled(env platform.Env, tool catalog.Tool) bool {
	if tool.CheckBin != "" {
		if _, ok := platform.FindBinary(env, tool.CheckBin); ok {
			return true
		}
	}
	stat := env.Stat
	if stat == nil {
		stat = os.Stat
	}
	for _, raw := range tool.CheckPaths[env.OS] {
		expanded := platform.ExpandPath(env, raw)
		if expanded == "" {
			continue
		}
		if _, err := stat(expanded); err == nil {
			return true
		}
	}
	return false
}

// BuildPlan resolves prerequisites, checks installation state, and groups steps into topological waves.
func BuildPlan(cat *catalog.Catalog, env platform.Env, action platform.Action, requestedIDs []string, opts PlanOptions) (*Plan, error) {
	requested := make(map[string]bool)
	included := make(map[string]bool)
	autoAdded := make(map[string]bool)
	depsMap := make(map[string][]string)

	var resolve func(id string, isAuto bool) error
	resolve = func(id string, isAuto bool) error {
		tool, ok := cat.Tool(id)
		if !ok {
			return fmt.Errorf("unknown tool %q", id)
		}
		if !isAuto {
			requested[id] = true
			autoAdded[id] = false
		}
		if included[id] {
			return nil
		}
		included[id] = true
		if isAuto && !requested[id] {
			autoAdded[id] = true
		}

		if action == platform.ActionInstall {
			reqs := tool.RequirementsForOS(env.OS)
			depsMap[id] = reqs
			for _, req := range reqs {
				if err := resolve(req, true); err != nil {
					return err
				}
			}
		}
		return nil
	}

	for _, id := range catalog.UniqueStrings(requestedIDs) {
		if err := resolve(id, false); err != nil {
			return nil, err
		}
	}

	// Build step metadata for every included tool.
	stepsByID := make(map[string]Step, len(included))
	needsAptUpdate := false
	for id := range included {
		tool, _ := cat.Tool(id)
		installed := IsToolInstalled(env, tool)
		resolved := cat.ResolveStrategy(tool, env, action)

		step := Step{
			Tool:        tool,
			Status:      StatusPending,
			Commands:    resolved.Commands,
			PostInstall: resolved.PostInstall,
			UsesPM:      resolved.UsesPM,
			LockGroup:   resolved.LockGroup,
			DependsOn:   depsMap[id],
			AutoAdded:   autoAdded[id],
		}

		switch action {
		case platform.ActionInstall:
			if installed && !opts.Force {
				step.Status = StatusAlreadyInstalled
				step.Reason = "already installed"
			} else if !resolved.Supported {
				step.Status = StatusUnsupported
				step.Reason = resolved.UnsupportedMsg
			} else if resolved.UsesPM == platform.PMApt {
				needsAptUpdate = true
			}
		case platform.ActionUpdate:
			if !installed {
				step.Status = StatusNotInstalled
				step.Reason = "not installed"
			} else if !resolved.Supported {
				step.Status = StatusUnsupported
				step.Reason = resolved.UnsupportedMsg
			}
		case platform.ActionUninstall:
			if !installed {
				step.Status = StatusNotInstalled
				step.Reason = "not installed"
			} else if !resolved.Supported {
				step.Status = StatusUnsupported
				step.Reason = resolved.UnsupportedMsg
			}
		}
		stepsByID[id] = step
	}

	waves, err := topologicalWaves(included, depsMap, stepsByID)
	if err != nil {
		return nil, err
	}

	plan := &Plan{
		Action: action,
		Env:    env,
		Waves:  waves,
	}
	if action == platform.ActionInstall && needsAptUpdate {
		if pre := platform.PMPreInstallCommand(env); pre != "" {
			plan.PreCommands = append(plan.PreCommands, pre)
		}
	}
	return plan, nil
}

// topologicalWaves computes execution waves using Kahn's algorithm.
func topologicalWaves(included map[string]bool, depsMap map[string][]string, stepsByID map[string]Step) ([][]Step, error) {
	if len(included) == 0 {
		return nil, nil
	}

	inDegree := make(map[string]int, len(included))
	dependents := make(map[string][]string, len(included))
	for id := range included {
		inDegree[id] = 0
	}
	for id := range included {
		for _, dep := range depsMap[id] {
			if !included[dep] {
				continue
			}
			inDegree[id]++
			dependents[dep] = append(dependents[dep], id)
		}
	}

	var current []string
	for id, deg := range inDegree {
		if deg == 0 {
			current = append(current, id)
		}
	}
	sort.Strings(current)

	var waves [][]Step
	processed := 0
	waveIdx := 0

	for len(current) > 0 {
		wave := make([]Step, 0, len(current))
		var next []string
		for _, id := range current {
			step := stepsByID[id]
			step.Wave = waveIdx
			wave = append(wave, step)
			processed++
			for _, dep := range dependents[id] {
				inDegree[dep]--
				if inDegree[dep] == 0 {
					next = append(next, dep)
				}
			}
		}
		sort.Strings(next)
		waves = append(waves, wave)
		current = next
		waveIdx++
	}

	if processed != len(included) {
		return nil, fmt.Errorf("dependency cycle detected in execution plan")
	}
	return waves, nil
}
