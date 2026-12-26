package catalog

func defaultRexPlugins() []RexPlugin {
	return []RexPlugin{
		{
			ID:          "rex-open",
			Name:        "rex-open",
			Description: "Quick picker for opening files, directories, URLs, commands, and SQL from any Rex pane output",
			Homepage:    "https://github.com/HaydenMeloche/rex-open",
			Requires:    []string{"rex", "curl"},
			InstallCmds: []string{
				"curl -fsSL https://raw.githubusercontent.com/HaydenMeloche/rex-open/master/install.sh | sh -s -- --yes",
			},
			UninstallCmds: []string{
				"rm -rf \"$HOME/.local/share/rex-open\" \"$HOME/.config/rex/rex_open.lua\"",
			},
			CheckPaths: []string{"~/.config/rex/rex_open.lua"},
		},
		{
			ID:          "rex-extensions",
			Name:        "rex-extensions",
			Description: "Community Rex Lua extensions bundle: GitHub PR/Issue panel, sidebar tab labels, and color themes",
			Homepage:    "https://github.com/luongnv89/rex-extensions",
			Requires:    []string{"rex", "git"},
			InstallCmds: []string{
				"mkdir -p \"$HOME/.config/rex\" && if [ -d \"$HOME/.config/rex/rex-extensions/.git\" ]; then git -C \"$HOME/.config/rex/rex-extensions\" pull --rebase; else git clone https://github.com/luongnv89/rex-extensions \"$HOME/.config/rex/rex-extensions\"; fi",
			},
			UninstallCmds: []string{
				"rm -rf \"$HOME/.config/rex/rex-extensions\"",
			},
			CheckPaths: []string{"~/.config/rex/rex-extensions"},
		},
	}
}
