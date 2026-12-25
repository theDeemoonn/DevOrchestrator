package doctor

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/theDeemoonn/DevOrchestrator/internal/catalog"
	"github.com/theDeemoonn/DevOrchestrator/internal/executor"
	"github.com/theDeemoonn/DevOrchestrator/internal/platform"
)

type mockRunner struct{}

func (mockRunner) Run(_ context.Context, spec executor.CommandSpec) (string, error) {
	if strings.HasPrefix(spec.Command, "git ") {
		return "git version 2.47.0\n", nil
	}
	return "mock-version 1.0\n", nil
}

func TestDoctorRunAndRender(t *testing.T) {
	tmp := t.TempDir()
	zedDir := filepath.Join(tmp, ".config", "zed")
	if err := os.MkdirAll(zedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(zedDir, "settings.json"),
		[]byte(`{"auto_install_extensions":{"golangci-lint":true,"toml":true}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	env := platform.Env{
		OS:             platform.OSLinux,
		Arch:           "amd64",
		PackageManager: platform.PMApt,
		HomeDir:        tmp,
		ConfigDir:      filepath.Join(tmp, ".config"),
		LookPath: func(bin string) (string, error) {
			if bin == "git" || bin == "go" {
				return "/usr/bin/" + bin, nil
			}
			return "", os.ErrNotExist
		},
		Stat: os.Stat,
	}

	rep := Run(context.Background(), catalog.Default(), env, mockRunner{}, []string{"go"})
	if rep.Summary.Total == 0 || rep.Summary.Installed == 0 {
		t.Fatalf("unexpected summary: %+v", rep.Summary)
	}

	text := RenderText(rep)
	if !strings.Contains(text, "git") && !strings.Contains(text, "go ") {
		t.Fatalf("expected tool rows in text output:\n%s", text)
	}
	if !strings.Contains(text, "2 auto_install_extensions") {
		t.Fatalf("expected zed extensions count in report:\n%s", text)
	}

	raw, err := RenderJSON(rep)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Report
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}
	if decoded.Summary.Total != rep.Summary.Total {
		t.Fatalf("decoded summary mismatch: %+v vs %+v", decoded.Summary, rep.Summary)
	}
}
