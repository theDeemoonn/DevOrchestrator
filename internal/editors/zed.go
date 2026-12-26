package editors

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/theDeemoonn/DevOrchestrator/internal/platform"
)

// CommandRunner executes a shell command string and returns combined output.
type CommandRunner func(ctx context.Context, cmd string) (string, error)

// ZedSyncResult summarizes changes made (or planned) for Zed settings.json.
type ZedSyncResult struct {
	SettingsPath string   `json:"settings_path"`
	BackupPath   string   `json:"backup_path,omitempty"`
	Added        []string `json:"added,omitempty"`
	Updated      []string `json:"updated,omitempty"`
	Preserved    []string `json:"preserved,omitempty"`
	DryRun       bool     `json:"dry_run"`
}

// ZedSettingsPath returns the OS-standard path to Zed's user settings.json.
func ZedSettingsPath(env platform.Env) string {
	switch env.OS {
	case platform.OSWindows:
		if env.ConfigDir != "" {
			return filepath.Join(env.ConfigDir, "Zed", "settings.json")
		}
		return filepath.Join(env.HomeDir, "AppData", "Roaming", "Zed", "settings.json")
	default:
		if env.ConfigDir != "" {
			return filepath.Join(env.ConfigDir, "zed", "settings.json")
		}
		return filepath.Join(env.HomeDir, ".config", "zed", "settings.json")
	}
}

// ReadZedExtensions reads the auto_install_extensions map from Zed settings.json.
func ReadZedExtensions(settingsPath string) (map[string]bool, error) {
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		return nil, err
	}
	clean := bytes.TrimSpace(StripJSONC(data))
	if len(clean) == 0 {
		return map[string]bool{}, nil
	}
	var root map[string]any
	if err := json.Unmarshal(clean, &root); err != nil {
		return nil, fmt.Errorf("parse %s: %w", settingsPath, err)
	}
	result := make(map[string]bool)
	if raw, ok := root["auto_install_extensions"].(map[string]any); ok {
		for k, v := range raw {
			if b, ok := v.(bool); ok {
				result[k] = b
			}
		}
	}
	return result, nil
}

// SyncZedExtensions merges desired extension IDs into Zed's auto_install_extensions map.
// Existing settings and explicit false overrides are preserved unless force is true.
func SyncZedExtensions(settingsPath string, extensions []string, force bool, dryRun bool) (*ZedSyncResult, error) {
	res := &ZedSyncResult{
		SettingsPath: settingsPath,
		DryRun:       dryRun,
	}

	root := make(map[string]any)
	existed := false
	original, err := os.ReadFile(settingsPath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("read %s: %w", settingsPath, err)
		}
	} else {
		existed = true
		clean := bytes.TrimSpace(StripJSONC(original))
		if len(clean) > 0 {
			if err := json.Unmarshal(clean, &root); err != nil {
				return nil, fmt.Errorf("parse %s: %w", settingsPath, err)
			}
		}
	}

	extMap := make(map[string]bool)
	if raw, ok := root["auto_install_extensions"]; ok {
		existingMap, ok := raw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("auto_install_extensions in %s is not a JSON object", settingsPath)
		}
		for k, v := range existingMap {
			if b, ok := v.(bool); ok {
				extMap[k] = b
			}
		}
	}

	seen := make(map[string]struct{}, len(extensions))
	for _, ext := range extensions {
		if ext == "" {
			continue
		}
		if _, dup := seen[ext]; dup {
			continue
		}
		seen[ext] = struct{}{}

		val, exists := extMap[ext]
		if !exists {
			extMap[ext] = true
			res.Added = append(res.Added, ext)
			continue
		}
		if !val && force {
			extMap[ext] = true
			res.Updated = append(res.Updated, ext)
			continue
		}
		res.Preserved = append(res.Preserved, ext)
	}

	sort.Strings(res.Added)
	sort.Strings(res.Updated)
	sort.Strings(res.Preserved)

	if dryRun || (len(res.Added) == 0 && len(res.Updated) == 0 && existed) {
		return res, nil
	}

	root["auto_install_extensions"] = extMap
	encoded, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode zed settings: %w", err)
	}
	encoded = append(encoded, '\n')

	if existed {
		backupPath := settingsPath + ".bak"
		if err := os.WriteFile(backupPath, original, 0o644); err != nil {
			return nil, fmt.Errorf("write backup %s: %w", backupPath, err)
		}
		res.BackupPath = backupPath
	}

	if err := atomicWriteFile(settingsPath, encoded, 0o644); err != nil {
		return nil, err
	}
	return res, nil
}

func atomicWriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".devorchestrator-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file in %s: %w", dir, err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("rename %s -> %s: %w", tmpPath, path, err)
	}
	cleanup = false
	return nil
}
