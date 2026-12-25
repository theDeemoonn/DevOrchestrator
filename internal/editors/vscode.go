package editors

import (
	"context"
	"fmt"
	"strings"

	"github.com/theDeemoonn/DevOrchestrator/internal/platform"
)

// VSCodeSyncResult summarizes VS Code extension synchronization.
type VSCodeSyncResult struct {
	Installed []string `json:"installed,omitempty"`
	Skipped   []string `json:"skipped,omitempty"`
	Failed    []string `json:"failed,omitempty"`
	DryRun    bool     `json:"dry_run"`
}

// SyncVSCodeExtensions installs any missing extensions using the VS Code CLI.
func SyncVSCodeExtensions(ctx context.Context, env platform.Env, run CommandRunner, extensions []string, dryRun bool) (*VSCodeSyncResult, error) {
	res := &VSCodeSyncResult{DryRun: dryRun}
	if len(extensions) == 0 {
		return res, nil
	}

	codeBin, found := platform.FindBinary(env, "code")
	if !found {
		if dryRun {
			res.Installed = append(res.Installed, extensions...)
			return res, nil
		}
		return res, fmt.Errorf("code CLI not found in PATH")
	}

	existing := make(map[string]bool)
	if !dryRun && run != nil {
		out, err := run(ctx, fmt.Sprintf("%s --list-extensions", shellQuote(codeBin)))
		if err == nil {
			for _, line := range strings.Split(out, "\n") {
				id := strings.ToLower(strings.TrimSpace(line))
				if id != "" {
					existing[id] = true
				}
			}
		}
	}

	seen := make(map[string]struct{}, len(extensions))
	for _, ext := range extensions {
		ext = strings.TrimSpace(ext)
		if ext == "" {
			continue
		}
		lower := strings.ToLower(ext)
		if _, dup := seen[lower]; dup {
			continue
		}
		seen[lower] = struct{}{}

		if existing[lower] {
			res.Skipped = append(res.Skipped, ext)
			continue
		}

		cmd := fmt.Sprintf("%s --install-extension %s", shellQuote(codeBin), ext)
		if dryRun {
			res.Installed = append(res.Installed, ext)
			continue
		}
		if run == nil {
			return res, fmt.Errorf("no command runner provided")
		}
		if _, err := run(ctx, cmd); err != nil {
			res.Failed = append(res.Failed, fmt.Sprintf("%s: %v", ext, err))
			continue
		}
		res.Installed = append(res.Installed, ext)
	}

	return res, nil
}

func shellQuote(s string) string {
	if !strings.ContainsAny(s, " \t'\"") {
		return s
	}
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
}
