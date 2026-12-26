package catalog

import "github.com/theDeemoonn/DevOrchestrator/internal/platform"

func coreTools() []Tool {
	return []Tool{
		// ===== Terminals, Multiplexers & Shells =====
		{
			ID:          "rex",
			Name:        "Superlogical Rex",
			Category:    CategoryTerminal,
			Tags:        []string{"terminal", "harness", "multiplexer", "ai"},
			Description: "Persistent-session terminal multiplexer for remote work and AI coding agents (OSC 7501, Lua config, Tailscale)",
			Homepage:    "https://www.superlogical.com/rex",
			CheckBin:    "rex",
			CheckPaths: map[platform.OS][]string{
				platform.OSDarwin: {"/Applications/Rex.app"},
			},
			VersionCmd: []string{"rex", "version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{
						platform.PMBrew: "--cask rex-app",
					},
					ManualNote: "Install Rex for macOS from https://www.superlogical.com/rex/download or via: brew install --cask rex-app",
				},
				platform.OSLinux: {
					PreferCustom: true,
					InstallCmds:  []string{"curl -fsSL https://pkgs.superlogical.com/rex/install.sh | sh"},
					UpdateCmds:   []string{"curl -fsSL https://pkgs.superlogical.com/rex/install.sh | sh"},
					PostInstall:  []string{"if command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ]; then rex server install; fi"},
					UninstallCmds: []string{
						"if command -v rex >/dev/null 2>&1; then rex server uninstall || true; fi",
						"rm -f \"$HOME/.local/bin/rex\"",
					},
				},
				platform.OSWindows: {
					PreferCustom: true,
					InstallCmds: []string{
						"winget source add --name rex --arg https://pkgs.superlogical.com/rex/winget --type Microsoft.Rest --explicit; winget install --id Superlogical.RexServer --source rex --accept-package-agreements --accept-source-agreements",
					},
					UpdateCmds: []string{
						"winget upgrade --id Superlogical.RexServer --source rex --accept-package-agreements --accept-source-agreements",
					},
					UninstallCmds: []string{
						"if (Get-Command rex -ErrorAction SilentlyContinue) { rex server stop; rex server uninstall }; winget uninstall --id Superlogical.RexServer",
					},
				},
			},
		},
		{
			ID:          "ghostty",
			Name:        "Ghostty",
			Category:    CategoryTerminal,
			Tags:        []string{"terminal"},
			Description: "Fast, native, feature-rich GPU-accelerated terminal emulator",
			Homepage:    "https://ghostty.org",
			CheckBin:    "ghostty",
			CheckPaths: map[platform.OS][]string{
				platform.OSDarwin: {"/Applications/Ghostty.app"},
			},
			VersionCmd: []string{"ghostty", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{
						platform.PMBrew: "--cask ghostty",
					},
				},
				platform.OSLinux: {
					Packages: map[platform.PackageManager]string{
						platform.PMPacman: "ghostty",
						platform.PMDnf:    "ghostty",
					},
					ManualNote: "Install Ghostty via your distro package or from https://ghostty.org/docs/install",
				},
				platform.OSWindows: {
					ManualNote: "Ghostty does not currently ship an official Windows build: https://ghostty.org",
				},
			},
		},
		{
			ID:          "zsh",
			Name:        "Zsh",
			Category:    CategoryTerminal,
			Tags:        []string{"shell"},
			Description: "Powerful programmable Unix shell",
			Homepage:    "https://www.zsh.org",
			CheckBin:    "zsh",
			VersionCmd:  []string{"zsh", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					Packages: map[platform.PackageManager]string{
						platform.PMApt:    "zsh",
						platform.PMDnf:    "zsh",
						platform.PMYum:    "zsh",
						platform.PMPacman: "zsh",
						platform.PMApk:    "zsh",
						platform.PMZypper: "zsh",
					},
				},
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{
						platform.PMBrew: "zsh",
					},
				},
				platform.OSWindows: {
					ManualNote: "Zsh is best used on Windows inside WSL2 (Ubuntu/Arch).",
				},
			},
		},
		{
			ID:          "oh-my-zsh",
			Name:        "Oh My Zsh",
			Category:    CategoryTerminal,
			Tags:        []string{"shell", "zsh", "plugins"},
			Description: "Community-driven framework for managing Zsh configuration and plugins",
			Homepage:    "https://ohmyz.sh",
			CheckPaths: map[platform.OS][]string{
				platform.OSLinux:  {"~/.oh-my-zsh"},
				platform.OSDarwin: {"~/.oh-my-zsh"},
			},
			RequiresByOS: map[platform.OS][]string{
				platform.OSLinux:  {"zsh", "git", "curl"},
				platform.OSDarwin: {"zsh", "git", "curl"},
			},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					PreferCustom:  true,
					InstallCmds:   []string{`RUNZSH=no CHSH=no KEEP_ZSHRC=yes sh -c "$(curl -fsSL https://raw.githubusercontent.com/ohmyzsh/ohmyzsh/master/tools/install.sh)"`},
					UpdateCmds:    []string{`git -C "$HOME/.oh-my-zsh" pull --rebase`},
					UninstallCmds: []string{`rm -rf "$HOME/.oh-my-zsh"`},
				},
				platform.OSDarwin: {
					PreferCustom:  true,
					InstallCmds:   []string{`RUNZSH=no CHSH=no KEEP_ZSHRC=yes sh -c "$(curl -fsSL https://raw.githubusercontent.com/ohmyzsh/ohmyzsh/master/tools/install.sh)"`},
					UpdateCmds:    []string{`git -C "$HOME/.oh-my-zsh" pull --rebase`},
					UninstallCmds: []string{`rm -rf "$HOME/.oh-my-zsh"`},
				},
				platform.OSWindows: {
					ManualNote: "Install Oh My Zsh inside WSL2.",
				},
			},
		},
		{
			ID:          "starship",
			Name:        "Starship",
			Category:    CategoryTerminal,
			Tags:        []string{"shell", "prompt"},
			Description: "Cross-shell minimal, fast, customizable prompt",
			Homepage:    "https://starship.rs",
			CheckBin:    "starship",
			VersionCmd:  []string{"starship", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					PreferCustom: true,
					Packages: map[platform.PackageManager]string{
						platform.PMPacman: "starship",
						platform.PMApk:    "starship",
					},
					InstallCmds:   []string{"curl -sS https://starship.rs/install.sh | sh -s -- -y"},
					UpdateCmds:    []string{"curl -sS https://starship.rs/install.sh | sh -s -- -y"},
					UninstallCmds: []string{"rm -f /usr/local/bin/starship \"$HOME/.local/bin/starship\""},
				},
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{
						platform.PMBrew: "starship",
					},
				},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "Starship.Starship",
						platform.PMChoco:  "starship",
						platform.PMScoop:  "starship",
					},
				},
			},
		},

		// ===== Editors & IDEs =====
		{
			ID:          "zed",
			Name:        "Zed",
			Category:    CategoryEditor,
			Tags:        []string{"editor", "ide", "ai"},
			Description: "High-performance multiplayer code editor with built-in AI & auto-installable language/MCP extensions",
			Homepage:    "https://zed.dev",
			CheckBin:    "zed",
			CheckPaths: map[platform.OS][]string{
				platform.OSDarwin: {"/Applications/Zed.app"},
				platform.OSLinux:  {"~/.local/bin/zed"},
			},
			VersionCmd: []string{"zed", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{
						platform.PMBrew: "--cask zed",
					},
				},
				platform.OSLinux: {
					PreferCustom:  true,
					InstallCmds:   []string{"curl -f https://zed.dev/install.sh | sh"},
					UpdateCmds:    []string{"curl -f https://zed.dev/install.sh | sh"},
					UninstallCmds: []string{"rm -rf \"$HOME/.local/zed.app\" \"$HOME/.local/bin/zed\""},
				},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "ZedIndustries.Zed",
					},
					ManualNote: "Install Zed on Windows from https://zed.dev/download or via: winget install -e --id ZedIndustries.Zed",
				},
			},
		},
		{
			ID:          "vscode",
			Name:        "Visual Studio Code",
			Category:    CategoryEditor,
			Tags:        []string{"editor", "ide"},
			Description: "Popular extensible code editor by Microsoft",
			Homepage:    "https://code.visualstudio.com",
			CheckBin:    "code",
			CheckPaths: map[platform.OS][]string{
				platform.OSDarwin: {"/Applications/Visual Studio Code.app"},
			},
			VersionCmd: []string{"code", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{
						platform.PMBrew: "--cask visual-studio-code",
					},
				},
				platform.OSLinux: {
					PreferCustom: true,
					Packages: map[platform.PackageManager]string{
						platform.PMPacman: "code",
						platform.PMDnf:    "code",
					},
					InstallCmds: []string{
						"if command -v apt-get >/dev/null 2>&1; then wget -qO- https://packages.microsoft.com/keys/microsoft.asc | gpg --dearmor > /tmp/packages.microsoft.gpg && sudo install -D -o root -g root -m 644 /tmp/packages.microsoft.gpg /etc/apt/keyrings/packages.microsoft.gpg && echo \"deb [arch=amd64,arm64,armhf signed-by=/etc/apt/keyrings/packages.microsoft.gpg] https://packages.microsoft.com/repos/code stable main\" | sudo tee /etc/apt/sources.list.d/vscode.list >/dev/null && rm -f /tmp/packages.microsoft.gpg && sudo apt-get update && sudo apt-get install -y code; elif command -v snap >/dev/null 2>&1; then sudo snap install code --classic; else echo 'Install VS Code from https://code.visualstudio.com/download'; exit 1; fi",
					},
				},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "Microsoft.VisualStudioCode",
						platform.PMChoco:  "vscode",
						platform.PMScoop:  "vscode",
					},
				},
			},
		},
		{
			ID:          "neovim",
			Name:        "Neovim",
			Category:    CategoryEditor,
			Tags:        []string{"editor", "terminal"},
			Description: "Hyperextensible Vim-based text editor (supports AstroNvim template sync)",
			Homepage:    "https://neovim.io",
			CheckBin:    "nvim",
			VersionCmd:  []string{"nvim", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					Packages: map[platform.PackageManager]string{
						platform.PMApt:    "neovim",
						platform.PMDnf:    "neovim",
						platform.PMYum:    "neovim",
						platform.PMPacman: "neovim",
						platform.PMApk:    "neovim",
						platform.PMZypper: "neovim",
					},
				},
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{
						platform.PMBrew: "neovim",
					},
				},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "Neovim.Neovim",
						platform.PMChoco:  "neovim",
						platform.PMScoop:  "neovim",
					},
				},
			},
		},
		{
			ID:          "goland",
			Name:        "GoLand",
			Category:    CategoryEditor,
			Tags:        []string{"ide", "jetbrains", "go"},
			Description: "JetBrains IDE for Go development",
			Homepage:    "https://www.jetbrains.com/go/",
			CheckBin:    "goland",
			CheckPaths: map[platform.OS][]string{
				platform.OSDarwin: {"/Applications/GoLand.app"},
			},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "--cask goland"}},
				platform.OSLinux:  {InstallCmds: []string{"sudo snap install goland --classic"}, UninstallCmds: []string{"sudo snap remove goland"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "JetBrains.GoLand",
					platform.PMChoco:  "goland",
				}},
			},
		},
		{
			ID:          "intellij-idea",
			Name:        "IntelliJ IDEA",
			Category:    CategoryEditor,
			Tags:        []string{"ide", "jetbrains", "java", "kotlin"},
			Description: "JetBrains IDE for Java and Kotlin development",
			Homepage:    "https://www.jetbrains.com/idea/",
			CheckBin:    "intellij-idea-community",
			CheckPaths: map[platform.OS][]string{
				platform.OSDarwin: {"/Applications/IntelliJ IDEA CE.app", "/Applications/IntelliJ IDEA.app"},
			},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "--cask intellij-idea-ce"}},
				platform.OSLinux:  {InstallCmds: []string{"sudo snap install intellij-idea-community --classic"}, UninstallCmds: []string{"sudo snap remove intellij-idea-community"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "JetBrains.IntelliJIDEA.Community",
					platform.PMChoco:  "intellijidea-community",
				}},
			},
		},
		{
			ID:          "pycharm",
			Name:        "PyCharm",
			Category:    CategoryEditor,
			Tags:        []string{"ide", "jetbrains", "python"},
			Description: "JetBrains IDE for Python development",
			Homepage:    "https://www.jetbrains.com/pycharm/",
			CheckBin:    "pycharm-community",
			CheckPaths: map[platform.OS][]string{
				platform.OSDarwin: {"/Applications/PyCharm CE.app", "/Applications/PyCharm.app"},
			},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "--cask pycharm-ce"}},
				platform.OSLinux:  {InstallCmds: []string{"sudo snap install pycharm-community --classic"}, UninstallCmds: []string{"sudo snap remove pycharm-community"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "JetBrains.PyCharm.Community",
					platform.PMChoco:  "pycharm-community",
				}},
			},
		},
		{
			ID:          "webstorm",
			Name:        "WebStorm",
			Category:    CategoryEditor,
			Tags:        []string{"ide", "jetbrains", "frontend"},
			Description: "JetBrains IDE for JavaScript and TypeScript",
			Homepage:    "https://www.jetbrains.com/webstorm/",
			CheckBin:    "webstorm",
			CheckPaths: map[platform.OS][]string{
				platform.OSDarwin: {"/Applications/WebStorm.app"},
			},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "--cask webstorm"}},
				platform.OSLinux:  {InstallCmds: []string{"sudo snap install webstorm --classic"}, UninstallCmds: []string{"sudo snap remove webstorm"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "JetBrains.WebStorm",
					platform.PMChoco:  "webstorm",
				}},
			},
		},
		{
			ID:          "rustrover",
			Name:        "RustRover",
			Category:    CategoryEditor,
			Tags:        []string{"ide", "jetbrains", "rust"},
			Description: "JetBrains IDE for Rust development",
			Homepage:    "https://www.jetbrains.com/rust/",
			CheckBin:    "rustrover",
			CheckPaths: map[platform.OS][]string{
				platform.OSDarwin: {"/Applications/RustRover.app"},
			},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "--cask rustrover"}},
				platform.OSLinux:  {InstallCmds: []string{"sudo snap install rustrover --classic"}, UninstallCmds: []string{"sudo snap remove rustrover"}},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "JetBrains.RustRover",
					},
					ManualNote: "Install RustRover via JetBrains Toolbox or https://www.jetbrains.com/rust/",
				},
			},
		},
		{
			ID:          "sublime-text",
			Name:        "Sublime Text",
			Category:    CategoryEditor,
			Tags:        []string{"editor"},
			Description: "Lightweight, fast cross-platform text editor",
			Homepage:    "https://www.sublimetext.com",
			CheckBin:    "subl",
			CheckPaths: map[platform.OS][]string{
				platform.OSDarwin: {"/Applications/Sublime Text.app"},
			},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "--cask sublime-text"}},
				platform.OSLinux: {
					InstallCmds: []string{"sudo snap install sublime-text --classic"},
				},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "SublimeHQ.SublimeText.4",
					platform.PMChoco:  "sublimetext4",
				}},
			},
		},

		// ===== Go Stack =====
		{
			ID:          "go",
			Name:        "Go",
			Category:    CategoryRuntime,
			Tags:        []string{"go", "runtime"},
			Description: "Go programming language compiler and toolchain",
			Homepage:    "https://go.dev",
			CheckBin:    "go",
			VersionCmd:  []string{"go", "version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					Packages: map[platform.PackageManager]string{
						platform.PMApt:    "golang-go",
						platform.PMDnf:    "golang",
						platform.PMYum:    "golang",
						platform.PMPacman: "go",
						platform.PMApk:    "go",
						platform.PMZypper: "go",
					},
				},
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{platform.PMBrew: "go"},
				},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "GoLang.Go",
						platform.PMChoco:  "golang",
						platform.PMScoop:  "go",
					},
				},
			},
		},
		{
			ID:          "gopls",
			Name:        "gopls",
			Category:    CategoryLangTool,
			Tags:        []string{"go", "lsp"},
			Description: "Official Go Language Server (LSP)",
			Homepage:    "https://go.dev/gopls/",
			CheckBin:    "gopls",
			VersionCmd:  []string{"gopls", "version"},
			Requires:    []string{"go"},
			LockGroup:   "go",
			AnyStrategy: &InstallStrategy{
				InstallCmds: []string{"go install golang.org/x/tools/gopls@latest"},
				UpdateCmds:  []string{"go install golang.org/x/tools/gopls@latest"},
			},
		},
		{
			ID:          "golangci-lint",
			Name:        "golangci-lint",
			Category:    CategoryLangTool,
			Tags:        []string{"go", "linter"},
			Description: "Fast parallel Go linters runner",
			Homepage:    "https://golangci-lint.run",
			CheckBin:    "golangci-lint",
			VersionCmd:  []string{"golangci-lint", "--version"},
			RequiresByOS: map[platform.OS][]string{
				platform.OSLinux: {"go"},
			},
			LockGroup: "go",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{platform.PMBrew: "golangci-lint"},
				},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "GolangCI.golangci-lint",
						platform.PMChoco:  "golangci-lint",
						platform.PMScoop:  "golangci-lint",
					},
				},
			},
			AnyStrategy: &InstallStrategy{
				InstallCmds: []string{"go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"},
				UpdateCmds:  []string{"go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"},
			},
		},
		{
			ID:          "delve",
			Name:        "Delve",
			Category:    CategoryLangTool,
			Tags:        []string{"go", "debugger", "dap"},
			Description: "Debugger for the Go programming language",
			Homepage:    "https://github.com/go-delve/delve",
			CheckBin:    "dlv",
			VersionCmd:  []string{"dlv", "version"},
			Requires:    []string{"go"},
			LockGroup:   "go",
			AnyStrategy: &InstallStrategy{
				InstallCmds: []string{"go install github.com/go-delve/delve/cmd/dlv@latest"},
				UpdateCmds:  []string{"go install github.com/go-delve/delve/cmd/dlv@latest"},
			},
		},
		{
			ID:          "air",
			Name:        "Air",
			Category:    CategoryLangTool,
			Tags:        []string{"go", "dev"},
			Description: "Live reload tool for Go apps",
			Homepage:    "https://github.com/air-verse/air",
			CheckBin:    "air",
			Requires:    []string{"go"},
			LockGroup:   "go",
			AnyStrategy: &InstallStrategy{
				InstallCmds: []string{"go install github.com/air-verse/air@latest"},
				UpdateCmds:  []string{"go install github.com/air-verse/air@latest"},
			},
		},
		{
			ID:          "templ",
			Name:        "templ",
			Category:    CategoryLangTool,
			Tags:        []string{"go", "templates", "frontend"},
			Description: "Type-safe HTML templating language for Go",
			Homepage:    "https://templ.guide",
			CheckBin:    "templ",
			VersionCmd:  []string{"templ", "version"},
			Requires:    []string{"go"},
			LockGroup:   "go",
			AnyStrategy: &InstallStrategy{
				InstallCmds: []string{"go install github.com/a-h/templ/cmd/templ@latest"},
				UpdateCmds:  []string{"go install github.com/a-h/templ/cmd/templ@latest"},
			},
		},
		{
			ID:          "govulncheck",
			Name:        "govulncheck",
			Category:    CategoryLangTool,
			Tags:        []string{"go", "security"},
			Description: "Official Go vulnerability checker",
			Homepage:    "https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck",
			CheckBin:    "govulncheck",
			Requires:    []string{"go"},
			LockGroup:   "go",
			AnyStrategy: &InstallStrategy{
				InstallCmds: []string{"go install golang.org/x/vuln/cmd/govulncheck@latest"},
				UpdateCmds:  []string{"go install golang.org/x/vuln/cmd/govulncheck@latest"},
			},
		},
		{
			ID:          "staticcheck",
			Name:        "staticcheck",
			Category:    CategoryLangTool,
			Tags:        []string{"go", "linter"},
			Description: "Advanced static analysis linter for Go",
			Homepage:    "https://staticcheck.dev",
			CheckBin:    "staticcheck",
			VersionCmd:  []string{"staticcheck", "--version"},
			Requires:    []string{"go"},
			LockGroup:   "go",
			AnyStrategy: &InstallStrategy{
				InstallCmds: []string{"go install honnef.co/go/tools/cmd/staticcheck@latest"},
				UpdateCmds:  []string{"go install honnef.co/go/tools/cmd/staticcheck@latest"},
			},
		},

		// ===== Frontend / TypeScript Stack =====
		{
			ID:          "node",
			Name:        "Node.js",
			Category:    CategoryRuntime,
			Tags:        []string{"frontend", "js", "runtime"},
			Description: "JavaScript runtime built on V8 (includes npm)",
			Homepage:    "https://nodejs.org",
			CheckBin:    "node",
			VersionCmd:  []string{"node", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					Packages: map[platform.PackageManager]string{
						platform.PMApt:    "nodejs npm",
						platform.PMDnf:    "nodejs npm",
						platform.PMYum:    "nodejs npm",
						platform.PMPacman: "nodejs npm",
						platform.PMApk:    "nodejs npm",
						platform.PMZypper: "nodejs npm",
					},
				},
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{platform.PMBrew: "node"},
				},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "OpenJS.NodeJS.LTS",
						platform.PMChoco:  "nodejs-lts",
						platform.PMScoop:  "nodejs-lts",
					},
				},
			},
		},
		{
			ID:          "pnpm",
			Name:        "pnpm",
			Category:    CategoryLangTool,
			Tags:        []string{"frontend", "pkg-manager"},
			Description: "Fast, disk-space efficient Node.js package manager",
			Homepage:    "https://pnpm.io",
			CheckBin:    "pnpm",
			VersionCmd:  []string{"pnpm", "--version"},
			RequiresByOS: map[platform.OS][]string{
				platform.OSLinux: {"node"},
			},
			LockGroup: "npm",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{platform.PMBrew: "pnpm"},
				},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "pnpm.pnpm",
						platform.PMScoop:  "pnpm",
					},
				},
			},
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"npm install -g pnpm"},
				UpdateCmds:    []string{"npm update -g pnpm"},
				UninstallCmds: []string{"npm uninstall -g pnpm"},
			},
		},
		{
			ID:          "bun",
			Name:        "Bun",
			Category:    CategoryRuntime,
			Tags:        []string{"frontend", "js", "runtime", "pkg-manager"},
			Description: "Fast all-in-one JavaScript runtime, bundler, and package manager",
			Homepage:    "https://bun.sh",
			CheckBin:    "bun",
			VersionCmd:  []string{"bun", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					PreferCustom: true,
					InstallCmds:  []string{"curl -fsSL https://bun.sh/install | bash"},
					UpdateCmds:   []string{"bun upgrade"},
				},
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{platform.PMBrew: "oven-sh/bun/bun"},
				},
				platform.OSWindows: {
					PreferCustom: true,
					InstallCmds:  []string{"irm bun.sh/install.ps1 | iex"},
					UpdateCmds:   []string{"bun upgrade"},
				},
			},
		},
		{
			ID:          "yarn",
			Name:        "Yarn",
			Category:    CategoryLangTool,
			Tags:        []string{"frontend", "pkg-manager"},
			Description: "Alternative JavaScript package manager",
			Homepage:    "https://yarnpkg.com",
			CheckBin:    "yarn",
			VersionCmd:  []string{"yarn", "--version"},
			Requires:    []string{"node"},
			LockGroup:   "npm",
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"npm install -g yarn"},
				UpdateCmds:    []string{"npm update -g yarn"},
				UninstallCmds: []string{"npm uninstall -g yarn"},
			},
		},
		{
			ID:          "typescript",
			Name:        "TypeScript",
			Category:    CategoryLangTool,
			Tags:        []string{"frontend", "ts"},
			Description: "TypeScript compiler (tsc)",
			Homepage:    "https://www.typescriptlang.org",
			CheckBin:    "tsc",
			VersionCmd:  []string{"tsc", "--version"},
			Requires:    []string{"node"},
			LockGroup:   "npm",
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"npm install -g typescript"},
				UpdateCmds:    []string{"npm update -g typescript"},
				UninstallCmds: []string{"npm uninstall -g typescript"},
			},
		},
		{
			ID:          "ts-ls",
			Name:        "TypeScript Language Server",
			Category:    CategoryLangTool,
			Tags:        []string{"frontend", "ts", "lsp"},
			Description: "Language Server Protocol implementation for TypeScript and JavaScript",
			Homepage:    "https://github.com/typescript-language-server/typescript-language-server",
			CheckBin:    "typescript-language-server",
			Requires:    []string{"node", "typescript"},
			LockGroup:   "npm",
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"npm install -g typescript-language-server typescript"},
				UpdateCmds:    []string{"npm update -g typescript-language-server"},
				UninstallCmds: []string{"npm uninstall -g typescript-language-server"},
			},
		},
		{
			ID:          "biome",
			Name:        "Biome",
			Category:    CategoryLangTool,
			Tags:        []string{"frontend", "linter", "formatter"},
			Description: "Ultra-fast formatter and linter for JS/TS/JSON/CSS",
			Homepage:    "https://biomejs.dev",
			CheckBin:    "biome",
			VersionCmd:  []string{"biome", "--version"},
			RequiresByOS: map[platform.OS][]string{
				platform.OSLinux:   {"node"},
				platform.OSWindows: {"node"},
			},
			LockGroup: "npm",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "biome"}},
			},
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"npm install -g @biomejs/biome"},
				UpdateCmds:    []string{"npm update -g @biomejs/biome"},
				UninstallCmds: []string{"npm uninstall -g @biomejs/biome"},
			},
		},
		{
			ID:          "eslint",
			Name:        "ESLint",
			Category:    CategoryLangTool,
			Tags:        []string{"frontend", "linter"},
			Description: "Pluggable linter for JavaScript and TypeScript",
			Homepage:    "https://eslint.org",
			CheckBin:    "eslint",
			VersionCmd:  []string{"eslint", "--version"},
			Requires:    []string{"node"},
			LockGroup:   "npm",
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"npm install -g eslint"},
				UpdateCmds:    []string{"npm update -g eslint"},
				UninstallCmds: []string{"npm uninstall -g eslint"},
			},
		},
		{
			ID:          "prettier",
			Name:        "Prettier",
			Category:    CategoryLangTool,
			Tags:        []string{"frontend", "formatter"},
			Description: "Opinionated code formatter for web stacks",
			Homepage:    "https://prettier.io",
			CheckBin:    "prettier",
			VersionCmd:  []string{"prettier", "--version"},
			Requires:    []string{"node"},
			LockGroup:   "npm",
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"npm install -g prettier"},
				UpdateCmds:    []string{"npm update -g prettier"},
				UninstallCmds: []string{"npm uninstall -g prettier"},
			},
		},

		// ===== Python Stack =====
		{
			ID:          "python",
			Name:        "Python 3",
			Category:    CategoryRuntime,
			Tags:        []string{"python", "runtime"},
			Description: "Python 3 interpreter and standard tooling",
			Homepage:    "https://www.python.org",
			CheckBin:    "python3",
			VersionCmd:  []string{"python3", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					Packages: map[platform.PackageManager]string{
						platform.PMApt:    "python3 python3-pip python3-venv",
						platform.PMDnf:    "python3 python3-pip",
						platform.PMYum:    "python3 python3-pip",
						platform.PMPacman: "python python-pip",
						platform.PMApk:    "python3 py3-pip",
						platform.PMZypper: "python3 python3-pip",
					},
				},
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{platform.PMBrew: "python"},
				},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "Python.Python.3.12",
						platform.PMChoco:  "python3",
						platform.PMScoop:  "python",
					},
				},
			},
		},
		{
			ID:          "uv",
			Name:        "uv",
			Category:    CategoryLangTool,
			Tags:        []string{"python", "pkg-manager"},
			Description: "Extremely fast Python package, venv, and tool manager by Astral",
			Homepage:    "https://docs.astral.sh/uv/",
			CheckBin:    "uv",
			VersionCmd:  []string{"uv", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					PreferCustom: true,
					InstallCmds:  []string{"curl -LsSf https://astral.sh/uv/install.sh | sh"},
					UpdateCmds:   []string{"uv self update"},
				},
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{platform.PMBrew: "uv"},
				},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "astral-sh.uv",
						platform.PMScoop:  "uv",
					},
					InstallCmds: []string{`powershell -ExecutionPolicy ByPass -c "irm https://astral.sh/uv/install.ps1 | iex"`},
				},
			},
		},
		{
			ID:          "ruff",
			Name:        "Ruff",
			Category:    CategoryLangTool,
			Tags:        []string{"python", "linter", "formatter"},
			Description: "Fast Python linter and code formatter written in Rust",
			Homepage:    "https://docs.astral.sh/ruff/",
			CheckBin:    "ruff",
			VersionCmd:  []string{"ruff", "--version"},
			Requires:    []string{"uv"},
			LockGroup:   "uv",
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"uv tool install ruff"},
				UpdateCmds:    []string{"uv tool upgrade ruff"},
				UninstallCmds: []string{"uv tool uninstall ruff"},
			},
		},
		{
			ID:          "basedpyright",
			Name:        "basedpyright",
			Category:    CategoryLangTool,
			Tags:        []string{"python", "lsp", "typechecker"},
			Description: "Strict Python type checker and language server",
			Homepage:    "https://docs.basedpyright.com",
			CheckBin:    "basedpyright",
			Requires:    []string{"uv"},
			LockGroup:   "uv",
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"uv tool install basedpyright"},
				UpdateCmds:    []string{"uv tool upgrade basedpyright"},
				UninstallCmds: []string{"uv tool uninstall basedpyright"},
			},
		},
		{
			ID:          "pytest",
			Name:        "pytest",
			Category:    CategoryLangTool,
			Tags:        []string{"python", "testing"},
			Description: "Standard Python testing framework CLI",
			Homepage:    "https://docs.pytest.org",
			CheckBin:    "pytest",
			Requires:    []string{"uv"},
			LockGroup:   "uv",
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"uv tool install pytest"},
				UpdateCmds:    []string{"uv tool upgrade pytest"},
				UninstallCmds: []string{"uv tool uninstall pytest"},
			},
		},
		{
			ID:          "pipx",
			Name:        "pipx",
			Category:    CategoryLangTool,
			Tags:        []string{"python", "pkg-manager"},
			Description: "Install and run Python CLI apps in isolated environments",
			Homepage:    "https://pipx.pypa.io",
			CheckBin:    "pipx",
			Requires:    []string{"uv"},
			LockGroup:   "uv",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "pipx"}},
			},
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"uv tool install pipx"},
				UpdateCmds:    []string{"uv tool upgrade pipx"},
				UninstallCmds: []string{"uv tool uninstall pipx"},
			},
		},
		{
			ID:          "debugpy",
			Name:        "debugpy",
			Category:    CategoryLangTool,
			Tags:        []string{"python", "debugger", "dap"},
			Description: "Debug Adapter Protocol server for Python",
			Homepage:    "https://github.com/microsoft/debugpy",
			CheckBin:    "debugpy",
			Requires:    []string{"uv"},
			LockGroup:   "uv",
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"uv tool install debugpy"},
				UpdateCmds:    []string{"uv tool upgrade debugpy"},
				UninstallCmds: []string{"uv tool uninstall debugpy"},
			},
		},

		// ===== Rust Stack =====
		{
			ID:          "rustup",
			Name:        "Rust (rustup)",
			Category:    CategoryRuntime,
			Tags:        []string{"rust", "runtime"},
			Description: "Rust toolchain installer with cargo, clippy, rustfmt, and rust-analyzer",
			Homepage:    "https://rustup.rs",
			CheckBin:    "rustup",
			VersionCmd:  []string{"rustc", "--version"},
			LockGroup:   "rustup",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					PreferCustom: true,
					InstallCmds:  []string{"curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh -s -- -y"},
					UpdateCmds:   []string{"rustup update"},
					PostInstall:  []string{"rustup component add clippy rustfmt rust-analyzer"},
				},
				platform.OSDarwin: {
					PreferCustom: true,
					InstallCmds:  []string{"curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh -s -- -y"},
					UpdateCmds:   []string{"rustup update"},
					PostInstall:  []string{"rustup component add clippy rustfmt rust-analyzer"},
				},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "Rustlang.Rustup",
						platform.PMChoco:  "rustup.install",
					},
					PostInstall: []string{"rustup component add clippy rustfmt rust-analyzer"},
				},
			},
		},
		{
			ID:          "rust-analyzer",
			Name:        "rust-analyzer",
			Category:    CategoryLangTool,
			Tags:        []string{"rust", "lsp"},
			Description: "Official Language Server Protocol implementation for Rust",
			Homepage:    "https://rust-analyzer.github.io",
			CheckBin:    "rust-analyzer",
			VersionCmd:  []string{"rust-analyzer", "--version"},
			Requires:    []string{"rustup"},
			LockGroup:   "rustup",
			AnyStrategy: &InstallStrategy{
				InstallCmds: []string{"rustup component add rust-analyzer"},
				UpdateCmds:  []string{"rustup update"},
			},
		},
		{
			ID:          "cargo-nextest",
			Name:        "cargo-nextest",
			Category:    CategoryLangTool,
			Tags:        []string{"rust", "testing"},
			Description: "Next-generation test runner for Rust",
			Homepage:    "https://nexte.st",
			CheckBin:    "cargo-nextest",
			Requires:    []string{"rustup"},
			LockGroup:   "cargo",
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"cargo install cargo-nextest --locked"},
				UpdateCmds:    []string{"cargo install cargo-nextest --locked"},
				UninstallCmds: []string{"cargo uninstall cargo-nextest"},
			},
		},
		{
			ID:          "cargo-watch",
			Name:        "cargo-watch",
			Category:    CategoryLangTool,
			Tags:        []string{"rust", "dev"},
			Description: "Watch Cargo project files and run commands on change",
			Homepage:    "https://github.com/watchexec/cargo-watch",
			CheckBin:    "cargo-watch",
			Requires:    []string{"rustup"},
			LockGroup:   "cargo",
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"cargo install cargo-watch --locked"},
				UpdateCmds:    []string{"cargo install cargo-watch --locked"},
				UninstallCmds: []string{"cargo uninstall cargo-watch"},
			},
		},
		{
			ID:          "cargo-edit",
			Name:        "cargo-edit",
			Category:    CategoryLangTool,
			Tags:        []string{"rust", "pkg-manager"},
			Description: "Cargo subcommands for upgrading and managing dependencies",
			Homepage:    "https://github.com/killercup/cargo-edit",
			CheckBin:    "cargo-upgrade",
			Requires:    []string{"rustup"},
			LockGroup:   "cargo",
			AnyStrategy: &InstallStrategy{
				InstallCmds:   []string{"cargo install cargo-edit --locked"},
				UpdateCmds:    []string{"cargo install cargo-edit --locked"},
				UninstallCmds: []string{"cargo uninstall cargo-edit"},
			},
		},

		// ===== Java / Kotlin Stack =====
		{
			ID:          "openjdk",
			Name:        "OpenJDK 21 LTS",
			Category:    CategoryRuntime,
			Tags:        []string{"java", "kotlin", "runtime"},
			Description: "Java 21 Long-Term Support JDK",
			Homepage:    "https://adoptium.net",
			CheckBin:    "java",
			VersionCmd:  []string{"java", "-version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					Packages: map[platform.PackageManager]string{
						platform.PMApt:    "openjdk-21-jdk",
						platform.PMDnf:    "java-21-openjdk-devel",
						platform.PMYum:    "java-21-openjdk-devel",
						platform.PMPacman: "jdk21-openjdk",
						platform.PMApk:    "openjdk21",
						platform.PMZypper: "java-21-openjdk-devel",
					},
				},
				platform.OSDarwin: {
					Packages: map[platform.PackageManager]string{platform.PMBrew: "openjdk@21"},
				},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "EclipseAdoptium.Temurin.21.JDK",
						platform.PMChoco:  "temurin21",
						platform.PMScoop:  "temurin21-jdk",
					},
				},
			},
		},
		{
			ID:          "maven",
			Name:        "Apache Maven",
			Category:    CategoryLangTool,
			Tags:        []string{"java", "build"},
			Description: "Build automation and dependency manager for JVM projects",
			Homepage:    "https://maven.apache.org",
			CheckBin:    "mvn",
			VersionCmd:  []string{"mvn", "-version"},
			Requires:    []string{"openjdk"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					Packages: map[platform.PackageManager]string{
						platform.PMApt:    "maven",
						platform.PMDnf:    "maven",
						platform.PMYum:    "maven",
						platform.PMPacman: "maven",
						platform.PMApk:    "maven",
						platform.PMZypper: "maven",
					},
				},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "maven"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "Apache.Maven",
					platform.PMChoco:  "maven",
					platform.PMScoop:  "maven",
				}},
			},
		},
		{
			ID:          "gradle",
			Name:        "Gradle",
			Category:    CategoryLangTool,
			Tags:        []string{"java", "kotlin", "build"},
			Description: "Modern build system for Java, Kotlin, and Android",
			Homepage:    "https://gradle.org",
			CheckBin:    "gradle",
			VersionCmd:  []string{"gradle", "--version"},
			Requires:    []string{"openjdk"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					Packages: map[platform.PackageManager]string{
						platform.PMApt:    "gradle",
						platform.PMDnf:    "gradle",
						platform.PMPacman: "gradle",
						platform.PMApk:    "gradle",
						platform.PMZypper: "gradle",
					},
				},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "gradle"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "Gradle.Gradle",
					platform.PMChoco:  "gradle",
					platform.PMScoop:  "gradle",
				}},
			},
		},
		{
			ID:          "kotlin",
			Name:        "Kotlin",
			Category:    CategoryLangTool,
			Tags:        []string{"kotlin", "jvm", "runtime"},
			Description: "Kotlin compiler (kotlinc)",
			Homepage:    "https://kotlinlang.org",
			CheckBin:    "kotlinc",
			Requires:    []string{"openjdk"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "kotlin"}},
				platform.OSLinux: {
					Packages: map[platform.PackageManager]string{
						platform.PMPacman: "kotlin",
					},
					ManualNote: "Install Kotlin via SDKMAN (https://sdkman.io) or snap install kotlin --classic",
				},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMChoco: "kotlinc",
						platform.PMScoop: "kotlin",
					},
					ManualNote: "Install Kotlin on Windows via Scoop/Chocolatey or https://kotlinlang.org/docs/command-line.html",
				},
			},
		},
		{
			ID:          "ktlint",
			Name:        "ktlint",
			Category:    CategoryLangTool,
			Tags:        []string{"kotlin", "linter", "formatter"},
			Description: "Anti-bikeshedding Kotlin linter with built-in formatter",
			Homepage:    "https://pinterest.github.io/ktlint/",
			CheckBin:    "ktlint",
			Requires:    []string{"openjdk"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "ktlint"}},
				platform.OSLinux: {
					PreferCustom: true,
					InstallCmds: []string{
						`mkdir -p "$HOME/.local/bin" && curl -sSLO https://github.com/pinterest/ktlint/releases/latest/download/ktlint && chmod +x ktlint && mv ktlint "$HOME/.local/bin/ktlint"`,
					},
				},
				platform.OSWindows: {
					ManualNote: "Download ktlint from https://github.com/pinterest/ktlint/releases",
				},
			},
		},

		// ===== C / C++ Stack =====
		{
			ID:          "cmake",
			Name:        "CMake",
			Category:    CategoryLangTool,
			Tags:        []string{"cpp", "build"},
			Description: "Cross-platform build system generator",
			Homepage:    "https://cmake.org",
			CheckBin:    "cmake",
			VersionCmd:  []string{"cmake", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {Packages: map[platform.PackageManager]string{
					platform.PMApt: "cmake", platform.PMDnf: "cmake", platform.PMYum: "cmake",
					platform.PMPacman: "cmake", platform.PMApk: "cmake", platform.PMZypper: "cmake",
				}},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "cmake"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "Kitware.CMake", platform.PMChoco: "cmake", platform.PMScoop: "cmake",
				}},
			},
		},
		{
			ID:          "ninja",
			Name:        "Ninja",
			Category:    CategoryLangTool,
			Tags:        []string{"cpp", "build"},
			Description: "Small, fast build system focused on speed",
			Homepage:    "https://ninja-build.org",
			CheckBin:    "ninja",
			VersionCmd:  []string{"ninja", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {Packages: map[platform.PackageManager]string{
					platform.PMApt: "ninja-build", platform.PMDnf: "ninja-build", platform.PMYum: "ninja-build",
					platform.PMPacman: "ninja", platform.PMApk: "ninja", platform.PMZypper: "ninja",
				}},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "ninja"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "Ninja-build.Ninja", platform.PMChoco: "ninja", platform.PMScoop: "ninja",
				}},
			},
		},
		{
			ID:          "clangd",
			Name:        "clangd",
			Category:    CategoryLangTool,
			Tags:        []string{"cpp", "lsp"},
			Description: "LLVM Language Server for C and C++",
			Homepage:    "https://clangd.llvm.org",
			CheckBin:    "clangd",
			VersionCmd:  []string{"clangd", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {Packages: map[platform.PackageManager]string{
					platform.PMApt: "clangd", platform.PMDnf: "clang-tools-extra", platform.PMYum: "clang-tools-extra",
					platform.PMPacman: "clang", platform.PMApk: "clang-extra-tools", platform.PMZypper: "clang-tools",
				}},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "llvm"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "LLVM.LLVM", platform.PMChoco: "llvm",
				}},
			},
		},
		{
			ID:          "clang-format",
			Name:        "clang-format",
			Category:    CategoryLangTool,
			Tags:        []string{"cpp", "formatter"},
			Description: "Code formatter for C/C++/Java/Protobuf",
			Homepage:    "https://clang.llvm.org/docs/ClangFormat.html",
			CheckBin:    "clang-format",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {Packages: map[platform.PackageManager]string{
					platform.PMApt: "clang-format", platform.PMDnf: "clang-tools-extra", platform.PMYum: "clang-tools-extra",
					platform.PMPacman: "clang", platform.PMApk: "clang-extra-tools", platform.PMZypper: "clang-tools",
				}},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "clang-format"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "LLVM.LLVM", platform.PMChoco: "llvm",
				}},
			},
		},
		{
			ID:          "lldb",
			Name:        "LLDB",
			Category:    CategoryLangTool,
			Tags:        []string{"cpp", "rust", "debugger"},
			Description: "LLVM next-generation high-performance debugger",
			Homepage:    "https://lldb.llvm.org",
			CheckBin:    "lldb",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {Packages: map[platform.PackageManager]string{
					platform.PMApt: "lldb", platform.PMDnf: "lldb", platform.PMPacman: "lldb",
					platform.PMApk: "lldb", platform.PMZypper: "lldb",
				}},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "llvm"}},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "LLVM.LLVM",
						platform.PMChoco:  "llvm",
					},
					ManualNote: "Install LLVM/LLDB from https://releases.llvm.org",
				},
			},
		},

		// ===== Essential & DevOps CLI Tools =====
		{
			ID:          "git",
			Name:        "Git",
			Category:    CategoryEssential,
			Tags:        []string{"vcs", "essential"},
			Description: "Distributed version control system",
			Homepage:    "https://git-scm.com",
			CheckBin:    "git",
			VersionCmd:  []string{"git", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {Packages: map[platform.PackageManager]string{
					platform.PMApt: "git", platform.PMDnf: "git", platform.PMYum: "git",
					platform.PMPacman: "git", platform.PMApk: "git", platform.PMZypper: "git",
				}},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "git"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "Git.Git", platform.PMChoco: "git", platform.PMScoop: "git",
				}},
			},
		},
		{
			ID:          "gh",
			Name:        "GitHub CLI",
			Category:    CategoryEssential,
			Tags:        []string{"vcs", "github", "essential"},
			Description: "Official GitHub command-line tool",
			Homepage:    "https://cli.github.com",
			CheckBin:    "gh",
			VersionCmd:  []string{"gh", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {Packages: map[platform.PackageManager]string{
					platform.PMApt: "gh", platform.PMDnf: "gh", platform.PMYum: "gh",
					platform.PMPacman: "github-cli", platform.PMApk: "github-cli", platform.PMZypper: "gh",
				}},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "gh"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "GitHub.cli", platform.PMChoco: "gh", platform.PMScoop: "gh",
				}},
			},
		},
		{
			ID:          "curl",
			Name:        "curl",
			Category:    CategoryEssential,
			Tags:        []string{"essential", "network"},
			Description: "Command-line tool for transferring data with URLs",
			Homepage:    "https://curl.se",
			CheckBin:    "curl",
			VersionCmd:  []string{"curl", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {Packages: map[platform.PackageManager]string{
					platform.PMApt: "curl", platform.PMDnf: "curl", platform.PMYum: "curl",
					platform.PMPacman: "curl", platform.PMApk: "curl", platform.PMZypper: "curl",
				}},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "curl"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "cURL.cURL", platform.PMChoco: "curl", platform.PMScoop: "curl",
				}},
			},
		},
		{
			ID:          "jq",
			Name:        "jq",
			Category:    CategoryEssential,
			Tags:        []string{"essential", "json"},
			Description: "Lightweight command-line JSON processor",
			Homepage:    "https://jqlang.org",
			CheckBin:    "jq",
			VersionCmd:  []string{"jq", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {Packages: map[platform.PackageManager]string{
					platform.PMApt: "jq", platform.PMDnf: "jq", platform.PMYum: "jq",
					platform.PMPacman: "jq", platform.PMApk: "jq", platform.PMZypper: "jq",
				}},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "jq"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "jqlang.jq", platform.PMChoco: "jq", platform.PMScoop: "jq",
				}},
			},
		},
		{
			ID:          "ripgrep",
			Name:        "ripgrep",
			Category:    CategoryEssential,
			Tags:        []string{"essential", "search"},
			Description: "Ultra-fast recursive line search tool (rg)",
			Homepage:    "https://github.com/BurntSushi/ripgrep",
			CheckBin:    "rg",
			VersionCmd:  []string{"rg", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {Packages: map[platform.PackageManager]string{
					platform.PMApt: "ripgrep", platform.PMDnf: "ripgrep", platform.PMYum: "ripgrep",
					platform.PMPacman: "ripgrep", platform.PMApk: "ripgrep", platform.PMZypper: "ripgrep",
				}},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "ripgrep"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "BurntSushi.ripgrep.MSVC", platform.PMChoco: "ripgrep", platform.PMScoop: "ripgrep",
				}},
			},
		},
		{
			ID:          "fd",
			Name:        "fd",
			Category:    CategoryEssential,
			Tags:        []string{"essential", "search"},
			Description: "Fast, user-friendly alternative to find",
			Homepage:    "https://github.com/sharkdp/fd",
			CheckBin:    "fd",
			VersionCmd:  []string{"fd", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {Packages: map[platform.PackageManager]string{
					platform.PMApt: "fd-find", platform.PMDnf: "fd-find", platform.PMPacman: "fd",
					platform.PMApk: "fd", platform.PMZypper: "fd",
				}},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "fd"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "sharkdp.fd", platform.PMChoco: "fd", platform.PMScoop: "fd",
				}},
			},
		},
		{
			ID:          "fzf",
			Name:        "fzf",
			Category:    CategoryEssential,
			Tags:        []string{"essential", "search"},
			Description: "General-purpose command-line fuzzy finder",
			Homepage:    "https://github.com/junegunn/fzf",
			CheckBin:    "fzf",
			VersionCmd:  []string{"fzf", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {Packages: map[platform.PackageManager]string{
					platform.PMApt: "fzf", platform.PMDnf: "fzf", platform.PMPacman: "fzf",
					platform.PMApk: "fzf", platform.PMZypper: "fzf",
				}},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "fzf"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "junegunn.fzf", platform.PMChoco: "fzf", platform.PMScoop: "fzf",
				}},
			},
		},
		{
			ID:          "bat",
			Name:        "bat",
			Category:    CategoryEssential,
			Tags:        []string{"essential", "cli"},
			Description: "cat clone with syntax highlighting and Git integration",
			Homepage:    "https://github.com/sharkdp/bat",
			CheckBin:    "bat",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {Packages: map[platform.PackageManager]string{
					platform.PMApt: "bat", platform.PMDnf: "bat", platform.PMPacman: "bat",
					platform.PMApk: "bat", platform.PMZypper: "bat",
				}},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "bat"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "sharkdp.bat", platform.PMChoco: "bat", platform.PMScoop: "bat",
				}},
			},
		},
		{
			ID:          "eza",
			Name:        "eza",
			Category:    CategoryEssential,
			Tags:        []string{"essential", "cli"},
			Description: "Modern replacement for ls with Git status and icons",
			Homepage:    "https://eza.rocks",
			CheckBin:    "eza",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {Packages: map[platform.PackageManager]string{
					platform.PMApt: "eza", platform.PMDnf: "eza", platform.PMPacman: "eza",
					platform.PMApk: "eza", platform.PMZypper: "eza",
				}},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "eza"}},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "eza-community.eza", platform.PMScoop: "eza",
					},
					ManualNote: "Install eza on Windows via winget/scoop or https://github.com/eza-community/eza/releases",
				},
			},
		},
		{
			ID:          "zoxide",
			Name:        "zoxide",
			Category:    CategoryEssential,
			Tags:        []string{"essential", "cli"},
			Description: "Smarter cd command inspired by z and autojump",
			Homepage:    "https://github.com/ajeetdsouza/zoxide",
			CheckBin:    "zoxide",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					Packages: map[platform.PackageManager]string{
						platform.PMApt: "zoxide", platform.PMDnf: "zoxide", platform.PMPacman: "zoxide",
						platform.PMApk: "zoxide", platform.PMZypper: "zoxide",
					},
					InstallCmds: []string{"curl -sSfL https://raw.githubusercontent.com/ajeetdsouza/zoxide/main/install.sh | sh"},
				},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "zoxide"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "ajeetdsouza.zoxide", platform.PMChoco: "zoxide", platform.PMScoop: "zoxide",
				}},
			},
		},
		{
			ID:          "lazygit",
			Name:        "lazygit",
			Category:    CategoryEssential,
			Tags:        []string{"essential", "vcs", "tui"},
			Description: "Simple terminal UI for git commands",
			Homepage:    "https://github.com/jesseduffield/lazygit",
			CheckBin:    "lazygit",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					Packages: map[platform.PackageManager]string{
						platform.PMPacman: "lazygit", platform.PMDnf: "lazygit", platform.PMZypper: "lazygit",
					},
					ManualNote: "Install lazygit from https://github.com/jesseduffield/lazygit/releases or via go install github.com/jesseduffield/lazygit@latest",
				},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "lazygit"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "JesseDuffield.lazygit", platform.PMChoco: "lazygit", platform.PMScoop: "lazygit",
				}},
			},
		},
		{
			ID:          "git-delta",
			Name:        "git-delta",
			Category:    CategoryEssential,
			Tags:        []string{"essential", "vcs"},
			Description: "Syntax-highlighting pager for git, diff, and grep output",
			Homepage:    "https://dandavison.github.io/delta/",
			CheckBin:    "delta",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					Packages: map[platform.PackageManager]string{
						platform.PMApt: "git-delta", platform.PMDnf: "git-delta", platform.PMPacman: "git-delta",
						platform.PMApk: "delta", platform.PMZypper: "git-delta",
					},
				},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "git-delta"}},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "dandavison.delta", platform.PMScoop: "delta",
					},
					ManualNote: "Install git-delta on Windows via winget/scoop or https://github.com/dandavison/delta/releases",
				},
			},
		},
		{
			ID:          "mise",
			Name:        "mise",
			Category:    CategoryEssential,
			Tags:        []string{"essential", "runtime-manager"},
			Description: "Polyglot dev tool version manager, env vars, and task runner",
			Homepage:    "https://mise.jdx.dev",
			CheckBin:    "mise",
			VersionCmd:  []string{"mise", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					PreferCustom: true,
					InstallCmds:  []string{"curl https://mise.run | sh"},
					UpdateCmds:   []string{"mise self-update -y"},
				},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "mise"}},
				platform.OSWindows: {
					Packages: map[platform.PackageManager]string{
						platform.PMWinget: "jdx.mise", platform.PMScoop: "mise",
					},
					ManualNote: "Install mise on Windows via winget/scoop or https://mise.jdx.dev/installing-mise.html",
				},
			},
		},
		{
			ID:          "docker",
			Name:        "Docker",
			Category:    CategoryEssential,
			Tags:        []string{"devops", "containers"},
			Description: "Container runtime and build tooling",
			Homepage:    "https://www.docker.com",
			CheckBin:    "docker",
			VersionCmd:  []string{"docker", "--version"},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					Packages: map[platform.PackageManager]string{
						platform.PMApt: "docker.io", platform.PMDnf: "docker", platform.PMYum: "docker",
						platform.PMPacman: "docker", platform.PMApk: "docker", platform.PMZypper: "docker",
					},
				},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "--cask docker"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "Docker.DockerDesktop", platform.PMChoco: "docker-desktop",
				}},
			},
		},
		{
			ID:          "kubectl",
			Name:        "kubectl",
			Category:    CategoryEssential,
			Tags:        []string{"devops", "kubernetes"},
			Description: "Kubernetes command-line control tool",
			Homepage:    "https://kubernetes.io/docs/reference/kubectl/",
			CheckBin:    "kubectl",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					Packages: map[platform.PackageManager]string{
						platform.PMPacman: "kubectl", platform.PMApk: "kubectl",
					},
					InstallCmds: []string{
						`mkdir -p "$HOME/.local/bin" && ARCH=$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/') && VER=$(curl -fsSL https://dl.k8s.io/release/stable.txt) && curl -fsSL "https://dl.k8s.io/release/${VER}/bin/linux/${ARCH}/kubectl" -o "$HOME/.local/bin/kubectl" && chmod +x "$HOME/.local/bin/kubectl"`,
					},
				},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "kubernetes-cli"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "Kubernetes.kubectl", platform.PMChoco: "kubernetes-cli", platform.PMScoop: "kubectl",
				}},
			},
		},
		{
			ID:          "helm",
			Name:        "Helm",
			Category:    CategoryEssential,
			Tags:        []string{"devops", "kubernetes"},
			Description: "Package manager for Kubernetes",
			Homepage:    "https://helm.sh",
			CheckBin:    "helm",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					PreferCustom: true,
					Packages: map[platform.PackageManager]string{
						platform.PMPacman: "helm", platform.PMApk: "helm",
					},
					InstallCmds: []string{"curl -fsSL https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 | bash"},
				},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "helm"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "Helm.Helm", platform.PMChoco: "kubernetes-helm", platform.PMScoop: "helm",
				}},
			},
		},
		{
			ID:          "terraform",
			Name:        "Terraform",
			Category:    CategoryEssential,
			Tags:        []string{"devops", "iac"},
			Description: "Infrastructure as Code provisioning tool",
			Homepage:    "https://www.terraform.io",
			CheckBin:    "terraform",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					Packages: map[platform.PackageManager]string{
						platform.PMPacman: "terraform", platform.PMDnf: "terraform",
					},
					ManualNote: "Install Terraform from HashiCorp's official repo: https://developer.hashicorp.com/terraform/install",
				},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "hashicorp/tap/terraform"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "Hashicorp.Terraform", platform.PMChoco: "terraform", platform.PMScoop: "terraform",
				}},
			},
		},
		{
			ID:          "k9s",
			Name:        "k9s",
			Category:    CategoryEssential,
			Tags:        []string{"devops", "kubernetes", "tui"},
			Description: "Terminal UI to interact with Kubernetes clusters",
			Homepage:    "https://k9scli.io",
			CheckBin:    "k9s",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					Packages:   map[platform.PackageManager]string{platform.PMPacman: "k9s"},
					ManualNote: "Install k9s via https://k9scli.io/topics/install/",
				},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "k9s"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "Derailed.k9s", platform.PMChoco: "k9s", platform.PMScoop: "k9s",
				}},
			},
		},
		{
			ID:          "tailscale",
			Name:        "Tailscale",
			Category:    CategoryEssential,
			Tags:        []string{"devops", "network", "rex"},
			Description: "Zero-config WireGuard mesh VPN (pairs seamlessly with Rex remote hosts)",
			Homepage:    "https://tailscale.com",
			CheckBin:    "tailscale",
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux: {
					PreferCustom: true,
					InstallCmds:  []string{"curl -fsSL https://tailscale.com/install.sh | sh"},
				},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "--cask tailscale"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "tailscale.tailscale", platform.PMChoco: "tailscale",
				}},
			},
		},
		{
			ID:          "postman",
			Name:        "Postman",
			Category:    CategoryEssential,
			Tags:        []string{"api", "http"},
			Description: "API testing and collaboration platform",
			Homepage:    "https://www.postman.com",
			CheckBin:    "postman",
			CheckPaths: map[platform.OS][]string{
				platform.OSDarwin: {"/Applications/Postman.app"},
			},
			Strategies: map[platform.OS]InstallStrategy{
				platform.OSLinux:  {InstallCmds: []string{"sudo snap install postman"}, UninstallCmds: []string{"sudo snap remove postman"}},
				platform.OSDarwin: {Packages: map[platform.PackageManager]string{platform.PMBrew: "--cask postman"}},
				platform.OSWindows: {Packages: map[platform.PackageManager]string{
					platform.PMWinget: "Postman.Postman", platform.PMChoco: "postman",
				}},
			},
		},
	}
}
