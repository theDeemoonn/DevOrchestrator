package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/theDeemoonn/DevOrchestrator/internal/config"
	"github.com/theDeemoonn/DevOrchestrator/internal/executor"
)

func (a *App) cmdProfile(ctx context.Context, args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(a.Stderr, "Usage: devorchestrator profile <init|validate|apply|export> [flags]")
		return 2
	}
	sub := args[0]
	rest := args[1:]

	switch sub {
	case "init":
		fs := flag.NewFlagSet("profile init", flag.ContinueOnError)
		fs.SetOutput(a.Stderr)
		var outPath, stackFlag, name string
		fs.StringVar(&outPath, "o", "devorchestrator.yaml", "output profile path")
		fs.StringVar(&outPath, "output", "devorchestrator.yaml", "output profile path")
		fs.StringVar(&stackFlag, "stack", "essential,go", "comma-separated stack IDs")
		fs.StringVar(&stackFlag, "s", "essential,go", "alias for --stack")
		fs.StringVar(&name, "name", "my-dev-environment", "profile name")
		if err := fs.Parse(rest); err != nil {
			return 2
		}

		prof := config.DefaultProfile(splitCSV(stackFlag))
		prof.Name = name
		if err := prof.Validate(a.Catalog); err != nil {
			fmt.Fprintf(a.Stderr, "Error: %v\n", err)
			return 2
		}
		if err := config.Save(outPath, prof); err != nil {
			fmt.Fprintf(a.Stderr, "Error: %v\n", err)
			return 1
		}
		fmt.Fprintf(a.Stdout, "Created profile %s\n", outPath)
		return 0

	case "export":
		fs := flag.NewFlagSet("profile export", flag.ContinueOnError)
		fs.SetOutput(a.Stderr)
		var outPath, stackFlag string
		fs.StringVar(&outPath, "o", "", "output file path (default stdout)")
		fs.StringVar(&outPath, "output", "", "output file path (default stdout)")
		fs.StringVar(&stackFlag, "stack", "", "limit exported stacks (default: detect installed tools)")
		if err := fs.Parse(rest); err != nil {
			return 2
		}

		prof := config.Profile{
			Version: 1,
			Name:    "exported-environment",
			Stacks:  splitCSV(stackFlag),
			Options: config.ProfileOptions{Concurrency: 4},
		}
		for _, t := range a.Catalog.ListTerminals() {
			if executor.IsToolInstalled(a.Env, t) {
				prof.Terminals = append(prof.Terminals, t.ID)
			}
		}
		for _, t := range a.Catalog.ListEditors() {
			if executor.IsToolInstalled(a.Env, t) {
				prof.Editors = append(prof.Editors, t.ID)
			}
		}
		for _, t := range a.Catalog.ListAgents() {
			if executor.IsToolInstalled(a.Env, t) {
				prof.Agents = append(prof.Agents, t.ID)
			}
		}
		for _, t := range a.Catalog.ListHarnesses() {
			if executor.IsToolInstalled(a.Env, t) && !contains(prof.Terminals, t.ID) {
				prof.Harnesses = append(prof.Harnesses, t.ID)
			}
		}
		prof.Plugins.Zed = contains(prof.Editors, "zed")
		prof.Plugins.VSCode = contains(prof.Editors, "vscode")
		prof.Plugins.RexSkills = contains(prof.Terminals, "rex") || contains(prof.Harnesses, "rex")
		prof.Plugins.ReloadRexConf = prof.Plugins.RexSkills

		if outPath == "" {
			fmt.Fprint(a.Stdout, string(config.MarshalYAML(prof)))
			return 0
		}
		if err := config.Save(outPath, prof); err != nil {
			fmt.Fprintf(a.Stderr, "Error: %v\n", err)
			return 1
		}
		fmt.Fprintf(a.Stdout, "Exported profile to %s\n", outPath)
		return 0

	case "validate":
		fs := flag.NewFlagSet("profile validate", flag.ContinueOnError)
		fs.SetOutput(a.Stderr)
		var path string
		fs.StringVar(&path, "f", "devorchestrator.yaml", "profile file path")
		fs.StringVar(&path, "file", "devorchestrator.yaml", "profile file path")
		if err := fs.Parse(rest); err != nil {
			return 2
		}

		prof, err := config.Load(path)
		if err != nil {
			fmt.Fprintf(a.Stderr, "Invalid profile: %v\n", err)
			return 1
		}
		if err := prof.Validate(a.Catalog); err != nil {
			fmt.Fprintf(a.Stderr, "Invalid profile: %v\n", err)
			return 1
		}
		fmt.Fprintf(a.Stdout, "Profile %s is valid (%d stacks, %d expanded tools).\n",
			path, len(prof.Stacks), len(prof.ExpandedToolIDs(a.Catalog)))
		return 0

	case "apply":
		fs := flag.NewFlagSet("profile apply", flag.ContinueOnError)
		fs.SetOutput(a.Stderr)
		var path string
		var dryRun, yes, force bool
		fs.StringVar(&path, "f", "devorchestrator.yaml", "profile file path")
		fs.StringVar(&path, "file", "devorchestrator.yaml", "profile file path")
		fs.BoolVar(&dryRun, "dry-run", false, "preview plan without making changes")
		fs.BoolVar(&dryRun, "n", false, "alias for --dry-run")
		fs.BoolVar(&yes, "yes", false, "skip confirmation prompt")
		fs.BoolVar(&yes, "y", false, "alias for --yes")
		fs.BoolVar(&force, "force", false, "force reinstall of tools")
		if err := fs.Parse(rest); err != nil {
			return 2
		}

		if _, err := os.Stat(path); err != nil {
			fmt.Fprintf(a.Stderr, "Error: profile %s not found\n", path)
			return 1
		}
		prof, err := config.Load(path)
		if err != nil {
			fmt.Fprintf(a.Stderr, "Error: %v\n", err)
			return 1
		}
		if err := prof.Validate(a.Catalog); err != nil {
			fmt.Fprintf(a.Stderr, "Error: %v\n", err)
			return 1
		}

		var installArgs []string
		if len(prof.Stacks) > 0 {
			installArgs = append(installArgs, "--stack", strings.Join(prof.Stacks, ","))
		}
		if len(prof.Terminals) > 0 {
			installArgs = append(installArgs, "--terminal", strings.Join(prof.Terminals, ","))
		}
		if len(prof.Editors) > 0 {
			installArgs = append(installArgs, "--editor", strings.Join(prof.Editors, ","))
		}
		if len(prof.Agents) > 0 {
			installArgs = append(installArgs, "--agents", strings.Join(prof.Agents, ","))
		}
		if len(prof.Harnesses) > 0 {
			installArgs = append(installArgs, "--harnesses", strings.Join(prof.Harnesses, ","))
		}
		if len(prof.Tools) > 0 {
			installArgs = append(installArgs, "--tools", strings.Join(prof.Tools, ","))
		}
		if prof.Options.IncludeOptional {
			installArgs = append(installArgs, "--optional")
		}
		if prof.Options.Concurrency > 0 {
			installArgs = append(installArgs, "--concurrency", fmt.Sprintf("%d", prof.Options.Concurrency))
		}
		if prof.Plugins.Zed || prof.Plugins.VSCode || prof.Plugins.RexSkills || len(prof.Plugins.RexPlugins) > 0 || prof.Plugins.NeovimAstro {
			installArgs = append(installArgs, "--with-plugins")
			if prof.Plugins.RexSkills {
				installArgs = append(installArgs, "--rex-skills=true")
			} else {
				installArgs = append(installArgs, "--rex-skills=false")
			}
			if len(prof.Plugins.RexPlugins) > 0 {
				installArgs = append(installArgs, "--rex-plugins", strings.Join(prof.Plugins.RexPlugins, ","))
			}
			if len(prof.Plugins.ZedExtra) > 0 {
				installArgs = append(installArgs, "--zed-extensions", strings.Join(prof.Plugins.ZedExtra, ","))
			}
		} else {
			installArgs = append(installArgs, "--no-plugins")
		}
		if dryRun {
			installArgs = append(installArgs, "--dry-run")
		}
		if yes {
			installArgs = append(installArgs, "--yes")
		}
		if force || prof.Options.Force {
			installArgs = append(installArgs, "--force")
		}

		return a.cmdLifecycle(ctx, "install", installArgs)

	default:
		fmt.Fprintf(a.Stderr, "Unknown profile subcommand %q (use init, validate, apply, or export)\n", sub)
		return 2
	}
}
