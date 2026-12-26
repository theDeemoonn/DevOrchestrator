package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/theDeemoonn/DevOrchestrator/internal/catalog"
	"github.com/theDeemoonn/DevOrchestrator/internal/config"
	"github.com/theDeemoonn/DevOrchestrator/internal/executor"
	"github.com/theDeemoonn/DevOrchestrator/internal/platform"
	"github.com/theDeemoonn/DevOrchestrator/internal/ui"
)

// App holds injectable dependencies for the DevOrchestrator CLI.
type App struct {
	Catalog *catalog.Catalog
	Env     platform.Env
	Runner  executor.Runner
	Stdin   io.Reader
	Stdout  io.Writer
	Stderr  io.Writer
}

// NewApp constructs a default App wired to the local host environment.
func NewApp() *App {
	return &App{
		Catalog: catalog.Default(),
		Env:     platform.Detect(),
		Runner:  executor.SystemRunner{},
		Stdin:   os.Stdin,
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
	}
}

func (a *App) isTTY(stream any) bool {
	f, ok := stream.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func (a *App) styler() ui.Styler {
	return ui.NewStyler(a.isTTY(a.Stdout))
}

// Run dispatches CLI arguments and returns a process exit code.
func (a *App) Run(ctx context.Context, args []string) int {
	if a.Catalog == nil {
		a.Catalog = catalog.Default()
	}
	if a.Runner == nil {
		a.Runner = executor.SystemRunner{}
	}
	if a.Stdin == nil {
		a.Stdin = os.Stdin
	}
	if a.Stdout == nil {
		a.Stdout = os.Stdout
	}
	if a.Stderr == nil {
		a.Stderr = os.Stderr
	}

	if len(args) == 0 {
		return a.runInteractive(ctx)
	}

	cmd := args[0]
	rest := args[1:]

	switch cmd {
	case "help", "-h", "--help":
		a.printUsage(a.Stdout)
		return 0
	case "install":
		return a.cmdLifecycle(ctx, platform.ActionInstall, rest)
	case "update":
		return a.cmdLifecycle(ctx, platform.ActionUpdate, rest)
	case "uninstall", "remove":
		return a.cmdLifecycle(ctx, platform.ActionUninstall, rest)
	case "plugins":
		return a.cmdPlugins(ctx, rest)
	case "list", "ls":
		return a.cmdList(rest)
	case "doctor":
		return a.cmdDoctor(ctx, rest)
	case "profile":
		return a.cmdProfile(ctx, rest)
	case "completion":
		return a.cmdCompletion(rest)
	case "version", "-v", "--version":
		return a.cmdVersion(rest)
	default:
		fmt.Fprintf(a.Stderr, "Unknown command: %s\n\n", cmd)
		a.printUsage(a.Stderr)
		return 2
	}
}

func (a *App) runInteractive(ctx context.Context) int {
	p := ui.NewPrompter(a.Stdin, a.Stdout, a.isTTY(a.Stdin) && a.isTTY(a.Stdout))
	wiz, err := ui.RunWizard(p, a.Catalog, a.Env)
	if err != nil {
		fmt.Fprintf(a.Stderr, "Error: %v\n", err)
		return 1
	}

	switch wiz.Action {
	case ui.WizardCancel:
		fmt.Fprintln(a.Stdout, "Cancelled.")
		return 0
	case ui.WizardDoctor:
		return a.cmdDoctor(ctx, nil)
	case ui.WizardSyncPlugins:
		args := []string{"sync", "--editor", "zed,rex"}
		if len(wiz.Stacks) > 0 {
			args = append(args, "--stack", strings.Join(wiz.Stacks, ","))
		}
		if wiz.SetupSkills {
			args = append(args, "--rex-skills")
		}
		return a.cmdPlugins(ctx, args)
	case ui.WizardCreateProfile:
		prof := config.Profile{
			Version:   1,
			Name:      "devorchestrator-profile",
			Stacks:    wiz.Stacks,
			Terminals: wiz.Terminals,
			Editors:   wiz.Editors,
			Agents:    wiz.Agents,
			Harnesses: wiz.Harnesses,
			Plugins: config.PluginConfig{
				Zed:           wiz.SyncPlugins && contains(wiz.Editors, "zed"),
				VSCode:        wiz.SyncPlugins && contains(wiz.Editors, "vscode"),
				RexSkills:     wiz.SetupSkills,
				ReloadRexConf: wiz.SyncPlugins && (contains(wiz.Terminals, "rex") || contains(wiz.Harnesses, "rex")),
				NeovimAstro:   wiz.SyncPlugins && contains(wiz.Editors, "neovim"),
				RexPlugins:    wiz.RexPlugins,
			},
			Options: config.ProfileOptions{Concurrency: 4},
		}
		outPath := "devorchestrator.yaml"
		if err := config.Save(outPath, prof); err != nil {
			fmt.Fprintf(a.Stderr, "Error saving profile: %v\n", err)
			return 1
		}
		fmt.Fprintf(a.Stdout, "Saved profile to %s\n", outPath)
		return 0
	case ui.WizardInstall, ui.WizardUpdate, ui.WizardUninstall:
		var action platform.Action
		switch wiz.Action {
		case ui.WizardInstall:
			action = platform.ActionInstall
		case ui.WizardUpdate:
			action = platform.ActionUpdate
		case ui.WizardUninstall:
			action = platform.ActionUninstall
		}
		var args []string
		if len(wiz.Stacks) > 0 {
			args = append(args, "--stack", strings.Join(wiz.Stacks, ","))
		}
		if len(wiz.Terminals) > 0 {
			args = append(args, "--terminal", strings.Join(wiz.Terminals, ","))
		}
		if len(wiz.Editors) > 0 {
			args = append(args, "--editor", strings.Join(wiz.Editors, ","))
		}
		if len(wiz.Agents) > 0 {
			args = append(args, "--agents", strings.Join(wiz.Agents, ","))
		}
		if len(wiz.Harnesses) > 0 {
			args = append(args, "--harnesses", strings.Join(wiz.Harnesses, ","))
		}
		if wiz.SyncPlugins {
			args = append(args, "--with-plugins")
			if wiz.SetupSkills {
				args = append(args, "--rex-skills")
			}
			if len(wiz.RexPlugins) > 0 {
				args = append(args, "--rex-plugins", strings.Join(wiz.RexPlugins, ","))
			}
		} else {
			args = append(args, "--no-plugins")
		}
		if wiz.DryRun {
			args = append(args, "--dry-run")
		}
		args = append(args, "--yes")
		return a.cmdLifecycle(ctx, action, args)
	default:
		return 0
	}
}

func (a *App) printUsage(w io.Writer) {
	fmt.Fprintln(w, `DevOrchestrator — one-command developer environment setup

Usage:
  devorchestrator                         Launch interactive setup wizard
  devorchestrator install [flags]         Install stacks, Rex, Zed, AI agents, harnesses & plugins
  devorchestrator update [flags]          Update installed tools for selected stacks/items
  devorchestrator uninstall [flags]       Uninstall selected tools
  devorchestrator plugins list            List Rex plugins and stack editor extensions
  devorchestrator plugins sync [flags]    Sync Zed/VS Code extensions, Rex config/plugins, AstroNvim
  devorchestrator list [kind] [--json]    List all|stacks|tools|editors|terminals|agents|harnesses|plugins
  devorchestrator doctor [flags]          Audit installed tools, PATH, and editor/terminal configs
  devorchestrator profile <subcommand>    init | validate | apply | export
  devorchestrator completion <shell>      Generate completions for bash|zsh|fish|powershell
  devorchestrator version [--json]        Print version metadata

Examples:
  devorchestrator install --stack go,python --editor zed --terminal rex --agents claude-code,codex,opencode --harnesses rex,herdr,t3-code
  devorchestrator install --stack go --editor zed --terminal rex --agents recommended --dry-run
  devorchestrator plugins sync --editor zed --stack go,rust
  devorchestrator profile init --stack go,python -o devorchestrator.yaml
  devorchestrator profile apply -f devorchestrator.yaml --dry-run
  devorchestrator doctor --stack go,python`)
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	var out []string
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return catalog.UniqueStrings(out)
}

func contains(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}
