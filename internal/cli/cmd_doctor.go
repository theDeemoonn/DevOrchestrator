package cli

import (
	"context"
	"flag"
	"fmt"

	"github.com/theDeemoonn/DevOrchestrator/internal/doctor"
)

func (a *App) cmdDoctor(ctx context.Context, args []string) int {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	var stackFlag string
	var asJSON bool
	fs.StringVar(&stackFlag, "stack", "", "limit tool audit to comma-separated stack IDs")
	fs.StringVar(&stackFlag, "s", "", "alias for --stack")
	fs.BoolVar(&asJSON, "json", false, "output JSON report")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	stackIDs := splitCSV(stackFlag)
	for _, sid := range stackIDs {
		if _, ok := a.Catalog.Stack(sid); !ok {
			fmt.Fprintf(a.Stderr, "Error: unknown stack %q\n", sid)
			return 2
		}
	}

	rep := doctor.Run(ctx, a.Catalog, a.Env, a.Runner, stackIDs)
	if asJSON {
		raw, err := doctor.RenderJSON(rep)
		if err != nil {
			fmt.Fprintf(a.Stderr, "Error encoding JSON: %v\n", err)
			return 1
		}
		fmt.Fprintln(a.Stdout, string(raw))
		return 0
	}

	fmt.Fprint(a.Stdout, doctor.RenderText(rep))
	return 0
}
