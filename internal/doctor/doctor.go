package doctor

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/theDeemoonn/DevOrchestrator/internal/catalog"
	"github.com/theDeemoonn/DevOrchestrator/internal/editors"
	"github.com/theDeemoonn/DevOrchestrator/internal/executor"
	"github.com/theDeemoonn/DevOrchestrator/internal/platform"
)

// ToolCheck describes the health status of a single tool.
type ToolCheck struct {
	ID        string           `json:"id"`
	Name      string           `json:"name"`
	Category  catalog.Category `json:"category"`
	Installed bool             `json:"installed"`
	Path      string           `json:"path,omitempty"`
	Version   string           `json:"version,omitempty"`
}

// ConfigCheck describes the status of an editor/terminal configuration file.
type ConfigCheck struct {
	Name       string   `json:"name"`
	Path       string   `json:"path"`
	Exists     bool     `json:"exists"`
	Extensions []string `json:"extensions,omitempty"`
	Error      string   `json:"error,omitempty"`
}

// Report holds the full system audit output.
type Report struct {
	OS             platform.OS             `json:"os"`
	Arch           string                  `json:"arch"`
	PackageManager platform.PackageManager `json:"package_manager"`
	IsWSL          bool                    `json:"is_wsl"`
	HasSystemd     bool                    `json:"has_systemd"`
	PathWarnings   []string                `json:"path_warnings,omitempty"`
	Tools          []ToolCheck             `json:"tools"`
	Configs        []ConfigCheck           `json:"configs"`
	Summary        Summary                 `json:"summary"`
}

// Summary provides quick counts of installed vs missing tools.
type Summary struct {
	Total     int `json:"total"`
	Installed int `json:"installed"`
	Missing   int `json:"missing"`
}

// Run audits the environment, PATH directories, selected tools, and Zed/Rex config files.
func Run(ctx context.Context, cat *catalog.Catalog, env platform.Env, runner executor.Runner, stackFilter []string) *Report {
	if runner == nil {
		runner = executor.SystemRunner{}
	}

	rep := &Report{
		OS:             env.OS,
		Arch:           env.Arch,
		PackageManager: env.PackageManager,
		IsWSL:          env.IsWSL,
		HasSystemd:     env.HasSystemd,
	}

	for _, dir := range platform.MissingBinDirsInPath(env, os.Getenv("PATH")) {
		rep.PathWarnings = append(rep.PathWarnings, fmt.Sprintf("%s exists but is not in PATH", dir))
	}

	var toolIDs []string
	if len(stackFilter) > 0 {
		for _, sid := range stackFilter {
			if s, ok := cat.Stack(sid); ok {
				toolIDs = append(toolIDs, s.CoreTools...)
				toolIDs = append(toolIDs, s.OptionalTools...)
			}
		}
		// Always include key terminals, editors, agents, and harnesses for context.
		toolIDs = append(toolIDs, "rex", "zed", "vscode", "neovim", "claude-code", "codex", "opencode", "herdr", "t3-code")
		toolIDs = catalog.UniqueStrings(toolIDs)
	} else {
		for _, t := range cat.ListTools() {
			toolIDs = append(toolIDs, t.ID)
		}
	}

	for _, id := range toolIDs {
		t, ok := cat.Tool(id)
		if !ok {
			continue
		}
		check := ToolCheck{
			ID:       t.ID,
			Name:     t.Name,
			Category: t.Category,
		}
		if t.CheckBin != "" {
			if p, found := platform.FindBinary(env, t.CheckBin); found {
				check.Installed = true
				check.Path = p
			}
		}
		if !check.Installed {
			check.Installed = executor.IsToolInstalled(env, t)
		}
		if check.Installed && len(t.VersionCmd) > 0 {
			check.Version = probeVersion(ctx, env, runner, t.VersionCmd)
		}
		rep.Tools = append(rep.Tools, check)
		rep.Summary.Total++
		if check.Installed {
			rep.Summary.Installed++
		} else {
			rep.Summary.Missing++
		}
	}

	// Audit Zed settings.json.
	zedPath := editors.ZedSettingsPath(env)
	zedCheck := ConfigCheck{Name: "Zed settings", Path: zedPath}
	if _, err := os.Stat(zedPath); err == nil {
		zedCheck.Exists = true
		exts, err := editors.ReadZedExtensions(zedPath)
		if err != nil {
			zedCheck.Error = err.Error()
		} else {
			for k, enabled := range exts {
				if enabled {
					zedCheck.Extensions = append(zedCheck.Extensions, k)
				}
			}
		}
	}
	rep.Configs = append(rep.Configs, zedCheck)

	// Audit Rex init.lua.
	rexPath := editors.RexConfigPath(env)
	rexCheck := ConfigCheck{Name: "Rex config", Path: rexPath}
	if _, err := os.Stat(rexPath); err == nil {
		rexCheck.Exists = true
	}
	rep.Configs = append(rep.Configs, rexCheck)

	return rep
}

func probeVersion(ctx context.Context, env platform.Env, runner executor.Runner, cmdParts []string) string {
	vctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := runner.Run(vctx, executor.CommandSpec{
		Command: strings.Join(cmdParts, " "),
		Env:     env,
	})
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			if len(trimmed) > 72 {
				return trimmed[:72] + "..."
			}
			return trimmed
		}
	}
	return ""
}

// RenderText formats the audit report as a concise human-readable table.
func RenderText(rep *Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Environment: %s/%s | Package Manager: %s", rep.OS, rep.Arch, rep.PackageManager)
	if rep.IsWSL {
		b.WriteString(" | WSL")
	}
	if rep.HasSystemd {
		b.WriteString(" | systemd")
	}
	b.WriteString("\n")
	fmt.Fprintf(&b, "Summary: %d installed, %d missing (total %d)\n", rep.Summary.Installed, rep.Summary.Missing, rep.Summary.Total)

	if len(rep.PathWarnings) > 0 {
		b.WriteString("\nPATH Warnings:\n")
		for _, w := range rep.PathWarnings {
			fmt.Fprintf(&b, "  ! %s\n", w)
		}
	}

	b.WriteString("\nTools:\n")
	for _, tc := range rep.Tools {
		mark := "✗"
		if tc.Installed {
			mark = "✓"
		}
		line := fmt.Sprintf("  %s %-16s %-12s", mark, tc.ID, tc.Category)
		if tc.Version != "" {
			line += " " + tc.Version
		} else if tc.Path != "" {
			line += " " + tc.Path
		}
		b.WriteString(line + "\n")
	}

	b.WriteString("\nConfigs:\n")
	for _, cfg := range rep.Configs {
		mark := "!"
		status := "not found"
		if cfg.Exists {
			mark = "✓"
			status = "present"
			if cfg.Error != "" {
				mark = "✗"
				status = "error: " + cfg.Error
			} else if len(cfg.Extensions) > 0 {
				status = fmt.Sprintf("present (%d auto_install_extensions)", len(cfg.Extensions))
			}
		}
		fmt.Fprintf(&b, "  %s %-14s %s [%s]\n", mark, cfg.Name, cfg.Path, status)
	}

	return b.String()
}

// RenderJSON serializes the audit report as pretty JSON.
func RenderJSON(rep *Report) ([]byte, error) {
	return json.MarshalIndent(rep, "", "  ")
}
