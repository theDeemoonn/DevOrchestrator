package config

import (
	"fmt"
	"os"

	"github.com/theDeemoonn/DevOrchestrator/internal/catalog"
)

// Profile is a declarative DevOrchestrator environment manifest (YAML or JSON).
type Profile struct {
	Version   int            `json:"version"`
	Name      string         `json:"name,omitempty"`
	Stacks    []string       `json:"stacks,omitempty"`
	Terminals []string       `json:"terminals,omitempty"`
	Editors   []string       `json:"editors,omitempty"`
	Agents    []string       `json:"agents,omitempty"`
	Harnesses []string       `json:"harnesses,omitempty"`
	Tools     []string       `json:"tools,omitempty"`
	Plugins   PluginConfig   `json:"plugins,omitempty"`
	Options   ProfileOptions `json:"options,omitempty"`
}

// PluginConfig controls automatic plugin and editor configuration syncing.
type PluginConfig struct {
	Zed           bool     `json:"zed"`
	VSCode        bool     `json:"vscode"`
	RexSkills     bool     `json:"rex_skills"`
	NeovimAstro   bool     `json:"neovim_astro"`
	ZedExtra      []string `json:"zed_extra,omitempty"`
	VSCodeExtra   []string `json:"vscode_extra,omitempty"`
	RexPlugins    []string `json:"rex_plugins,omitempty"`
	RexTheme      string   `json:"rex_theme,omitempty"`
	ReloadRexConf bool     `json:"reload_rex_conf"`
}

// ProfileOptions configures execution behavior when applying a profile.
type ProfileOptions struct {
	IncludeOptional bool `json:"include_optional"`
	Concurrency     int  `json:"concurrency"`
	Force           bool `json:"force"`
}

// DefaultProfile generates a starter profile for the given stack IDs.
func DefaultProfile(stacks []string) Profile {
	if len(stacks) == 0 {
		stacks = []string{"essential", "go"}
	}
	return Profile{
		Version:   1,
		Name:      "my-dev-environment",
		Stacks:    catalog.UniqueStrings(stacks),
		Terminals: []string{"rex", "starship"},
		Editors:   []string{"zed"},
		Agents:    []string{"claude-code", "codex", "opencode"},
		Harnesses: []string{"rex", "herdr", "t3-code"},
		Tools:     []string{"git", "gh", "ripgrep", "fd", "fzf", "jq"},
		Plugins: PluginConfig{
			Zed:           true,
			VSCode:        false,
			RexSkills:     true,
			ReloadRexConf: true,
			RexPlugins:    []string{"rex-open", "rex-extensions"},
		},
		Options: ProfileOptions{
			IncludeOptional: false,
			Concurrency:     4,
			Force:           false,
		},
	}
}

// Load reads and parses a YAML or JSON profile from disk.
func Load(path string) (Profile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Profile{}, fmt.Errorf("read profile %s: %w", path, err)
	}
	return Parse(data)
}

// Save marshals a profile to YAML and writes it to disk.
func Save(path string, p Profile) error {
	data := MarshalYAML(p)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write profile %s: %w", path, err)
	}
	return nil
}

// Validate checks that all referenced stacks, tools, editors, terminals, agents, harnesses, and Rex plugins exist.
func (p Profile) Validate(cat *catalog.Catalog) error {
	if p.Version != 0 && p.Version != 1 {
		return fmt.Errorf("unsupported profile version %d (supported: 1)", p.Version)
	}
	if p.Options.Concurrency < 0 || p.Options.Concurrency > 32 {
		return fmt.Errorf("options.concurrency must be between 0 and 32, got %d", p.Options.Concurrency)
	}
	for _, s := range p.Stacks {
		if _, ok := cat.Stack(s); !ok {
			return fmt.Errorf("unknown stack %q", s)
		}
	}
	checkTools := func(section string, ids []string) error {
		for _, id := range ids {
			if _, ok := cat.Tool(id); !ok {
				return fmt.Errorf("unknown tool %q in %s", id, section)
			}
		}
		return nil
	}
	if err := checkTools("terminals", p.Terminals); err != nil {
		return err
	}
	if err := checkTools("editors", p.Editors); err != nil {
		return err
	}
	if err := checkTools("agents", p.Agents); err != nil {
		return err
	}
	if err := checkTools("harnesses", p.Harnesses); err != nil {
		return err
	}
	if err := checkTools("tools", p.Tools); err != nil {
		return err
	}
	for _, rp := range p.Plugins.RexPlugins {
		if _, ok := cat.RexPlugin(rp); !ok {
			return fmt.Errorf("unknown rex plugin %q in plugins.rex_plugins", rp)
		}
	}
	return nil
}

// ExpandedToolIDs collects deduplicated tool IDs across stacks and explicit sections.
func (p Profile) ExpandedToolIDs(cat *catalog.Catalog) []string {
	var ids []string
	for _, sid := range p.Stacks {
		s, ok := cat.Stack(sid)
		if !ok {
			continue
		}
		ids = append(ids, s.CoreTools...)
		if p.Options.IncludeOptional {
			ids = append(ids, s.OptionalTools...)
		}
	}
	ids = append(ids, p.Terminals...)
	ids = append(ids, p.Editors...)
	ids = append(ids, p.Agents...)
	ids = append(ids, p.Harnesses...)
	ids = append(ids, p.Tools...)
	return catalog.UniqueStrings(ids)
}
