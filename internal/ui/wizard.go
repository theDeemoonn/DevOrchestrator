package ui

import (
	"fmt"
	"strings"

	"github.com/theDeemoonn/DevOrchestrator/internal/catalog"
	"github.com/theDeemoonn/DevOrchestrator/internal/platform"
)

// WizardAction represents the chosen workflow from the interactive wizard.
type WizardAction string

const (
	WizardInstall       WizardAction = "install"
	WizardUpdate        WizardAction = "update"
	WizardUninstall     WizardAction = "uninstall"
	WizardSyncPlugins   WizardAction = "sync-plugins"
	WizardDoctor        WizardAction = "doctor"
	WizardCreateProfile WizardAction = "create-profile"
	WizardCancel        WizardAction = "cancel"
)

// WizardResult captures all user choices from the interactive wizard.
type WizardResult struct {
	Action      WizardAction
	DryRun      bool
	Stacks      []string
	Terminals   []string
	Editors     []string
	Agents      []string
	Harnesses   []string
	RexPlugins  []string
	SyncPlugins bool
	SetupSkills bool
}

// RunWizard walks the user through configuring stacks, Rex, Zed, AI agents, harnesses, and plugins.
func RunWizard(p *Prompter, cat *catalog.Catalog, env platform.Env) (WizardResult, error) {
	fmt.Fprintf(p.Out, "%s\n", p.Styler.Bold(p.Styler.Cyan("DevOrchestrator")))
	fmt.Fprintf(p.Out, "%s\n", p.Styler.Dim(fmt.Sprintf("Detected OS: %s/%s | Package manager: %s", env.OS, env.Arch, env.PackageManager)))

	actionStr, err := p.Select("Choose an action", []Option{
		{Value: string(WizardInstall), Label: "Install environment", Hint: "stacks, Rex, Zed, language deps, AI agents, harnesses, plugins"},
		{Value: string(WizardUpdate), Label: "Update installed tools", Hint: "update tools for selected stacks"},
		{Value: string(WizardUninstall), Label: "Uninstall tools", Hint: "remove selected tools"},
		{Value: string(WizardSyncPlugins), Label: "Sync editor & Rex plugins", Hint: "Zed auto_install_extensions, VS Code, Rex init.lua"},
		{Value: string(WizardDoctor), Label: "Run system doctor", Hint: "audit installed tools, PATH, and configs"},
		{Value: string(WizardCreateProfile), Label: "Create profile (devorchestrator.yaml)", Hint: "save a declarative manifest"},
	})
	if err != nil {
		return WizardResult{}, err
	}

	res := WizardResult{Action: WizardAction(actionStr)}
	if res.Action == WizardDoctor {
		return res, nil
	}

	// Step 2: Language stacks
	var stackOpts []Option
	for _, s := range cat.ListStacks() {
		stackOpts = append(stackOpts, Option{
			Value:    s.ID,
			Label:    s.Name,
			Hint:     s.Description,
			Selected: s.ID == "essential",
		})
	}
	res.Stacks, err = p.MultiSelect("Select language/workflow stack(s)", stackOpts)
	if err != nil {
		return WizardResult{}, err
	}

	if res.Action == WizardSyncPlugins {
		res.SyncPlugins = true
		res.SetupSkills = true
		res.Editors = []string{"zed"}
		return res, nil
	}

	// Step 3: Terminals / Multiplexers
	var termOpts []Option
	for _, t := range cat.ListTerminals() {
		termOpts = append(termOpts, Option{
			Value:    t.ID,
			Label:    t.Name,
			Hint:     t.Description,
			Selected: t.ID == "rex",
		})
	}
	res.Terminals, err = p.MultiSelect("Select terminal / multiplexer", termOpts)
	if err != nil {
		return WizardResult{}, err
	}

	// Step 4: Editors / IDEs
	var editorOpts []Option
	for _, t := range cat.ListEditors() {
		editorOpts = append(editorOpts, Option{
			Value:    t.ID,
			Label:    t.Name,
			Hint:     t.Description,
			Selected: t.ID == "zed",
		})
	}
	res.Editors, err = p.MultiSelect("Select editor(s) / IDE(s)", editorOpts)
	if err != nil {
		return WizardResult{}, err
	}

	// Step 5: AI Coding Agents
	var agentOpts []Option
	for _, t := range cat.ListAgents() {
		def := t.ID == "claude-code" || t.ID == "codex" || t.ID == "opencode"
		agentOpts = append(agentOpts, Option{
			Value:    t.ID,
			Label:    t.Name,
			Hint:     t.Description,
			Selected: def,
		})
	}
	res.Agents, err = p.MultiSelect("Select AI coding agents", agentOpts)
	if err != nil {
		return WizardResult{}, err
	}

	// Step 6: AI Agent Harnesses
	var harnessOpts []Option
	for _, t := range cat.ListHarnesses() {
		def := t.ID == "rex" || t.ID == "herdr" || t.ID == "t3-code"
		harnessOpts = append(harnessOpts, Option{
			Value:    t.ID,
			Label:    t.Name,
			Hint:     t.Description,
			Selected: def,
		})
	}
	res.Harnesses, err = p.MultiSelect("Select AI agent harnesses", harnessOpts)
	if err != nil {
		return WizardResult{}, err
	}

	// Step 7: Plugin auto-sync options
	if res.Action == WizardInstall || res.Action == WizardCreateProfile {
		res.SyncPlugins, err = p.Confirm("Auto-sync Zed/VS Code extensions and Rex config?", true)
		if err != nil {
			return WizardResult{}, err
		}
		if res.SyncPlugins {
			res.SetupSkills, err = p.Confirm("Run `rex skill setup` for AI agents (Claude Code, Codex, OpenCode, Pi)?", true)
			if err != nil {
				return WizardResult{}, err
			}
			var rpOpts []Option
			for _, rp := range cat.ListRexPlugins() {
				rpOpts = append(rpOpts, Option{
					Value:    rp.ID,
					Label:    rp.Name,
					Hint:     rp.Description,
					Selected: true,
				})
			}
			res.RexPlugins, err = p.MultiSelect("Select Rex plugins to install", rpOpts)
			if err != nil {
				return WizardResult{}, err
			}
		}
	}

	// Step 8: Review summary
	fmt.Fprintf(p.Out, "\n%s\n", p.Styler.Bold("Summary:"))
	fmt.Fprintf(p.Out, "  Action:    %s\n", res.Action)
	fmt.Fprintf(p.Out, "  Stacks:    %s\n", emptyFallback(res.Stacks))
	fmt.Fprintf(p.Out, "  Terminals: %s\n", emptyFallback(res.Terminals))
	fmt.Fprintf(p.Out, "  Editors:   %s\n", emptyFallback(res.Editors))
	fmt.Fprintf(p.Out, "  Agents:    %s\n", emptyFallback(res.Agents))
	fmt.Fprintf(p.Out, "  Harnesses: %s\n", emptyFallback(res.Harnesses))
	if res.SyncPlugins {
		fmt.Fprintf(p.Out, "  Plugins:   auto-sync enabled (rex skills: %t, rex plugins: %s)\n",
			res.SetupSkills, emptyFallback(res.RexPlugins))
	}

	if res.Action == WizardCreateProfile {
		return res, nil
	}

	decision, err := p.Select("How would you like to proceed?", []Option{
		{Value: "run", Label: "Execute now"},
		{Value: "dry-run", Label: "Dry-run preview (show commands only)"},
		{Value: "export", Label: "Export to devorchestrator.yaml"},
		{Value: "cancel", Label: "Cancel"},
	})
	if err != nil {
		return WizardResult{}, err
	}
	switch decision {
	case "dry-run":
		res.DryRun = true
	case "export":
		res.Action = WizardCreateProfile
	case "cancel":
		res.Action = WizardCancel
	}
	return res, nil
}

func emptyFallback(items []string) string {
	if len(items) == 0 {
		return "(none)"
	}
	return strings.Join(items, ", ")
}
