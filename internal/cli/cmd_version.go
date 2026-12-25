package cli

import (
	"encoding/json"
	"flag"
	"fmt"

	"github.com/theDeemoonn/DevOrchestrator/internal/version"
)

func (a *App) cmdVersion(args []string) int {
	fs := flag.NewFlagSet("version", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	var asJSON bool
	fs.BoolVar(&asJSON, "json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	info := version.Current()
	if asJSON {
		raw, err := json.MarshalIndent(info, "", "  ")
		if err != nil {
			fmt.Fprintf(a.Stderr, "Error: %v\n", err)
			return 1
		}
		fmt.Fprintln(a.Stdout, string(raw))
		return 0
	}
	fmt.Fprintln(a.Stdout, info.String())
	return 0
}
