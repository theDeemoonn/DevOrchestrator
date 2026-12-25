package catalog

import (
	"strings"
	"testing"

	"github.com/theDeemoonn/DevOrchestrator/internal/platform"
)

func TestCatalogIntegrity(t *testing.T) {
	cat := Default()
	tools := cat.ListTools()
	if len(tools) == 0 {
		t.Fatal("catalog has no tools")
	}

	seenTools := make(map[string]bool)
	for _, tool := range tools {
		if tool.ID == "" || tool.Name == "" || tool.Description == "" || tool.Homepage == "" {
			t.Fatalf("tool missing required metadata: %+v", tool)
		}
		if seenTools[tool.ID] {
			t.Fatalf("duplicate tool ID: %s", tool.ID)
		}
		seenTools[tool.ID] = true

		if tool.CheckBin == "" && len(tool.CheckPaths) == 0 {
			t.Fatalf("tool %s has neither CheckBin nor CheckPaths", tool.ID)
		}
		if tool.AnyStrategy == nil && len(tool.Strategies) == 0 {
			t.Fatalf("tool %s has no install strategies", tool.ID)
		}
		for _, req := range tool.Requires {
			if _, ok := cat.Tool(req); !ok {
				t.Fatalf("tool %s requires unknown tool %s", tool.ID, req)
			}
		}
		for osType, reqs := range tool.RequiresByOS {
			for _, req := range reqs {
				if _, ok := cat.Tool(req); !ok {
					t.Fatalf("tool %s requires unknown tool %s on %s", tool.ID, req, osType)
				}
			}
		}
	}

	// Ensure dependency graph is acyclic on every OS.
	for _, osType := range []platform.OS{platform.OSLinux, platform.OSDarwin, platform.OSWindows} {
		state := make(map[string]int) // 0=unvisited, 1=visiting, 2=done
		var visit func(id string)
		visit = func(id string) {
			if state[id] == 2 {
				return
			}
			if state[id] == 1 {
				t.Fatalf("dependency cycle detected involving %s on %s", id, osType)
			}
			state[id] = 1
			tool, ok := cat.Tool(id)
			if !ok {
				t.Fatalf("missing tool %s", id)
			}
			for _, req := range tool.RequirementsForOS(osType) {
				visit(req)
			}
			state[id] = 2
		}
		for _, tool := range tools {
			visit(tool.ID)
		}
	}

	seenStacks := make(map[string]bool)
	for _, s := range cat.ListStacks() {
		if s.ID == "" || s.Name == "" || s.Description == "" {
			t.Fatalf("stack missing metadata: %+v", s)
		}
		if seenStacks[s.ID] {
			t.Fatalf("duplicate stack ID: %s", s.ID)
		}
		seenStacks[s.ID] = true

		checkToolRefs := func(label string, ids []string) {
			for _, id := range ids {
				if _, ok := cat.Tool(id); !ok {
					t.Fatalf("stack %s %s references unknown tool %s", s.ID, label, id)
				}
			}
		}
		checkToolRefs("CoreTools", s.CoreTools)
		checkToolRefs("OptionalTools", s.OptionalTools)
		checkToolRefs("RecommendedEditors", s.RecommendedEditors)
		checkToolRefs("DefaultAgents", s.DefaultAgents)
		checkToolRefs("DefaultHarnesses", s.DefaultHarnesses)
	}

	for _, p := range cat.ListRexPlugins() {
		if p.ID == "" || p.Name == "" || len(p.InstallCmds) == 0 {
			t.Fatalf("invalid rex plugin: %+v", p)
		}
		for _, req := range p.Requires {
			if _, ok := cat.Tool(req); !ok {
				t.Fatalf("rex plugin %s requires unknown tool %s", p.ID, req)
			}
		}
	}
}

func TestHarnessesIncludeRexFirst(t *testing.T) {
	cat := Default()
	harnesses := cat.ListHarnesses()
	if len(harnesses) < 4 {
		t.Fatalf("expected at least 4 harnesses, got %d", len(harnesses))
	}
	if harnesses[0].ID != "rex" {
		t.Fatalf("expected rex first in harnesses list, got %s", harnesses[0].ID)
	}
}

func TestPlatformStrategyResolution(t *testing.T) {
	cat := Default()
	envs := []platform.Env{
		{OS: platform.OSLinux, PackageManager: platform.PMApt},
		{OS: platform.OSLinux, PackageManager: platform.PMDnf},
		{OS: platform.OSLinux, PackageManager: platform.PMPacman},
		{OS: platform.OSDarwin, PackageManager: platform.PMBrew},
		{OS: platform.OSWindows, PackageManager: platform.PMWinget},
		{OS: platform.OSWindows, PackageManager: platform.PMChoco},
	}

	for _, tool := range cat.ListTools() {
		for _, env := range envs {
			res := cat.ResolveStrategy(tool, env, platform.ActionInstall)
			if !res.Supported && res.ManualNote == "" {
				t.Errorf("tool %s has neither install command nor manual note on %s/%s", tool.ID, env.OS, env.PackageManager)
			}
		}
	}

	// Verify critical exact install commands.
	rexLinux, _ := cat.Tool("rex")
	rRes := cat.ResolveStrategy(rexLinux, platform.Env{OS: platform.OSLinux, PackageManager: platform.PMApt}, platform.ActionInstall)
	if !rRes.Supported || !strings.Contains(rRes.Commands[0], "pkgs.superlogical.com/rex/install.sh") {
		t.Fatalf("unexpected rex linux install command: %+v", rRes)
	}

	orcaDarwin, _ := cat.Tool("orca")
	oRes := cat.ResolveStrategy(orcaDarwin, platform.Env{OS: platform.OSDarwin, PackageManager: platform.PMBrew}, platform.ActionInstall)
	if !oRes.Supported || oRes.Commands[0] != "brew install --cask stablyai/orca/orca" {
		t.Fatalf("unexpected orca darwin install command: %+v", oRes)
	}

	zedWin, _ := cat.Tool("zed")
	zRes := cat.ResolveStrategy(zedWin, platform.Env{OS: platform.OSWindows, PackageManager: platform.PMWinget}, platform.ActionInstall)
	if !zRes.Supported || !strings.Contains(zRes.Commands[0], "ZedIndustries.Zed") {
		t.Fatalf("unexpected zed windows install command: %+v", zRes)
	}

	claudeLinux, _ := cat.Tool("claude-code")
	cRes := cat.ResolveStrategy(claudeLinux, platform.Env{OS: platform.OSLinux, PackageManager: platform.PMApt}, platform.ActionInstall)
	if !cRes.Supported || !strings.Contains(cRes.Commands[0], "claude.ai/install.sh") {
		t.Fatalf("unexpected claude-code linux install command: %+v", cRes)
	}

	// codex only requires node on Windows, not Linux.
	codex, _ := cat.Tool("codex")
	if len(codex.RequirementsForOS(platform.OSLinux)) != 0 {
		t.Fatalf("expected codex to have no prerequisites on Linux, got %v", codex.RequirementsForOS(platform.OSLinux))
	}
	if len(codex.RequirementsForOS(platform.OSWindows)) != 1 || codex.RequirementsForOS(platform.OSWindows)[0] != "node" {
		t.Fatalf("expected codex to require node on Windows, got %v", codex.RequirementsForOS(platform.OSWindows))
	}
}
