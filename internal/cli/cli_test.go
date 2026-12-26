package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/theDeemoonn/DevOrchestrator/internal/catalog"
	"github.com/theDeemoonn/DevOrchestrator/internal/editors"
	"github.com/theDeemoonn/DevOrchestrator/internal/executor"
	"github.com/theDeemoonn/DevOrchestrator/internal/platform"
)

func newTestApp(t *testing.T) (*App, *bytes.Buffer, *bytes.Buffer, string) {
	t.Helper()
	tmp := t.TempDir()
	var stdout, stderr bytes.Buffer
	app := &App{
		Catalog: catalog.Default(),
		Env: platform.Env{
			OS:             platform.OSLinux,
			Arch:           "amd64",
			PackageManager: platform.PMApt,
			HomeDir:        tmp,
			ConfigDir:      filepath.Join(tmp, ".config"),
			LookPath:       func(string) (string, error) { return "", os.ErrNotExist },
			Stat:           os.Stat,
		},
		Runner: &executor.DryRunRunner{},
		Stdin:  strings.NewReader(""),
		Stdout: &stdout,
		Stderr: &stderr,
	}
	return app, &stdout, &stderr, tmp
}

func TestVersionAndListJSON(t *testing.T) {
	app, out, errBuf, _ := newTestApp(t)
	if code := app.Run(context.Background(), []string{"version", "--json"}); code != 0 {
		t.Fatalf("version failed (%d): %s", code, errBuf.String())
	}
	var v map[string]any
	if err := json.Unmarshal(out.Bytes(), &v); err != nil {
		t.Fatalf("invalid version json: %v", err)
	}
	if _, ok := v["version"]; !ok {
		t.Fatalf("missing version key in %v", v)
	}

	out.Reset()
	if code := app.Run(context.Background(), []string{"list", "stacks", "--json"}); code != 0 {
		t.Fatalf("list stacks failed (%d): %s", code, errBuf.String())
	}
	var stacks []catalog.Stack
	if err := json.Unmarshal(out.Bytes(), &stacks); err != nil {
		t.Fatalf("invalid stacks json: %v", err)
	}
	if len(stacks) < 8 {
		t.Fatalf("expected >=8 stacks, got %d", len(stacks))
	}

	out.Reset()
	if code := app.Run(context.Background(), []string{"list", "harnesses"}); code != 0 {
		t.Fatalf("list harnesses failed: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "rex") || !strings.Contains(out.String(), "herdr") || !strings.Contains(out.String(), "t3-code") {
		t.Fatalf("expected harnesses in output:\n%s", out.String())
	}
}

func TestInstallDryRunWithPlugins(t *testing.T) {
	app, out, errBuf, _ := newTestApp(t)
	code := app.Run(context.Background(), []string{
		"install",
		"--stack", "go",
		"--editor", "zed",
		"--terminal", "rex",
		"--agents", "claude-code,codex,opencode",
		"--harnesses", "rex,herdr,t3-code",
		"--with-plugins",
		"--dry-run",
		"-y",
	})
	if code != 0 {
		t.Fatalf("install dry-run failed (%d): %s\n%s", code, errBuf.String(), out.String())
	}
	s := out.String()
	for _, want := range []string{"gopls", "zed", "rex", "claude-code", "codex", "opencode", "herdr", "t3-code", "Zed extensions synced", "Rex config"} {
		if !strings.Contains(s, want) {
			t.Fatalf("expected %q in dry-run output:\n%s", want, s)
		}
	}
}

func TestPluginsSyncZedWritesSettings(t *testing.T) {
	app, out, errBuf, tmp := newTestApp(t)
	code := app.Run(context.Background(), []string{"plugins", "sync", "--editor", "zed", "--stack", "go,rust"})
	if code != 0 {
		t.Fatalf("plugins sync failed (%d): %s", code, errBuf.String())
	}
	settingsPath := filepath.Join(tmp, ".config", "zed", "settings.json")
	exts, err := editors.ReadZedExtensions(settingsPath)
	if err != nil {
		t.Fatalf("read synced zed settings: %v", err)
	}
	if !exts["golangci-lint"] || !exts["cargo-tom"] {
		t.Fatalf("expected go and rust extensions in %+v (stdout: %s)", exts, out.String())
	}
}

func TestProfileLifecycle(t *testing.T) {
	app, out, errBuf, tmp := newTestApp(t)
	profilePath := filepath.Join(tmp, "devorchestrator.yaml")

	if code := app.Run(context.Background(), []string{"profile", "init", "--stack", "go,python", "-o", profilePath}); code != 0 {
		t.Fatalf("profile init failed (%d): %s", code, errBuf.String())
	}
	out.Reset()
	if code := app.Run(context.Background(), []string{"profile", "validate", "-f", profilePath}); code != 0 {
		t.Fatalf("profile validate failed (%d): %s", code, errBuf.String())
	}
	out.Reset()
	if code := app.Run(context.Background(), []string{"profile", "apply", "-f", profilePath, "--dry-run", "-y"}); code != 0 {
		t.Fatalf("profile apply dry-run failed (%d): %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "uv") || !strings.Contains(out.String(), "gopls") {
		t.Fatalf("expected uv and gopls in profile apply output:\n%s", out.String())
	}
}

func TestErrorsAndCompletions(t *testing.T) {
	app, out, _, _ := newTestApp(t)
	if code := app.Run(context.Background(), []string{"bogus"}); code != 2 {
		t.Fatalf("expected exit 2 for unknown command, got %d", code)
	}
	if code := app.Run(context.Background(), []string{"install", "--stack", "does-not-exist", "-y"}); code != 2 {
		t.Fatalf("expected exit 2 for unknown stack, got %d", code)
	}
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		out.Reset()
		if code := app.Run(context.Background(), []string{"completion", shell}); code != 0 || out.Len() == 0 {
			t.Fatalf("completion %s failed: code=%d len=%d", shell, code, out.Len())
		}
	}
}
