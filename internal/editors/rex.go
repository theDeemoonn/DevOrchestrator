package editors

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/theDeemoonn/DevOrchestrator/internal/catalog"
	"github.com/theDeemoonn/DevOrchestrator/internal/platform"
)

const (
	rexBlockBegin = "-- BEGIN DevOrchestrator"
	rexBlockEnd   = "-- END DevOrchestrator"
)

// RexConfigOptions configures Rex init.lua generation, skill setup, and plugin installation.
type RexConfigOptions struct {
	SetupSkills  bool
	ReloadConfig bool
	Plugins      []catalog.RexPlugin
	DefaultTheme string
}

// RexConfigResult reports the outcome of Rex configuration and plugin sync.
type RexConfigResult struct {
	ConfigPath       string   `json:"config_path"`
	BackupPath       string   `json:"backup_path,omitempty"`
	ConfigUpdated    bool     `json:"config_updated"`
	SkillsConfigured bool     `json:"skills_configured"`
	Reloaded         bool     `json:"reloaded"`
	PluginsInstalled []string `json:"plugins_installed,omitempty"`
	PluginsSkipped   []string `json:"plugins_skipped,omitempty"`
	CommandsRun      []string `json:"commands_run,omitempty"`
	DryRun           bool     `json:"dry_run"`
}

// RexConfigPath returns the path to Rex's init.lua configuration file.
func RexConfigPath(env platform.Env) string {
	if env.ConfigDir != "" {
		return filepath.Join(env.ConfigDir, "rex", "init.lua")
	}
	return filepath.Join(env.HomeDir, ".config", "rex", "init.lua")
}

// ConfigureRex non-destructively manages a marked DevOrchestrator section in Rex's init.lua,
// runs `rex skill setup`, reloads config, and installs selected community plugins.
func ConfigureRex(ctx context.Context, env platform.Env, run CommandRunner, opts RexConfigOptions, dryRun bool) (*RexConfigResult, error) {
	cfgPath := RexConfigPath(env)
	res := &RexConfigResult{
		ConfigPath: cfgPath,
		DryRun:     dryRun,
	}

	existing, err := os.ReadFile(cfgPath)
	existed := true
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("read %s: %w", cfgPath, err)
		}
		existed = false
	}

	block := buildRexBlock(opts)
	updated := upsertMarkedBlock(string(existing), block)

	if !existed || updated != string(existing) {
		res.ConfigUpdated = true
		if !dryRun {
			if existed {
				backupPath := cfgPath + ".bak"
				if err := os.WriteFile(backupPath, existing, 0o644); err != nil {
					return nil, fmt.Errorf("write backup %s: %w", backupPath, err)
				}
				res.BackupPath = backupPath
			}
			if err := atomicWriteFile(cfgPath, []byte(updated), 0o644); err != nil {
				return nil, err
			}
		}
	}

	rexBin, rexFound := platform.FindBinary(env, "rex")
	execCmd := func(cmd string) error {
		res.CommandsRun = append(res.CommandsRun, cmd)
		if dryRun {
			return nil
		}
		if run == nil {
			return fmt.Errorf("no command runner provided")
		}
		_, err := run(ctx, cmd)
		return err
	}

	// Install requested Rex plugins (with explicit HOME expansion).
	for _, plugin := range opts.Plugins {
		alreadyPresent := false
		for _, p := range plugin.CheckPaths {
			expanded := platform.ExpandPath(env, p)
			if _, err := os.Stat(expanded); err == nil {
				alreadyPresent = true
				break
			}
		}
		if alreadyPresent {
			res.PluginsSkipped = append(res.PluginsSkipped, plugin.ID)
			continue
		}
		for _, cmd := range plugin.InstallCmds {
			if err := execCmd(cmd); err != nil {
				return res, fmt.Errorf("install rex plugin %s: %w", plugin.ID, err)
			}
		}
		res.PluginsInstalled = append(res.PluginsInstalled, plugin.ID)
	}

	// Register Rex agent skills so Claude Code, Codex, OpenCode, and Pi can control Rex panes.
	if opts.SetupSkills && (rexFound || dryRun) {
		bin := rexBin
		if bin == "" {
			bin = "rex"
		}
		if err := execCmd(fmt.Sprintf("%s skill setup", shellQuote(bin))); err != nil {
			return res, fmt.Errorf("rex skill setup: %w", err)
		}
		res.SkillsConfigured = true
	}

	if opts.ReloadConfig && (rexFound || dryRun) {
		bin := rexBin
		if bin == "" {
			bin = "rex"
		}
		if err := execCmd(fmt.Sprintf("%s config check && %s config reload", shellQuote(bin), shellQuote(bin))); err != nil {
			return res, fmt.Errorf("rex config reload: %w", err)
		}
		res.Reloaded = true
	}

	return res, nil
}

func buildRexBlock(opts RexConfigOptions) string {
	var b strings.Builder
	b.WriteString(rexBlockBegin)
	b.WriteString("\n")
	b.WriteString("-- Managed by DevOrchestrator (safe to edit outside these markers).\n")
	if opts.DefaultTheme != "" {
		fmt.Fprintf(&b, "-- Preferred theme: %s\n", opts.DefaultTheme)
	}
	if len(opts.Plugins) > 0 {
		var ids []string
		for _, p := range opts.Plugins {
			ids = append(ids, p.ID)
		}
		fmt.Fprintf(&b, "-- Installed plugins: %s\n", strings.Join(ids, ", "))
	}
	b.WriteString(rexBlockEnd)
	return b.String()
}

func upsertMarkedBlock(content, block string) string {
	beginIdx := strings.Index(content, rexBlockBegin)
	endIdx := strings.Index(content, rexBlockEnd)
	if beginIdx >= 0 && endIdx >= beginIdx {
		afterEnd := endIdx + len(rexBlockEnd)
		return content[:beginIdx] + block + content[afterEnd:]
	}
	trimmed := strings.TrimRight(content, "\n")
	if trimmed == "" {
		return block + "\n"
	}
	return trimmed + "\n\n" + block + "\n"
}
