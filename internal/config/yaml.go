package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Parse parses a DevOrchestrator profile from YAML or JSON (auto-detected).
func Parse(data []byte) (Profile, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return Profile{}, fmt.Errorf("profile is empty")
	}
	if trimmed[0] == '{' {
		var p Profile
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&p); err != nil {
			return Profile{}, fmt.Errorf("parse JSON profile: %w", err)
		}
		if p.Version == 0 {
			p.Version = 1
		}
		return p, nil
	}
	return parseYAML(string(data))
}

func parseYAML(src string) (Profile, error) {
	var p Profile
	p.Version = 1

	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	section := ""
	listTarget := ""

	assignScalar := func(lineNo int, key, rawVal string) error {
		val, err := parseScalar(rawVal)
		if err != nil {
			return fmt.Errorf("line %d: %w", lineNo, err)
		}
		if section == "" {
			switch key {
			case "version":
				n, err := strconv.Atoi(val)
				if err != nil {
					return fmt.Errorf("line %d: invalid version %q", lineNo, val)
				}
				p.Version = n
			case "name":
				p.Name = val
			default:
				return fmt.Errorf("line %d: unknown top-level key %q", lineNo, key)
			}
			return nil
		}
		if section == "plugins" {
			switch key {
			case "zed":
				b, err := parseBool(val)
				if err != nil {
					return fmt.Errorf("line %d: plugins.zed: %w", lineNo, err)
				}
				p.Plugins.Zed = b
			case "vscode":
				b, err := parseBool(val)
				if err != nil {
					return fmt.Errorf("line %d: plugins.vscode: %w", lineNo, err)
				}
				p.Plugins.VSCode = b
			case "rex_skills":
				b, err := parseBool(val)
				if err != nil {
					return fmt.Errorf("line %d: plugins.rex_skills: %w", lineNo, err)
				}
				p.Plugins.RexSkills = b
			case "neovim_astro":
				b, err := parseBool(val)
				if err != nil {
					return fmt.Errorf("line %d: plugins.neovim_astro: %w", lineNo, err)
				}
				p.Plugins.NeovimAstro = b
			case "reload_rex_conf":
				b, err := parseBool(val)
				if err != nil {
					return fmt.Errorf("line %d: plugins.reload_rex_conf: %w", lineNo, err)
				}
				p.Plugins.ReloadRexConf = b
			case "rex_theme":
				p.Plugins.RexTheme = val
			default:
				return fmt.Errorf("line %d: unknown plugins key %q", lineNo, key)
			}
			return nil
		}
		if section == "options" {
			switch key {
			case "include_optional":
				b, err := parseBool(val)
				if err != nil {
					return fmt.Errorf("line %d: options.include_optional: %w", lineNo, err)
				}
				p.Options.IncludeOptional = b
			case "force":
				b, err := parseBool(val)
				if err != nil {
					return fmt.Errorf("line %d: options.force: %w", lineNo, err)
				}
				p.Options.Force = b
			case "concurrency":
				n, err := strconv.Atoi(val)
				if err != nil {
					return fmt.Errorf("line %d: options.concurrency: invalid integer %q", lineNo, val)
				}
				p.Options.Concurrency = n
			default:
				return fmt.Errorf("line %d: unknown options key %q", lineNo, key)
			}
			return nil
		}
		return fmt.Errorf("line %d: unexpected key %q inside section %q", lineNo, key, section)
	}

	assignList := func(lineNo int, target string, items []string) error {
		switch target {
		case "stacks":
			p.Stacks = append(p.Stacks, items...)
		case "terminals":
			p.Terminals = append(p.Terminals, items...)
		case "editors":
			p.Editors = append(p.Editors, items...)
		case "agents":
			p.Agents = append(p.Agents, items...)
		case "harnesses":
			p.Harnesses = append(p.Harnesses, items...)
		case "tools":
			p.Tools = append(p.Tools, items...)
		case "plugins.zed_extra":
			p.Plugins.ZedExtra = append(p.Plugins.ZedExtra, items...)
		case "plugins.vscode_extra":
			p.Plugins.VSCodeExtra = append(p.Plugins.VSCodeExtra, items...)
		case "plugins.rex_plugins":
			p.Plugins.RexPlugins = append(p.Plugins.RexPlugins, items...)
		default:
			return fmt.Errorf("line %d: %q is not a list field", lineNo, target)
		}
		return nil
	}

	for idx, rawLine := range lines {
		lineNo := idx + 1
		stripped := stripYAMLComment(rawLine)
		if strings.TrimSpace(stripped) == "" {
			continue
		}
		indent := countLeadingSpaces(stripped)
		if strings.ContainsRune(rawLine[:indent], '\t') {
			return Profile{}, fmt.Errorf("line %d: tabs are not allowed for indentation in YAML", lineNo)
		}
		line := strings.TrimSpace(stripped)

		if strings.HasPrefix(line, "- ") || line == "-" {
			if listTarget == "" {
				return Profile{}, fmt.Errorf("line %d: list item has no parent key", lineNo)
			}
			rawItem := strings.TrimSpace(strings.TrimPrefix(line, "-"))
			item, err := parseScalar(rawItem)
			if err != nil {
				return Profile{}, fmt.Errorf("line %d: %w", lineNo, err)
			}
			if err := assignList(lineNo, listTarget, []string{item}); err != nil {
				return Profile{}, err
			}
			continue
		}

		colonIdx := strings.IndexByte(line, ':')
		if colonIdx < 0 {
			return Profile{}, fmt.Errorf("line %d: expected 'key: value', got %q", lineNo, line)
		}
		key := strings.TrimSpace(line[:colonIdx])
		val := strings.TrimSpace(line[colonIdx+1:])
		if key == "" {
			return Profile{}, fmt.Errorf("line %d: empty key", lineNo)
		}

		if indent == 0 {
			section = ""
			listTarget = ""
			switch key {
			case "plugins", "options":
				if val != "" {
					return Profile{}, fmt.Errorf("line %d: section %q must be a nested map", lineNo, key)
				}
				section = key
			case "stacks", "terminals", "editors", "agents", "harnesses", "tools":
				if val == "" {
					listTarget = key
					continue
				}
				if strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]") {
					items, err := parseInlineList(lineNo, val)
					if err != nil {
						return Profile{}, err
					}
					if err := assignList(lineNo, key, items); err != nil {
						return Profile{}, err
					}
					continue
				}
				return Profile{}, fmt.Errorf("line %d: %q expects a list", lineNo, key)
			default:
				if err := assignScalar(lineNo, key, val); err != nil {
					return Profile{}, err
				}
			}
			continue
		}

		// Nested line under plugins / options.
		if section == "" {
			return Profile{}, fmt.Errorf("line %d: unexpected indentation for key %q", lineNo, key)
		}
		fullKey := section + "." + key
		listTarget = ""
		if section == "plugins" && (key == "zed_extra" || key == "vscode_extra" || key == "rex_plugins") {
			if val == "" {
				listTarget = fullKey
				continue
			}
			if strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]") {
				items, err := parseInlineList(lineNo, val)
				if err != nil {
					return Profile{}, err
				}
				if err := assignList(lineNo, fullKey, items); err != nil {
					return Profile{}, err
				}
				continue
			}
			return Profile{}, fmt.Errorf("line %d: %q expects a list", lineNo, fullKey)
		}
		if err := assignScalar(lineNo, key, val); err != nil {
			return Profile{}, err
		}
	}

	return p, nil
}

func stripYAMLComment(line string) string {
	inSingle := false
	inDouble := false
	escaped := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if inDouble {
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
			} else if c == '"' {
				inDouble = false
			}
			continue
		}
		if inSingle {
			if c == '\'' {
				inSingle = false
			}
			continue
		}
		switch c {
		case '"':
			inDouble = true
		case '\'':
			inSingle = true
		case '#':
			if i == 0 || line[i-1] == ' ' || line[i-1] == '\t' {
				return line[:i]
			}
		}
	}
	return line
}

func countLeadingSpaces(s string) int {
	n := 0
	for n < len(s) && (s[n] == ' ' || s[n] == '\t') {
		n++
	}
	return n
}

func parseScalar(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		unq, err := strconv.Unquote(s)
		if err != nil {
			return "", fmt.Errorf("invalid double-quoted string %s: %w", s, err)
		}
		return unq, nil
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return s[1 : len(s)-1], nil
	}
	return s, nil
}

func parseInlineList(lineNo int, raw string) ([]string, error) {
	inner := strings.TrimSpace(raw[1 : len(raw)-1])
	if inner == "" {
		return nil, nil
	}
	var items []string
	var cur strings.Builder
	inSingle := false
	inDouble := false
	escaped := false

	flush := func() error {
		token := strings.TrimSpace(cur.String())
		cur.Reset()
		if token == "" {
			return nil
		}
		val, err := parseScalar(token)
		if err != nil {
			return fmt.Errorf("line %d: %w", lineNo, err)
		}
		items = append(items, val)
		return nil
	}

	for i := 0; i < len(inner); i++ {
		c := inner[i]
		if inDouble {
			cur.WriteByte(c)
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
			} else if c == '"' {
				inDouble = false
			}
			continue
		}
		if inSingle {
			cur.WriteByte(c)
			if c == '\'' {
				inSingle = false
			}
			continue
		}
		switch c {
		case '"':
			inDouble = true
			cur.WriteByte(c)
		case '\'':
			inSingle = true
			cur.WriteByte(c)
		case ',':
			if err := flush(); err != nil {
				return nil, err
			}
		default:
			cur.WriteByte(c)
		}
	}
	if inSingle || inDouble {
		return nil, fmt.Errorf("line %d: unterminated quote in inline list", lineNo)
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return items, nil
}

func parseBool(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "yes", "on":
		return true, nil
	case "false", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf("invalid boolean %q", s)
	}
}

// MarshalYAML serializes a Profile into clean, readable YAML.
func MarshalYAML(p Profile) []byte {
	var b strings.Builder
	v := p.Version
	if v == 0 {
		v = 1
	}
	fmt.Fprintf(&b, "version: %d\n", v)
	if p.Name != "" {
		fmt.Fprintf(&b, "name: %s\n", formatYAMLScalar(p.Name))
	}
	writeYAMLList(&b, "stacks", p.Stacks, "")
	writeYAMLList(&b, "terminals", p.Terminals, "")
	writeYAMLList(&b, "editors", p.Editors, "")
	writeYAMLList(&b, "agents", p.Agents, "")
	writeYAMLList(&b, "harnesses", p.Harnesses, "")
	writeYAMLList(&b, "tools", p.Tools, "")

	b.WriteString("\nplugins:\n")
	fmt.Fprintf(&b, "  zed: %t\n", p.Plugins.Zed)
	fmt.Fprintf(&b, "  vscode: %t\n", p.Plugins.VSCode)
	fmt.Fprintf(&b, "  rex_skills: %t\n", p.Plugins.RexSkills)
	fmt.Fprintf(&b, "  reload_rex_conf: %t\n", p.Plugins.ReloadRexConf)
	fmt.Fprintf(&b, "  neovim_astro: %t\n", p.Plugins.NeovimAstro)
	if p.Plugins.RexTheme != "" {
		fmt.Fprintf(&b, "  rex_theme: %s\n", formatYAMLScalar(p.Plugins.RexTheme))
	}
	writeYAMLList(&b, "zed_extra", p.Plugins.ZedExtra, "  ")
	writeYAMLList(&b, "vscode_extra", p.Plugins.VSCodeExtra, "  ")
	writeYAMLList(&b, "rex_plugins", p.Plugins.RexPlugins, "  ")

	b.WriteString("\noptions:\n")
	fmt.Fprintf(&b, "  include_optional: %t\n", p.Options.IncludeOptional)
	concurrency := p.Options.Concurrency
	if concurrency == 0 {
		concurrency = 4
	}
	fmt.Fprintf(&b, "  concurrency: %d\n", concurrency)
	fmt.Fprintf(&b, "  force: %t\n", p.Options.Force)
	return []byte(b.String())
}

func writeYAMLList(b *strings.Builder, key string, items []string, indent string) {
	if len(items) == 0 {
		fmt.Fprintf(b, "%s%s: []\n", indent, key)
		return
	}
	fmt.Fprintf(b, "%s%s:\n", indent, key)
	for _, item := range items {
		fmt.Fprintf(b, "%s  - %s\n", indent, formatYAMLScalar(item))
	}
}

func formatYAMLScalar(s string) string {
	if s == "" || strings.ContainsAny(s, ":#[]{}\"' ,\t") {
		return strconv.Quote(s)
	}
	return s
}
