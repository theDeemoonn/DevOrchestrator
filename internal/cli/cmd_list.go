package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"strings"

	"github.com/theDeemoonn/DevOrchestrator/internal/catalog"
)

func (a *App) cmdList(args []string) int {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	var asJSON bool
	fs.BoolVar(&asJSON, "json", false, "output JSON")

	// Support both `list stacks --json` and `list --json stacks`.
	kind := "all"
	var flagArgs []string
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			flagArgs = append(flagArgs, arg)
		} else if kind == "all" {
			kind = strings.ToLower(arg)
		} else {
			flagArgs = append(flagArgs, arg)
		}
	}
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}

	writeJSON := func(v any) int {
		raw, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			fmt.Fprintf(a.Stderr, "Error encoding JSON: %v\n", err)
			return 1
		}
		fmt.Fprintln(a.Stdout, string(raw))
		return 0
	}

	switch kind {
	case "all":
		if asJSON {
			return writeJSON(map[string]any{
				"stacks":    a.Catalog.ListStacks(),
				"tools":     a.Catalog.ListTools(),
				"plugins":   a.Catalog.ListRexPlugins(),
				"agents":    toolIDs(a.Catalog.ListAgents()),
				"harnesses": toolIDs(a.Catalog.ListHarnesses()),
			})
		}
		a.printStacks()
		fmt.Fprintln(a.Stdout)
		a.printTools("Terminals & Shells", a.Catalog.ListTerminals())
		fmt.Fprintln(a.Stdout)
		a.printTools("Editors & IDEs", a.Catalog.ListEditors())
		fmt.Fprintln(a.Stdout)
		a.printTools("AI Coding Agents", a.Catalog.ListAgents())
		fmt.Fprintln(a.Stdout)
		a.printTools("AI Agent Harnesses", a.Catalog.ListHarnesses())
		fmt.Fprintln(a.Stdout)
		a.printRexPlugins()
		return 0
	case "stacks":
		if asJSON {
			return writeJSON(a.Catalog.ListStacks())
		}
		a.printStacks()
		return 0
	case "tools":
		if asJSON {
			return writeJSON(a.Catalog.ListTools())
		}
		a.printTools("All Tools", a.Catalog.ListTools())
		return 0
	case "editors":
		items := a.Catalog.ListEditors()
		if asJSON {
			return writeJSON(items)
		}
		a.printTools("Editors & IDEs", items)
		return 0
	case "terminals":
		items := a.Catalog.ListTerminals()
		if asJSON {
			return writeJSON(items)
		}
		a.printTools("Terminals & Shells", items)
		return 0
	case "agents":
		items := a.Catalog.ListAgents()
		if asJSON {
			return writeJSON(items)
		}
		a.printTools("AI Coding Agents", items)
		return 0
	case "harnesses":
		items := a.Catalog.ListHarnesses()
		if asJSON {
			return writeJSON(items)
		}
		a.printTools("AI Agent Harnesses", items)
		return 0
	case "plugins":
		items := a.Catalog.ListRexPlugins()
		if asJSON {
			return writeJSON(items)
		}
		a.printRexPlugins()
		return 0
	default:
		fmt.Fprintf(a.Stderr, "Unknown list kind %q (use all, stacks, tools, editors, terminals, agents, harnesses, plugins)\n", kind)
		return 2
	}
}

func (a *App) printStacks() {
	fmt.Fprintln(a.Stdout, "Stacks:")
	for _, s := range a.Catalog.ListStacks() {
		fmt.Fprintf(a.Stdout, "  %-12s %-24s %s\n", s.ID, s.Name, s.Description)
	}
}

func (a *App) printTools(title string, items []catalog.Tool) {
	fmt.Fprintf(a.Stdout, "%s:\n", title)
	for _, t := range items {
		fmt.Fprintf(a.Stdout, "  %-16s %-24s %s\n", t.ID, t.Name, t.Description)
	}
}

func (a *App) printRexPlugins() {
	fmt.Fprintln(a.Stdout, "Rex Plugins:")
	for _, p := range a.Catalog.ListRexPlugins() {
		fmt.Fprintf(a.Stdout, "  %-16s %s\n", p.ID, p.Description)
	}
}

func toolIDs(items []catalog.Tool) []string {
	out := make([]string, 0, len(items))
	for _, t := range items {
		out = append(out, t.ID)
	}
	return out
}
