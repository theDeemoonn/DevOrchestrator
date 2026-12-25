package config

import (
	"reflect"
	"strings"
	"testing"

	"github.com/theDeemoonn/DevOrchestrator/internal/catalog"
)

func TestYAMLAndJSONRoundTrip(t *testing.T) {
	cat := catalog.Default()
	orig := DefaultProfile([]string{"go", "python", "ai"})
	orig.Plugins.ZedExtra = []string{"catppuccin", "git-firefly"}
	orig.Plugins.VSCodeExtra = []string{"golang.go"}
	orig.Plugins.RexTheme = "catppuccin mocha"

	raw := MarshalYAML(orig)
	parsed, err := Parse(raw)
	if err != nil {
		t.Fatalf("parse marshaled YAML failed: %v\n%s", err, string(raw))
	}
	if !reflect.DeepEqual(parsed, orig) {
		t.Fatalf("round-trip mismatch:\ngot:  %+v\nwant: %+v", parsed, orig)
	}
	if err := parsed.Validate(cat); err != nil {
		t.Fatalf("validate failed: %v", err)
	}

	// Parse YAML with comments and inline arrays.
	yamlWithComments := `
# Full dev profile
version: 1
name: "backend workstation" # inline comment
stacks: [go, "rust", python]
terminals:
  - rex # persistent multiplexer
editors: [zed]
agents: [claude-code, codex, opencode]
harnesses: [rex, herdr, t3-code]
plugins:
  zed: true
  rex_skills: true
  reload_rex_conf: true
  rex_plugins: [rex-open]
options:
  include_optional: true
  concurrency: 3
  force: false
`
	p, err := Parse([]byte(yamlWithComments))
	if err != nil {
		t.Fatalf("parse commented YAML failed: %v", err)
	}
	if err := p.Validate(cat); err != nil {
		t.Fatalf("validate failed: %v", err)
	}
	if p.Name != "backend workstation" || len(p.Stacks) != 3 || p.Options.Concurrency != 3 || !p.Options.IncludeOptional {
		t.Fatalf("unexpected parsed profile: %+v", p)
	}

	// Parse JSON profile.
	jsonInput := `{"version":1,"stacks":["go"],"editors":["zed"],"plugins":{"zed":true},"options":{"concurrency":2}}`
	pj, err := Parse([]byte(jsonInput))
	if err != nil {
		t.Fatalf("parse JSON failed: %v", err)
	}
	if err := pj.Validate(cat); err != nil {
		t.Fatalf("validate JSON failed: %v", err)
	}
}

func TestProfileValidationAndErrors(t *testing.T) {
	cat := catalog.Default()

	badStack := Profile{Version: 1, Stacks: []string{"nonexistent"}}
	if err := badStack.Validate(cat); err == nil || !strings.Contains(err.Error(), "nonexistent") {
		t.Fatalf("expected unknown stack error, got %v", err)
	}

	badAgent := Profile{Version: 1, Agents: []string{"mystery-agent"}}
	if err := badAgent.Validate(cat); err == nil || !strings.Contains(err.Error(), "mystery-agent") {
		t.Fatalf("expected unknown agent error, got %v", err)
	}

	badPlugin := Profile{Version: 1, Plugins: PluginConfig{RexPlugins: []string{"bad-plugin"}}}
	if err := badPlugin.Validate(cat); err == nil || !strings.Contains(err.Error(), "bad-plugin") {
		t.Fatalf("expected unknown rex plugin error, got %v", err)
	}

	if _, err := Parse([]byte("version: 1\nunknown_key: foo\n")); err == nil {
		t.Fatalf("expected error on unknown YAML key")
	}
	if _, err := Parse([]byte("version: 1\n\tname: bad\n")); err == nil {
		t.Fatalf("expected error on tab indentation")
	}
}
