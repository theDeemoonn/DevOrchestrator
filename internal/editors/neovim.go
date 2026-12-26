package editors

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/theDeemoonn/DevOrchestrator/internal/platform"
)

// NeovimSyncResult reports the outcome of installing AstroNvim template config.
type NeovimSyncResult struct {
	ConfigDir  string `json:"config_dir"`
	BackupDir  string `json:"backup_dir,omitempty"`
	Installed  bool   `json:"installed"`
	CommandRun string `json:"command_run,omitempty"`
	DryRun     bool   `json:"dry_run"`
}

// InstallAstroNvim installs AstroNvim's template into ~/.config/nvim, backing up any existing config.
func InstallAstroNvim(ctx context.Context, env platform.Env, run CommandRunner, dryRun bool) (*NeovimSyncResult, error) {
	cfgDir := filepath.Join(env.HomeDir, ".config", "nvim")
	if env.OS == platform.OSWindows {
		cfgDir = filepath.Join(env.HomeDir, "AppData", "Local", "nvim")
	}
	res := &NeovimSyncResult{
		ConfigDir: cfgDir,
		DryRun:    dryRun,
	}

	cloneCmd := fmt.Sprintf("git clone --depth 1 https://github.com/AstroNvim/template %s", shellQuote(cfgDir))
	res.CommandRun = cloneCmd

	if dryRun {
		res.Installed = true
		return res, nil
	}
	if run == nil {
		return res, fmt.Errorf("no command runner provided")
	}

	if _, err := os.Stat(cfgDir); err == nil {
		backupDir := fmt.Sprintf("%s.bak-%s", cfgDir, time.Now().Format("20060102-150405"))
		if err := os.Rename(cfgDir, backupDir); err != nil {
			return res, fmt.Errorf("backup %s -> %s: %w", cfgDir, backupDir, err)
		}
		res.BackupDir = backupDir
	}

	if err := os.MkdirAll(filepath.Dir(cfgDir), 0o755); err != nil {
		return res, fmt.Errorf("mkdir %s: %w", filepath.Dir(cfgDir), err)
	}
	if _, err := run(ctx, cloneCmd); err != nil {
		return res, fmt.Errorf("clone AstroNvim template: %w", err)
	}
	_ = os.RemoveAll(filepath.Join(cfgDir, ".git"))
	res.Installed = true
	return res, nil
}
