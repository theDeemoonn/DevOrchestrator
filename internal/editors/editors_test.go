package editors

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/theDeemoonn/DevOrchestrator/internal/catalog"
	"github.com/theDeemoonn/DevOrchestrator/internal/platform"
)

func TestStripJSONC(t *testing.T) {
	input := `{
  // line comment
  "url": "https://zed.dev/docs", /* inline block */
  "escaped": "quote: \" // not a comment",
  /* multi-line
     comment */
  "list": [
    "a",
    "b",
  ],
  "auto_install_extensions": {
    "html": true,
    "rust": false,
  },
}`
	clean := StripJSONC([]byte(input))
	var parsed map[string]any
	if err := json.Unmarshal(clean, &parsed); err != nil {
		t.Fatalf("failed to parse stripped JSONC: %v\nstripped:\n%s", err, string(clean))
	}
	if parsed["url"] != "https://zed.dev/docs" {
		t.Fatalf("URL string corrupted: %v", parsed["url"])
	}
	if parsed["escaped"] != `quote: " // not a comment` {
		t.Fatalf("escaped string corrupted: %v", parsed["escaped"])
	}
}

func TestSyncZedExtensions(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "zed", "settings.json")

	// Dry-run does not create file.
	dryRes, err := SyncZedExtensions(path, []string{"golangci-lint", "templ"}, false, true)
	if err != nil {
		t.Fatalf("dry-run error: %v", err)
	}
	if len(dryRes.Added) != 2 {
		t.Fatalf("expected 2 planned additions, got %v", dryRes.Added)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("dry-run should not create settings.json")
	}

	// Write existing JSONC with custom setting and explicit false override.
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	existing := `{
  // user comment
  "theme": "Catppuccin Mocha",
  "auto_install_extensions": {
    "html": true,
    "proto": false,
  },
}`
	if err := os.WriteFile(path, []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}

	// Non-force preserves proto: false and adds golangci-lint.
	res, err := SyncZedExtensions(path, []string{"html", "proto", "golangci-lint"}, false, false)
	if err != nil {
		t.Fatalf("sync error: %v", err)
	}
	if res.BackupPath == "" {
		t.Fatalf("expected backup file to be created")
	}
	if _, err := os.Stat(res.BackupPath); err != nil {
		t.Fatalf("backup missing: %v", err)
	}
	if len(res.Added) != 1 || res.Added[0] != "golangci-lint" {
		t.Fatalf("unexpected Added: %v", res.Added)
	}
	if len(res.Preserved) != 2 {
		t.Fatalf("unexpected Preserved: %v", res.Preserved)
	}

	exts, err := ReadZedExtensions(path)
	if err != nil {
		t.Fatal(err)
	}
	if !exts["golangci-lint"] || !exts["html"] || exts["proto"] {
		t.Fatalf("unexpected extensions map: %+v", exts)
	}

	// Verify user's theme setting survived.
	raw, _ := os.ReadFile(path)
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["theme"] != "Catppuccin Mocha" {
		t.Fatalf("theme was lost: %v", doc["theme"])
	}

	// Force flips proto: false -> true.
	resForce, err := SyncZedExtensions(path, []string{"proto"}, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(resForce.Updated) != 1 || resForce.Updated[0] != "proto" {
		t.Fatalf("expected proto updated under force, got %+v", resForce)
	}
}

func TestConfigureRexIdempotentAndDryRun(t *testing.T) {
	tmp := t.TempDir()
	env := platform.Env{
		OS:        platform.OSLinux,
		HomeDir:   tmp,
		ConfigDir: filepath.Join(tmp, ".config"),
		LookPath: func(name string) (string, error) {
			if name == "rex" {
				return "/usr/local/bin/rex", nil
			}
			return "", os.ErrNotExist
		},
		Stat: os.Stat,
	}

	var ran []string
	mockRun := func(_ context.Context, cmd string) (string, error) {
		ran = append(ran, cmd)
		return "", nil
	}

	opts := RexConfigOptions{
		SetupSkills:  true,
		ReloadConfig: true,
		Plugins: []catalog.RexPlugin{
			{
				ID:          "rex-open",
				InstallCmds: []string{"echo install-rex-open"},
				CheckPaths:  []string{"~/.config/rex/rex_open.lua"},
			},
		},
	}

	// Dry-run leaves disk untouched.
	dry, err := ConfigureRex(context.Background(), env, mockRun, opts, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(ran) != 0 || !dry.ConfigUpdated {
		t.Fatalf("unexpected dry-run result: ran=%v res=%+v", ran, dry)
	}
	if _, err := os.Stat(dry.ConfigPath); !os.IsNotExist(err) {
		t.Fatalf("dry-run should not write init.lua")
	}

	// Pre-populate user lua content.
	if err := os.MkdirAll(filepath.Dir(dry.ConfigPath), 0o755); err != nil {
		t.Fatal(err)
	}
	userLua := "-- my custom rex config\nrex.bind(\"cmd+k\", \"session_switcher\")\n"
	if err := os.WriteFile(dry.ConfigPath, []byte(userLua), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := ConfigureRex(context.Background(), env, mockRun, opts, false)
	if err != nil {
		t.Fatal(err)
	}
	if !res.ConfigUpdated || res.BackupPath == "" || !res.SkillsConfigured || !res.Reloaded {
		t.Fatalf("unexpected rex result: %+v", res)
	}
	data, _ := os.ReadFile(res.ConfigPath)
	s := string(data)
	if !strings.Contains(s, "session_switcher") || !strings.Contains(s, rexBlockBegin) || !strings.Contains(s, rexBlockEnd) {
		t.Fatalf("init.lua did not preserve user content and markers:\n%s", s)
	}

	// Re-run is idempotent (ConfigUpdated == false).
	res2, err := ConfigureRex(context.Background(), env, mockRun, opts, false)
	if err != nil {
		t.Fatal(err)
	}
	if res2.ConfigUpdated {
		t.Fatalf("expected second ConfigureRex call to be idempotent")
	}
}

func TestSyncVSCodeExtensions(t *testing.T) {
	env := platform.Env{
		OS: platform.OSLinux,
		LookPath: func(name string) (string, error) {
			if name == "code" {
				return "/usr/bin/code", nil
			}
			return "", os.ErrNotExist
		},
		Stat: os.Stat,
	}

	var calls []string
	mockRun := func(_ context.Context, cmd string) (string, error) {
		calls = append(calls, cmd)
		if strings.Contains(cmd, "--list-extensions") {
			return "golang.go\n", nil
		}
		return "", nil
	}

	res, err := SyncVSCodeExtensions(context.Background(), env, mockRun, []string{"golang.go", "zxh404.vscode-proto3"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Skipped) != 1 || res.Skipped[0] != "golang.go" {
		t.Fatalf("unexpected skipped: %v", res.Skipped)
	}
	if len(res.Installed) != 1 || res.Installed[0] != "zxh404.vscode-proto3" {
		t.Fatalf("unexpected installed: %v", res.Installed)
	}
}

func TestInstallAstroNvim(t *testing.T) {
	tmp := t.TempDir()
	env := platform.Env{OS: platform.OSLinux, HomeDir: tmp}
	cfgDir := filepath.Join(tmp, ".config", "nvim")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}

	var gotCmd string
	mockRun := func(_ context.Context, cmd string) (string, error) {
		gotCmd = cmd
		return "", nil
	}
	res, err := InstallAstroNvim(context.Background(), env, mockRun, false)
	if err != nil {
		t.Fatal(err)
	}
	if res.BackupDir == "" || !res.Installed {
		t.Fatalf("expected backup and install, got %+v", res)
	}
	if !strings.Contains(gotCmd, cfgDir) || strings.Contains(gotCmd, "~/") || strings.Contains(gotCmd, `~\`) {
		t.Fatalf("expected expanded path in clone command, got %q", gotCmd)
	}
}
