package catalog

import "github.com/theDeemoonn/DevOrchestrator/internal/platform"

func aiTools() []Tool {
	return []Tool{
		// ===== AI Coding Agents =====
		{
			ID:          "claude-code",
			Name:        "Claude Code",
			Category:    CategoryAIAgent,
			Tags:        []string{"ai", "agent", "cli"},
			Description: "Anthropic's agentic terminal coding assistant",
			Homepage:    "https://code.claude.com/docs/en/setup",
			CheckBin:    "claude",
			VersionCmd:  []string{"claude", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					PreferCustom: true,
					InstallCmds:  []string{"curl -fsSL https://claude.ai/install.sh | bash"},
					UpdateCmds:   []string{"claude update"},
				},
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{
						platform.PMBrew: "--cask claude-code",
					},
					InstallCmds: []string{"curl -fsSL https://claude.ai/install.sh | bash"},
					UpdateCmds:  []string{"claude update"},
				},
				platform.OSWindows: {
					PreferCustom: true,
					InstallCmds:  []string{"irm https://claude.ai/install.ps1 | iex"},
					UpdateCmds:   []string{"claude update"},
				},
			},
		},
		{
			ID:          "codex",
			Name:        "OpenAI Codex CLI",
			Category:    CategoryAIAgent,
			Tags:        []string{"ai", "agent", "cli"},
			Description: "OpenAI's open-source terminal coding agent",
			Homepage:    "https://github.com/openai/codex",
			CheckBin:    "codex",
			VersionCmd:  []string{"codex", "--version"},
			RequiresByOS: map[platform.OS][]string{
				platform.OSWindows: {"node"},
			},
			LockGroup: "npm",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					PreferCustom: true,
					InstallCmds:  []string{"curl -fsSL https://chatgpt.com/codex/install.sh | sh"},
					UpdateCmds:   []string{"curl -fsSL https://chatgpt.com/codex/install.sh | sh"},
				},
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{
						platform.PMBrew: "--cask codex",
					},
					InstallCmds: []string{"curl -fsSL https://chatgpt.com/codex/install.sh | sh"},
					UpdateCmds:  []string{"curl -fsSL https://chatgpt.com/codex/install.sh | sh"},
				},
				platform.OSWindows: {
					InstallCmds:   []string{"npm install -g @openai/codex"},
					UpdateCmds:    []string{"npm update -g @openai/codex"},
					UninstallCmds: []string{"npm uninstall -g @openai/codex"},
				},
			},
		},
		{
			ID:          "opencode",
			Name:        "OpenCode",
			Category:    CategoryAIAgent,
			Tags:        []string{"ai", "agent", "cli", "oss"},
			Description: "MIT-licensed model-agnostic terminal coding agent",
			Homepage:    "https://opencode.ai",
			CheckBin:    "opencode",
			VersionCmd:  []string{"opencode", "--version"},
			RequiresByOS: map[platform.OS][]string{
				platform.OSWindows: {"node"},
			},
			LockGroup: "npm",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					PreferCustom: true,
					InstallCmds:  []string{"curl -fsSL https://opencode.ai/install | bash"},
					UpdateCmds:   []string{"curl -fsSL https://opencode.ai/install | bash"},
				},
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{
						platform.PMBrew: "opencode",
					},
					InstallCmds: []string{"curl -fsSL https://opencode.ai/install | bash"},
					UpdateCmds:  []string{"curl -fsSL https://opencode.ai/install | bash"},
				},
				platform.OSWindows: {
					InstallCmds:   []string{"npm install -g @opencode/cli"},
					UpdateCmds:    []string{"npm update -g @opencode/cli"},
					UninstallCmds: []string{"npm uninstall -g @opencode/cli"},
				},
			},
		},
		{
			ID:          "antigravity",
			Name:        "Google Antigravity CLI",
			Category:    CategoryAIAgent,
			Tags:        []string{"ai", "agent", "cli"},
			Description: "Google's Go-based terminal coding agent (agy, successor to Gemini CLI)",
			Homepage:    "https://antigravity.google/docs/install/",
			CheckBin:    "agy",
			VersionCmd:  []string{"agy", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					PreferCustom: true,
					InstallCmds:  []string{"curl -fsSL https://antigravity.google/cli/install.sh | bash"},
					UpdateCmds:   []string{"curl -fsSL https://antigravity.google/cli/install.sh | bash"},
				},
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{
						platform.PMBrew: "--cask antigravity-cli",
					},
					InstallCmds: []string{"curl -fsSL https://antigravity.google/cli/install.sh | bash"},
					UpdateCmds:  []string{"curl -fsSL https://antigravity.google/cli/install.sh | bash"},
				},
				platform.OSWindows: {
					PreferCustom: true,
					InstallCmds:  []string{"irm https://antigravity.google/cli/install.ps1 | iex"},
					UpdateCmds:   []string{"irm https://antigravity.google/cli/install.ps1 | iex"},
				},
			},
		},
		{
			ID:          "pi",
			Name:        "Pi Coding Agent",
			Category:    CategoryAIAgent,
			Tags:        []string{"ai", "agent", "harness", "rex", "oss"},
			Description: "Minimal extensible coding agent harness by Mario Zechner (native Rex status/resume integration)",
			Homepage:    "https://www.npmjs.com/package/@mariozechner/pi-coding-agent",
			CheckBin:    "pi",
			VersionCmd:  []string{"pi", "--version"},
			Requires:    []string{"node"},
			LockGroup:   "npm",
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"npm install -g @mariozechner/pi-coding-agent"},
				UpdateCmds:    []string{"npm update -g @mariozechner/pi-coding-agent"},
				UninstallCmds: []string{"npm uninstall -g @mariozechner/pi-coding-agent"},
			},
		},
		{
			ID:          "goose",
			Name:        "Goose",
			Category:    CategoryAIAgent,
			Tags:        []string{"ai", "agent", "mcp", "oss"},
			Description: "Open-source extensible AI agent (AAIF / Linux Foundation) with broad MCP support",
			Homepage:    "https://goose-docs.ai",
			CheckBin:    "goose",
			VersionCmd:  []string{"goose", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					PreferCustom: true,
					InstallCmds:  []string{"curl -fsSL https://github.com/aaif-goose/goose/releases/download/stable/download_cli.sh | bash"},
					UpdateCmds:   []string{"curl -fsSL https://github.com/aaif-goose/goose/releases/download/stable/download_cli.sh | bash"},
				},
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{
						platform.PMBrew: "block-goose-cli",
					},
					InstallCmds: []string{"curl -fsSL https://github.com/aaif-goose/goose/releases/download/stable/download_cli.sh | bash"},
					UpdateCmds:  []string{"curl -fsSL https://github.com/aaif-goose/goose/releases/download/stable/download_cli.sh | bash"},
				},
				platform.OSWindows: {
					ManualNote: "Install Goose on Windows from https://goose-docs.ai/docs/getting-started/installation/",
				},
			},
		},
		{
			ID:          "crush",
			Name:        "Crush",
			Category:    CategoryAIAgent,
			Tags:        []string{"ai", "agent", "tui", "go"},
			Description: "Charmbracelet's glamorous Go TUI coding agent with LSP and MCP support",
			Homepage:    "https://github.com/charmbracelet/crush",
			CheckBin:    "crush",
			VersionCmd:  []string{"crush", "--version"},
			RequiresByOS: map[platform.OS][]string{
				platform.OSLinux:   {"go"},
				platform.OSWindows: {"go"},
			},
			LockGroup: "go",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{
						platform.PMBrew: "charmbracelet/tap/crush",
					},
				},
			},
			AnyStrategy: &InstallStrategy{
				InstallCmds: []string{"go install github.com/charmbracelet/crush@latest"},
				UpdateCmds:  []string{"go install github.com/charmbracelet/crush@latest"},
			},
		},
		{
			ID:          "aider",
			Name:        "Aider",
			Category:    CategoryAIAgent,
			Tags:        []string{"ai", "agent", "git", "oss"},
			Description: "Git-native AI pair programmer in the terminal",
			Homepage:    "https://aider.chat",
			CheckBin:    "aider",
			VersionCmd:  []string{"aider", "--version"},
			Requires:    []string{"uv"},
			LockGroup:   "uv",
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"uv tool install aider-chat"},
				UpdateCmds:    []string{"uv tool upgrade aider-chat"},
				UninstallCmds: []string{"uv tool uninstall aider-chat"},
			},
		},
		{
			ID:          "cline",
			Name:        "Cline CLI",
			Category:    CategoryAIAgent,
			Tags:        []string{"ai", "agent", "cli", "oss"},
			Description: "Terminal CLI version of the Cline autonomous coding agent",
			Homepage:    "https://github.com/cline/cline",
			CheckBin:    "cline",
			Requires:    []string{"node"},
			LockGroup:   "npm",
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"npm install -g cline"},
				UpdateCmds:    []string{"npm update -g cline"},
				UninstallCmds: []string{"npm uninstall -g cline"},
			},
		},

		// ===== AI Agent Harnesses & Workbenches =====
		{
			ID:          "herdr",
			Name:        "Herdr",
			Category:    CategoryAIHarness,
			Tags:        []string{"ai", "harness", "workspace", "osc7501"},
			Description: "Multi-agent terminal workspace with session persistence and OSC 7501 agent status",
			Homepage:    "https://herdr.dev",
			CheckBin:    "herdr",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					PreferCustom: true,
					InstallCmds:  []string{"curl -fsSL https://releases.herdr.dev/app/install.sh | sh"},
					UpdateCmds:   []string{"curl -fsSL https://releases.herdr.dev/app/install.sh | sh"},
				},
				platform.OSDarwin: {
					PreferCustom: true,
					InstallCmds:  []string{"curl -fsSL https://releases.herdr.dev/app/install.sh | sh"},
					UpdateCmds:   []string{"curl -fsSL https://releases.herdr.dev/app/install.sh | sh"},
				},
				platform.OSWindows: {
					PreferCustom: true,
					InstallCmds:  []string{"irm https://releases.herdr.dev/app/install.ps1 | iex"},
					UpdateCmds:   []string{"irm https://releases.herdr.dev/app/install.ps1 | iex"},
				},
			},
		},
		{
			ID:          "herdr-core",
			Name:        "Herdr Core",
			Category:    CategoryAIHarness,
			Tags:        []string{"ai", "harness", "server"},
			Description: "Headless remote server runtime for Herdr agent workspaces",
			Homepage:    "https://herdr.dev",
			CheckBin:    "herdr-core",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					PreferCustom: true,
					InstallCmds:  []string{"curl -fsSL https://releases.herdr.dev/core/install.sh | sh"},
					UpdateCmds:   []string{"curl -fsSL https://releases.herdr.dev/core/install.sh | sh"},
				},
				platform.OSDarwin: {
					PreferCustom: true,
					InstallCmds:  []string{"curl -fsSL https://releases.herdr.dev/core/install.sh | sh"},
					UpdateCmds:   []string{"curl -fsSL https://releases.herdr.dev/core/install.sh | sh"},
				},
				platform.OSWindows: {
					PreferCustom: true,
					InstallCmds:  []string{"irm https://releases.herdr.dev/core/install.ps1 | iex"},
					UpdateCmds:   []string{"irm https://releases.herdr.dev/core/install.ps1 | iex"},
				},
			},
		},
		{
			ID:          "t3-code",
			Name:        "T3 Code",
			Category:    CategoryAIHarness,
			Tags:        []string{"ai", "harness", "worktree", "oss"},
			Description: "MIT-licensed parallel git-worktree multi-agent harness with web/desktop/mobile UI",
			Homepage:    "https://t3.codes",
			CheckBin:    "t3",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					PreferCustom: true,
					InstallCmds:  []string{"curl -fsSL https://t3.codes/install.sh | sh"},
					UpdateCmds:   []string{"curl -fsSL https://t3.codes/install.sh | sh"},
				},
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{
						platform.PMBrew: "--cask t3-code",
					},
					InstallCmds: []string{"curl -fsSL https://t3.codes/install.sh | sh"},
					UpdateCmds:  []string{"curl -fsSL https://t3.codes/install.sh | sh"},
				},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "T3Tools.T3Code",
						platform.PMScoop:  "extras/t3code",
					},
					InstallCmds: []string{"irm https://t3.codes/install.ps1 | iex"},
				},
			},
		},
		{
			ID:          "orca",
			Name:        "Orca",
			Category:    CategoryAIHarness,
			Tags:        []string{"ai", "harness", "worktree", "oss"},
			Description: "StablyAI parallel git-worktree agent workbench (desktop, mobile, remote)",
			Homepage:    "https://github.com/stablyai/orca",
			CheckBin:    "orca",
			CheckPaths: map[platform.OS][]string{
				platform.OSDarwin: {"/Applications/Orca.app"},
			},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{
						// Always use the full tap cask name to avoid colliding with unrelated formulas.
						platform.PMBrew: "--cask stablyai/orca/orca",
					},
				},
				platform.OSLinux: {
					ManualNote: "Download the Linux build of Orca from https://github.com/stablyai/orca/releases",
				},
				platform.OSWindows: {
					ManualNote: "Download the Windows build of Orca from https://github.com/stablyai/orca/releases",
				},
			},
		},
		{
			ID:          "gitbutler",
			Name:        "GitButler CLI",
			Category:    CategoryAIHarness,
			Tags:        []string{"ai", "harness", "git", "worktree"},
			Description: "Parallel agent branch management CLI (but) with agent setup hooks",
			Homepage:    "https://gitbutler.com",
			CheckBin:    "but",
			VersionCmd:  []string{"but", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					PreferCustom: true,
					InstallCmds:  []string{"curl -fsSL https://gitbutler.com/install.sh | sh"},
					UpdateCmds:   []string{"curl -fsSL https://gitbutler.com/install.sh | sh"},
				},
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{
						platform.PMBrew: "gitbutler",
					},
					InstallCmds: []string{"curl -fsSL https://gitbutler.com/install.sh | sh"},
				},
				platform.OSWindows: {
					ManualNote: "Download GitButler for Windows from https://gitbutler.com/downloads",
				},
			},
		},
		{
			ID:          "mcp-inspector",
			Name:        "MCP Inspector",
			Category:    CategoryAIHarness,
			Tags:        []string{"ai", "harness", "mcp", "debug"},
			Description: "Official developer tool for inspecting and debugging MCP servers",
			Homepage:    "https://github.com/modelcontextprotocol/inspector",
			CheckBin:    "mcp-inspector",
			Requires:    []string{"node"},
			LockGroup:   "npm",
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"npm install -g @modelcontextprotocol/inspector"},
				UpdateCmds:    []string{"npm update -g @modelcontextprotocol/inspector"},
				UninstallCmds: []string{"npm uninstall -g @modelcontextprotocol/inspector"},
			},
		},
	}
}
