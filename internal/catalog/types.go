package catalog

import (
	"fmt"
	"sort"

	"github.com/theDeemoonn/DevOrchestrator/internal/platform"
)

// Category groups tools in the catalog.
type Category string

const (
	CategoryRuntime   Category = "runtime"
	CategoryLangTool  Category = "lang-tool"
	CategoryEditor    Category = "editor"
	CategoryTerminal  Category = "terminal"
	CategoryAIAgent   Category = "ai-agent"
	CategoryAIHarness Category = "ai-harness"
	CategoryEssential Category = "essential"
)

// InstallStrategy describes how to install, update, or uninstall a tool.
type InstallStrategy struct {
	Packages      map[platform.PackageManager]string
	InstallCmds   []string
	UpdateCmds    []string
	UninstallCmds []string
	PostInstall   []string
	PreferCustom  bool
	ManualNote    string
}

// Tool represents a single installable developer tool, editor, runtime, agent, or harness.
type Tool struct {
	ID           string
	Name         string
	Category     Category
	Tags         []string
	Description  string
	Homepage     string
	CheckBin     string
	CheckPaths   map[platform.OS][]string
	VersionCmd   []string
	Requires     []string
	RequiresByOS map[platform.OS][]string
	LockGroup    string
	Strategies   map[platform.OS]InstallStrategy
	AnyStrategy  *InstallStrategy
}

// Stack groups a curated language/workflow environment with tools, editors, and plugins.
type Stack struct {
	ID                 string
	Name               string
	Description        string
	CoreTools          []string
	OptionalTools      []string
	RecommendedEditors []string
	ZedExtensions      []string
	VSCodeExtensions   []string
	DefaultAgents      []string
	DefaultHarnesses   []string
}

// RexPlugin describes an installable plugin or extension bundle for Superlogical Rex.
type RexPlugin struct {
	ID            string
	Name          string
	Description   string
	Homepage      string
	Requires      []string
	InstallCmds   []string
	UninstallCmds []string
	CheckPaths    []string
}

// ResolvedCommands is the concrete command plan for one tool on a target environment.
type ResolvedCommands struct {
	Commands       []string
	PostInstall    []string
	UsesPM         platform.PackageManager
	LockGroup      string
	ManualNote     string
	Supported      bool
	UnsupportedMsg string
}

// Catalog holds all indexed tools, stacks, and Rex plugins.
type Catalog struct {
	tools      []Tool
	toolByID   map[string]Tool
	stacks     []Stack
	stackByID  map[string]Stack
	rexPlugins []RexPlugin
	pluginByID map[string]RexPlugin
}

// Default returns the built-in DevOrchestrator catalog.
func Default() *Catalog {
	var allTools []Tool
	allTools = append(allTools, coreTools()...)
	allTools = append(allTools, aiTools()...)

	allStacks := defaultStacks()
	allPlugins := defaultRexPlugins()

	c := &Catalog{
		tools:      allTools,
		toolByID:   make(map[string]Tool, len(allTools)),
		stacks:     allStacks,
		stackByID:  make(map[string]Stack, len(allStacks)),
		rexPlugins: allPlugins,
		pluginByID: make(map[string]RexPlugin, len(allPlugins)),
	}
	for _, t := range allTools {
		c.toolByID[t.ID] = t
	}
	for _, s := range allStacks {
		c.stackByID[s.ID] = s
	}
	for _, p := range allPlugins {
		c.pluginByID[p.ID] = p
	}
	return c
}

// Tool looks up a tool by ID.
func (c *Catalog) Tool(id string) (Tool, bool) {
	t, ok := c.toolByID[id]
	return t, ok
}

// Stack looks up a stack by ID.
func (c *Catalog) Stack(id string) (Stack, bool) {
	s, ok := c.stackByID[id]
	return s, ok
}

// RexPlugin looks up a Rex plugin by ID.
func (c *Catalog) RexPlugin(id string) (RexPlugin, bool) {
	p, ok := c.pluginByID[id]
	return p, ok
}

// ListTools returns a copy of all tools.
func (c *Catalog) ListTools() []Tool {
	out := make([]Tool, len(c.tools))
	copy(out, c.tools)
	return out
}

// ListStacks returns a copy of all stacks.
func (c *Catalog) ListStacks() []Stack {
	out := make([]Stack, len(c.stacks))
	copy(out, c.stacks)
	return out
}

// ListRexPlugins returns a copy of all Rex plugins.
func (c *Catalog) ListRexPlugins() []RexPlugin {
	out := make([]RexPlugin, len(c.rexPlugins))
	copy(out, c.rexPlugins)
	return out
}

// ListByCategory returns tools belonging to the given category.
func (c *Catalog) ListByCategory(cat Category) []Tool {
	var out []Tool
	for _, t := range c.tools {
		if t.Category == cat {
			out = append(out, t)
		}
	}
	return out
}

// ListByTag returns tools carrying the given tag.
func (c *Catalog) ListByTag(tag string) []Tool {
	var out []Tool
	for _, t := range c.tools {
		if hasTag(t, tag) {
			out = append(out, t)
		}
	}
	return out
}

// ListAgents returns all AI coding agents.
func (c *Catalog) ListAgents() []Tool {
	return c.ListByCategory(CategoryAIAgent)
}

// ListHarnesses returns all AI agent harnesses, always placing rex first.
func (c *Catalog) ListHarnesses() []Tool {
	var out []Tool
	seen := make(map[string]struct{})
	if rex, ok := c.Tool("rex"); ok {
		out = append(out, rex)
		seen[rex.ID] = struct{}{}
	}
	for _, t := range c.tools {
		if _, ok := seen[t.ID]; ok {
			continue
		}
		if t.Category == CategoryAIHarness || hasTag(t, "harness") {
			out = append(out, t)
			seen[t.ID] = struct{}{}
		}
	}
	return out
}

// ListEditors returns all editors and IDEs.
func (c *Catalog) ListEditors() []Tool {
	return c.ListByCategory(CategoryEditor)
}

// ListTerminals returns all terminals, multiplexers, and shell tools.
func (c *Catalog) ListTerminals() []Tool {
	return c.ListByCategory(CategoryTerminal)
}

// RequirementsForOS returns deduplicated prerequisites for a tool on a given OS.
func (t Tool) RequirementsForOS(osType platform.OS) []string {
	seen := make(map[string]struct{}, len(t.Requires))
	var out []string
	for _, req := range t.Requires {
		if _, ok := seen[req]; !ok {
			seen[req] = struct{}{}
			out = append(out, req)
		}
	}
	for _, req := range t.RequiresByOS[osType] {
		if _, ok := seen[req]; !ok {
			seen[req] = struct{}{}
			out = append(out, req)
		}
	}
	return out
}

// ResolveStrategy computes concrete shell commands for a tool action on env.
func (c *Catalog) ResolveStrategy(t Tool, env platform.Env, action platform.Action) ResolvedCommands {
	var strat *InstallStrategy
	if s, ok := t.Strategies[env.OS]; ok {
		stratCopy := s
		strat = &stratCopy
	}

	if strat != nil {
		res := resolveOneStrategy(*strat, t.LockGroup, env, action)
		if res.Supported || res.ManualNote != "" {
			return res
		}
	}

	if t.AnyStrategy != nil {
		res := resolveOneStrategy(*t.AnyStrategy, t.LockGroup, env, action)
		if res.Supported || res.ManualNote != "" {
			return res
		}
	}

	return ResolvedCommands{
		Supported:      false,
		UnsupportedMsg: fmt.Sprintf("no %s strategy available for %s on %s (%s)", action, t.ID, env.OS, env.PackageManager),
	}
}

func resolveOneStrategy(s InstallStrategy, defaultLock string, env platform.Env, action platform.Action) ResolvedCommands {
	customCmds := actionCustomCmds(s, action)
	pkg, hasPkg := s.Packages[env.PackageManager]
	if pkg == "" {
		hasPkg = false
	}

	useCustom := func() (ResolvedCommands, bool) {
		if len(customCmds) == 0 {
			return ResolvedCommands{}, false
		}
		res := ResolvedCommands{
			Commands:  append([]string(nil), customCmds...),
			LockGroup: defaultLock,
			Supported: true,
		}
		if action == platform.ActionInstall && len(s.PostInstall) > 0 {
			res.PostInstall = append([]string(nil), s.PostInstall...)
		}
		return res, true
	}

	usePM := func() (ResolvedCommands, bool) {
		if !hasPkg {
			return ResolvedCommands{}, false
		}
		cmd, err := platform.PMCommand(env, action, pkg)
		if err != nil {
			return ResolvedCommands{}, false
		}
		lock := "pm:" + string(env.PackageManager)
		res := ResolvedCommands{
			Commands:  []string{cmd},
			UsesPM:    env.PackageManager,
			LockGroup: lock,
			Supported: true,
		}
		if action == platform.ActionInstall && len(s.PostInstall) > 0 {
			res.PostInstall = append([]string(nil), s.PostInstall...)
		}
		return res, true
	}

	if s.PreferCustom {
		if res, ok := useCustom(); ok {
			return res
		}
		if res, ok := usePM(); ok {
			return res
		}
	} else {
		if res, ok := usePM(); ok {
			return res
		}
		if res, ok := useCustom(); ok {
			return res
		}
	}

	if s.ManualNote != "" {
		return ResolvedCommands{
			Supported:      false,
			ManualNote:     s.ManualNote,
			UnsupportedMsg: s.ManualNote,
		}
	}

	return ResolvedCommands{Supported: false}
}

func actionCustomCmds(s InstallStrategy, action platform.Action) []string {
	switch action {
	case platform.ActionInstall:
		return s.InstallCmds
	case platform.ActionUpdate:
		return s.UpdateCmds
	case platform.ActionUninstall:
		return s.UninstallCmds
	default:
		return nil
	}
}

// UniqueStrings preserves order while removing duplicates and empty strings.
func UniqueStrings(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	var out []string
	for _, item := range items {
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out
}

// StackZedExtensions aggregates deduplicated Zed extension IDs for the selected stacks.
func (c *Catalog) StackZedExtensions(stackIDs []string) []string {
	var all []string
	for _, id := range stackIDs {
		if s, ok := c.stackByID[id]; ok {
			all = append(all, s.ZedExtensions...)
		}
	}
	return UniqueStrings(all)
}

// StackVSCodeExtensions aggregates deduplicated VS Code extension IDs for the selected stacks.
func (c *Catalog) StackVSCodeExtensions(stackIDs []string) []string {
	var all []string
	for _, id := range stackIDs {
		if s, ok := c.stackByID[id]; ok {
			all = append(all, s.VSCodeExtensions...)
		}
	}
	return UniqueStrings(all)
}

// SortedIDs returns sorted tool IDs in the catalog.
func (c *Catalog) SortedToolIDs() []string {
	ids := make([]string, 0, len(c.tools))
	for _, t := range c.tools {
		ids = append(ids, t.ID)
	}
	sort.Strings(ids)
	return ids
}

func hasTag(t Tool, target string) bool {
	for _, tag := range t.Tags {
		if tag == target {
			return true
		}
	}
	return false
}
