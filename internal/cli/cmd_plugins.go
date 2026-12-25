package cli

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"github.com/theDeemoonn/DevOrchestrator/internal/catalog"
	"github.com/theDeemoonn/DevOrchestrator/internal/editors"
	"github.com/theDeemoonn/DevOrchestrator/internal/executor"
)

func (a *App) cmdPlugins(ctx context.Context, args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(a.Stderr, "Usage: devorchestrator plugins <list|sync> [flags]")
		return 2
	}
	sub := args[0]
	rest := args[1:]

	switch sub {
	case "list":
		fmt.Fprintln(a.Stdout, "Rex Plugins:")
		for _, p := range a.Catalog.ListRexPlugins() {
			fmt.Fprintf(a.Stdout, "  %-16s %s\n", p.ID, p.Description)
		}
		fmt.Fprintln(a.Stdout, "\nZed Extensions by Stack:")
		for _, s := range a.Catalog.ListStacks() {
			fmt.Fprintf(a.Stdout, "  %-12s %s\n", s.ID, strings.Join(s.ZedExtensions, ", "))
		}
		fmt.Fprintln(a.Stdout, "\nVS Code Extensions by Stack:")
		for _, s := range a.Catalog.ListStacks() {
			fmt.Fprintf(a.Stdout, "  %-12s %s\n", s.ID, strings.Join(s.VSCodeExtensions, ", "))
		}
		return 0

	case "sync":
		fs := flag.NewFlagSet("plugins sync", flag.ContinueOnError)
		fs.SetOutput(a.Stderr)
		var editorFlag, stackFlag, extraFlag, rexPluginsFlag, rexTheme string
		var rexSkills, force, dryRun bool
		fs.StringVar(&editorFlag, "editor", "zed", "comma-separated editors: zed,vscode,rex,neovim")
		fs.StringVar(&stackFlag, "stack", "", "comma-separated stack IDs")
		fs.StringVar(&extraFlag, "extra", "", "extra extension IDs (comma-separated)")
		fs.StringVar(&rexPluginsFlag, "rex-plugins", "", "comma-separated Rex plugin IDs")
		fs.StringVar(&rexTheme, "rex-theme", "", "preferred Rex theme comment in init.lua")
		fs.BoolVar(&rexSkills, "rex-skills", false, "run `rex skill setup`")
		fs.BoolVar(&force, "force", false, "overwrite explicit false Zed extension entries")
		fs.BoolVar(&dryRun, "dry-run", false, "preview changes without writing files")
		fs.BoolVar(&dryRun, "n", false, "alias for --dry-run")

		if err := fs.Parse(rest); err != nil {
			return 2
		}

		stackIDs := splitCSV(stackFlag)
		for _, sid := range stackIDs {
			if _, ok := a.Catalog.Stack(sid); !ok {
				fmt.Fprintf(a.Stderr, "Error: unknown stack %q\n", sid)
				return 2
			}
		}

		targets := splitCSV(editorFlag)
		extras := splitCSV(extraFlag)
		rexPluginIDs := splitCSV(rexPluginsFlag)

		runner := a.Runner
		if dryRun {
			runner = &executor.DryRunRunner{}
		}
		cmdRun := func(c context.Context, cmd string) (string, error) {
			return runner.Run(c, executor.CommandSpec{Command: cmd, Env: a.Env})
		}

		hadErr := false
		for _, target := range targets {
			switch strings.ToLower(target) {
			case "zed":
				exts := catalog.UniqueStrings(append(a.Catalog.StackZedExtensions(stackIDs), extras...))
				if len(exts) == 0 {
					fmt.Fprintln(a.Stdout, "Zed: no extensions selected (pass --stack or --extra)")
					continue
				}
				res, err := editors.SyncZedExtensions(editors.ZedSettingsPath(a.Env), exts, force, dryRun)
				if err != nil {
					fmt.Fprintf(a.Stderr, "Error syncing Zed: %v\n", err)
					hadErr = true
					continue
				}
				mode := ""
				if dryRun {
					mode = " [dry-run]"
				}
				fmt.Fprintf(a.Stdout, "Zed%s (%s): +%d added, %d updated, %d preserved\n",
					mode, res.SettingsPath, len(res.Added), len(res.Updated), len(res.Preserved))
				if len(res.Added) > 0 {
					fmt.Fprintf(a.Stdout, "  added: %s\n", strings.Join(res.Added, ", "))
				}

			case "vscode":
				exts := catalog.UniqueStrings(append(a.Catalog.StackVSCodeExtensions(stackIDs), extras...))
				res, err := editors.SyncVSCodeExtensions(ctx, a.Env, cmdRun, exts, dryRun)
				if err != nil {
					fmt.Fprintf(a.Stderr, "Error syncing VS Code: %v\n", err)
					hadErr = true
					continue
				}
				fmt.Fprintf(a.Stdout, "VS Code: %d installed, %d skipped, %d failed\n",
					len(res.Installed), len(res.Skipped), len(res.Failed))

			case "rex":
				var plugins []catalog.RexPlugin
				for _, id := range rexPluginIDs {
					p, ok := a.Catalog.RexPlugin(id)
					if !ok {
						fmt.Fprintf(a.Stderr, "Error: unknown rex plugin %q\n", id)
						return 2
					}
					plugins = append(plugins, p)
				}
				res, err := editors.ConfigureRex(ctx, a.Env, cmdRun, editors.RexConfigOptions{
					SetupSkills:  rexSkills,
					ReloadConfig: true,
					Plugins:      plugins,
					DefaultTheme: rexTheme,
				}, dryRun)
				if err != nil {
					fmt.Fprintf(a.Stderr, "Error configuring Rex: %v\n", err)
					hadErr = true
					continue
				}
				fmt.Fprintf(a.Stdout, "Rex (%s): updated=%t skills=%t reloaded=%t dry-run=%t\n",
					res.ConfigPath, res.ConfigUpdated, res.SkillsConfigured, res.Reloaded, res.DryRun)
				for _, cmd := range res.CommandsRun {
					fmt.Fprintf(a.Stdout, "  cmd: %s\n", cmd)
				}

			case "neovim", "nvim":
				res, err := editors.InstallAstroNvim(ctx, a.Env, cmdRun, dryRun)
				if err != nil {
					fmt.Fprintf(a.Stderr, "Error installing AstroNvim: %v\n", err)
					hadErr = true
					continue
				}
				fmt.Fprintf(a.Stdout, "Neovim AstroNvim (%s): installed=%t dry-run=%t\n", res.ConfigDir, res.Installed, res.DryRun)

			default:
				fmt.Fprintf(a.Stderr, "Error: unsupported plugin target %q (use zed, vscode, rex, or neovim)\n", target)
				return 2
			}
		}

		if hadErr {
			return 1
		}
		return 0

	default:
		fmt.Fprintf(a.Stderr, "Unknown plugins subcommand %q (expected list or sync)\n", sub)
		return 2
	}
}
