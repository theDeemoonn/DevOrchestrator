package cli

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"github.com/theDeemoonn/DevOrchestrator/internal/catalog"
	"github.com/theDeemoonn/DevOrchestrator/internal/editors"
	"github.com/theDeemoonn/DevOrchestrator/internal/executor"
	"github.com/theDeemoonn/DevOrchestrator/internal/platform"
	"github.com/theDeemoonn/DevOrchestrator/internal/ui"
)

type lifecycleFlags struct {
	stacks          string
	editors         string
	terminals       string
	agents          string
	harnesses       string
	tools           string
	all             bool
	includeOptional bool
	withPlugins     bool
	noPlugins       bool
	rexSkills       bool
	rexSkillsSet    bool
	rexPlugins      string
	zedExtensions   string
	dryRun          bool
	force           bool
	yes             bool
	concurrency     int
}

func (a *App) cmdLifecycle(ctx context.Context, action platform.Action, args []string) int {
	fs := flag.NewFlagSet(string(action), flag.ContinueOnError)
	fs.SetOutput(a.Stderr)

	var fl lifecycleFlags
	fs.StringVar(&fl.stacks, "stack", "", "comma-separated stack IDs (e.g. go,python,frontend)")
	fs.StringVar(&fl.stacks, "s", "", "alias for --stack")
	fs.StringVar(&fl.editors, "editor", "", "comma-separated editors/IDEs (e.g. zed,vscode,neovim)")
	fs.StringVar(&fl.editors, "e", "", "alias for --editor")
	fs.StringVar(&fl.terminals, "terminal", "", "comma-separated terminals/shells (e.g. rex,starship)")
	fs.StringVar(&fl.terminals, "t", "", "alias for --terminal")
	fs.StringVar(&fl.agents, "agents", "", "AI coding agents: comma list, 'all', or 'recommended'")
	fs.StringVar(&fl.agents, "a", "", "alias for --agents")
	fs.StringVar(&fl.harnesses, "harnesses", "", "AI agent harnesses: comma list or 'all'")
	fs.StringVar(&fl.tools, "tools", "", "comma-separated individual tool IDs")
	fs.BoolVar(&fl.all, "all", false, "include all tools in selected stacks (or entire catalog if no stack specified)")
	fs.BoolVar(&fl.includeOptional, "optional", false, "include optional tools for selected stacks")
	fs.BoolVar(&fl.withPlugins, "with-plugins", true, "auto-sync editor/Rex plugins after install")
	fs.BoolVar(&fl.noPlugins, "no-plugins", false, "disable automatic plugin syncing")
	fs.Func("rex-skills", "run `rex skill setup` when Rex is selected (true/false)", func(val string) error {
		fl.rexSkillsSet = true
		switch strings.ToLower(val) {
		case "", "true", "1", "yes":
			fl.rexSkills = true
		case "false", "0", "no":
			fl.rexSkills = false
		default:
			return fmt.Errorf("invalid boolean for --rex-skills: %q", val)
		}
		return nil
	})
	fs.StringVar(&fl.rexPlugins, "rex-plugins", "", "comma-separated Rex plugin IDs (e.g. rex-open,rex-extensions)")
	fs.StringVar(&fl.zedExtensions, "zed-extensions", "", "extra Zed extension IDs (comma-separated)")
	fs.BoolVar(&fl.dryRun, "dry-run", false, "print plan and commands without making changes")
	fs.BoolVar(&fl.dryRun, "n", false, "alias for --dry-run")
	fs.BoolVar(&fl.force, "force", false, "reinstall already-installed tools and overwrite explicit false Zed extension entries")
	fs.BoolVar(&fl.yes, "yes", false, "skip confirmation prompt")
	fs.BoolVar(&fl.yes, "y", false, "alias for --yes")
	fs.IntVar(&fl.concurrency, "concurrency", 4, "max parallel operations per wave")
	fs.IntVar(&fl.concurrency, "j", 4, "alias for --concurrency")

	// Allow bare `--rex-skills` without `=true`.
	normalized := normalizeBoolFlag(args, "--rex-skills")
	if err := fs.Parse(normalized); err != nil {
		return 2
	}

	stackIDs := splitCSV(fl.stacks)
	editorIDs := splitCSV(fl.editors)
	terminalIDs := splitCSV(fl.terminals)
	extraToolIDs := splitCSV(fl.tools)
	rexPluginIDs := splitCSV(fl.rexPlugins)
	zedExtra := splitCSV(fl.zedExtensions)

	// Validate stack IDs.
	for _, sid := range stackIDs {
		if _, ok := a.Catalog.Stack(sid); !ok {
			fmt.Fprintf(a.Stderr, "Error: unknown stack %q (run 'devorchestrator list stacks')\n", sid)
			return 2
		}
	}

	// Expand agents selector.
	var agentIDs []string
	switch strings.ToLower(strings.TrimSpace(fl.agents)) {
	case "":
	case "all":
		for _, t := range a.Catalog.ListAgents() {
			agentIDs = append(agentIDs, t.ID)
		}
	case "recommended":
		agentIDs = []string{"claude-code", "codex", "opencode"}
	default:
		agentIDs = splitCSV(fl.agents)
	}

	// Expand harnesses selector.
	var harnessIDs []string
	switch strings.ToLower(strings.TrimSpace(fl.harnesses)) {
	case "":
	case "all":
		for _, t := range a.Catalog.ListHarnesses() {
			harnessIDs = append(harnessIDs, t.ID)
		}
	default:
		harnessIDs = splitCSV(fl.harnesses)
	}

	// Collect requested tool IDs.
	var requested []string
	if fl.all && len(stackIDs) == 0 && len(editorIDs) == 0 && len(terminalIDs) == 0 &&
		len(agentIDs) == 0 && len(harnessIDs) == 0 && len(extraToolIDs) == 0 {
		for _, t := range a.Catalog.ListTools() {
			requested = append(requested, t.ID)
		}
	} else {
		for _, sid := range stackIDs {
			s, _ := a.Catalog.Stack(sid)
			requested = append(requested, s.CoreTools...)
			if fl.includeOptional || fl.all {
				requested = append(requested, s.OptionalTools...)
			}
		}
		requested = append(requested, terminalIDs...)
		requested = append(requested, editorIDs...)
		requested = append(requested, agentIDs...)
		requested = append(requested, harnessIDs...)
		requested = append(requested, extraToolIDs...)
	}
	requested = catalog.UniqueStrings(requested)

	if len(requested) == 0 {
		fmt.Fprintln(a.Stderr, "Error: no tools or stacks selected. Specify --stack, --editor, --terminal, --agents, --harnesses, --tools, or --all.")
		return 2
	}

	plan, err := executor.BuildPlan(a.Catalog, a.Env, action, requested, executor.PlanOptions{
		Force:  fl.force,
		DryRun: fl.dryRun,
	})
	if err != nil {
		fmt.Fprintf(a.Stderr, "Error building plan: %v\n", err)
		return 2
	}

	a.printPlan(plan, fl.dryRun)

	if !fl.yes && !fl.dryRun {
		p := ui.NewPrompter(a.Stdin, a.Stdout, a.isTTY(a.Stdin) && a.isTTY(a.Stdout))
		ok, err := p.Confirm(fmt.Sprintf("Proceed with %s?", action), true)
		if err != nil || !ok {
			fmt.Fprintln(a.Stdout, "Aborted.")
			return 0
		}
	}

	runner := a.Runner
	if fl.dryRun {
		runner = &executor.DryRunRunner{}
	}

	st := a.styler()
	rep := executor.Execute(ctx, plan, runner, executor.ExecOptions{
		Concurrency: fl.concurrency,
		DryRun:      fl.dryRun,
		OnFinish: func(res executor.StepResult) {
			switch res.Status {
			case executor.StatusInstalled, executor.StatusUpdated, executor.StatusUninstalled:
				fmt.Fprintf(a.Stdout, "  %s %s (%s)\n", st.Green("✓"), res.ToolID, res.Status)
			case executor.StatusDryRun:
				fmt.Fprintf(a.Stdout, "  %s %s %s\n", st.Cyan("~"), res.ToolID, st.Dim(strings.Join(res.Commands, " && ")))
			case executor.StatusAlreadyInstalled:
				fmt.Fprintf(a.Stdout, "  %s %s (%s)\n", st.Dim("="), res.ToolID, res.Reason)
			case executor.StatusUnsupported:
				fmt.Fprintf(a.Stdout, "  %s %s — %s\n", st.Yellow("!"), res.ToolID, res.Reason)
			case executor.StatusSkipped:
				fmt.Fprintf(a.Stdout, "  %s %s (%s)\n", st.Yellow("-"), res.ToolID, res.Reason)
			case executor.StatusFailed:
				fmt.Fprintf(a.Stdout, "  %s %s — %s\n", st.Red("✗"), res.ToolID, res.Error)
			}
		},
	})

	a.printReportSummary(rep)

	// Run post-install plugin syncing when enabled.
	syncPlugins := action == platform.ActionInstall && fl.withPlugins && !fl.noPlugins
	pluginErr := false
	if syncPlugins {
		rexSelected := contains(requested, "rex")
		zedSelected := contains(requested, "zed")
		vscodeSelected := contains(requested, "vscode")
		nvimSelected := contains(requested, "neovim")

		editRunner := func(c context.Context, cmd string) (string, error) {
			return runner.Run(c, executor.CommandSpec{Command: cmd, Env: a.Env})
		}

		if zedSelected || len(zedExtra) > 0 {
			exts := catalog.UniqueStrings(append(a.Catalog.StackZedExtensions(stackIDs), zedExtra...))
			if len(exts) > 0 {
				zRes, err := editors.SyncZedExtensions(editors.ZedSettingsPath(a.Env), exts, fl.force, fl.dryRun)
				if err != nil {
					fmt.Fprintf(a.Stderr, "Error syncing Zed extensions: %v\n", err)
					pluginErr = true
				} else {
					fmt.Fprintf(a.Stdout, "Zed extensions synced (%s): +%d added, %d updated, %d preserved\n",
						zRes.SettingsPath, len(zRes.Added), len(zRes.Updated), len(zRes.Preserved))
				}
			}
		}

		if vscodeSelected {
			exts := a.Catalog.StackVSCodeExtensions(stackIDs)
			if len(exts) > 0 {
				vRes, err := editors.SyncVSCodeExtensions(ctx, a.Env, editRunner, exts, fl.dryRun)
				if err != nil {
					fmt.Fprintf(a.Stderr, "Warning: VS Code extensions sync: %v\n", err)
					if !fl.dryRun {
						pluginErr = true
					}
				} else {
					fmt.Fprintf(a.Stdout, "VS Code extensions: %d installed, %d skipped, %d failed\n",
						len(vRes.Installed), len(vRes.Skipped), len(vRes.Failed))
				}
			}
		}

		if rexSelected || len(rexPluginIDs) > 0 {
			setupSkills := rexSelected
			if fl.rexSkillsSet {
				setupSkills = fl.rexSkills
			}
			var plugins []catalog.RexPlugin
			for _, id := range rexPluginIDs {
				p, ok := a.Catalog.RexPlugin(id)
				if !ok {
					fmt.Fprintf(a.Stderr, "Error: unknown rex plugin %q\n", id)
					return 2
				}
				plugins = append(plugins, p)
			}
			rRes, err := editors.ConfigureRex(ctx, a.Env, editRunner, editors.RexConfigOptions{
				SetupSkills:  setupSkills,
				ReloadConfig: rexSelected,
				Plugins:      plugins,
			}, fl.dryRun)
			if err != nil {
				fmt.Fprintf(a.Stderr, "Warning: Rex configuration: %v\n", err)
				pluginErr = true
			} else {
				fmt.Fprintf(a.Stdout, "Rex config (%s): updated=%t skills=%t reloaded=%t plugins=%v\n",
					rRes.ConfigPath, rRes.ConfigUpdated, rRes.SkillsConfigured, rRes.Reloaded, rRes.PluginsInstalled)
			}
		}

		if nvimSelected && !fl.dryRun {
			nRes, err := editors.InstallAstroNvim(ctx, a.Env, editRunner, fl.dryRun)
			if err != nil {
				fmt.Fprintf(a.Stderr, "Warning: AstroNvim setup: %v\n", err)
			} else {
				fmt.Fprintf(a.Stdout, "AstroNvim configured at %s\n", nRes.ConfigDir)
			}
		}
	}

	if rep.HasErrors() || pluginErr {
		return 1
	}
	return 0
}

func (a *App) printPlan(plan *executor.Plan, dryRun bool) {
	mode := ""
	if dryRun {
		mode = " [DRY-RUN]"
	}
	fmt.Fprintf(a.Stdout, "\nPlan (%s on %s/%s, pm=%s)%s:\n", plan.Action, plan.Env.OS, plan.Env.Arch, plan.Env.PackageManager, mode)
	if len(plan.PreCommands) > 0 {
		fmt.Fprintf(a.Stdout, "  Pre-step: %s\n", strings.Join(plan.PreCommands, " && "))
	}
	for wi, wave := range plan.Waves {
		var names []string
		for _, s := range wave {
			tag := s.Tool.ID
			if s.AutoAdded {
				tag += " (dep)"
			}
			if s.Status == executor.StatusAlreadyInstalled {
				tag += " [installed]"
			} else if s.Status == executor.StatusNotInstalled {
				tag += " [missing]"
			} else if s.Status == executor.StatusUnsupported {
				tag += " [manual]"
			}
			names = append(names, tag)
		}
		fmt.Fprintf(a.Stdout, "  Wave %d: %s\n", wi+1, strings.Join(names, ", "))
	}
	fmt.Fprintln(a.Stdout)
}

func (a *App) printReportSummary(rep *executor.Report) {
	fmt.Fprintf(a.Stdout, "\nDone in %s — installed:%d updated:%d uninstalled:%d already:%d dry-run:%d skipped:%d manual:%d failed:%d\n",
		rep.Duration.Round(1e6),
		len(rep.Installed),
		len(rep.Updated),
		len(rep.Uninstalled),
		len(rep.AlreadyInstalled),
		len(rep.DryRun),
		len(rep.Skipped),
		len(rep.Unsupported),
		len(rep.Failed),
	)
	if rep.PreError != "" {
		fmt.Fprintf(a.Stderr, "Pre-command error: %s\n", rep.PreError)
	}
}

func normalizeBoolFlag(args []string, target string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if args[i] == target {
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				out = append(out, target+"=true")
				continue
			}
			out = append(out, target+"="+args[i+1])
			i++
			continue
		}
		out = append(out, args[i])
	}
	return out
}
