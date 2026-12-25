package ui

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// Option is a selectable entry in Select or MultiSelect prompts.
type Option struct {
	Value    string
	Label    string
	Hint     string
	Selected bool
}

// Prompter handles interactive selection prompts with zero external dependencies.
type Prompter struct {
	In     io.Reader
	Out    io.Writer
	IsTTY  bool
	Styler Styler
	reader *bufio.Reader
}

// NewPrompter creates a Prompter bound to In and Out.
func NewPrompter(in io.Reader, out io.Writer, isTTY bool) *Prompter {
	return &Prompter{
		In:     in,
		Out:    out,
		IsTTY:  isTTY,
		Styler: NewStyler(isTTY),
		reader: bufio.NewReader(in),
	}
}

// Select asks the user to choose one item from items.
func (p *Prompter) Select(label string, items []Option) (string, error) {
	if len(items) == 0 {
		return "", fmt.Errorf("no options available for %q", label)
	}
	fmt.Fprintf(p.Out, "\n%s\n", p.Styler.Bold(p.Styler.Cyan("? "+label)))
	for i, item := range items {
		hint := ""
		if item.Hint != "" {
			hint = " " + p.Styler.Dim("— "+item.Hint)
		}
		fmt.Fprintf(p.Out, "  %d) %s%s\n", i+1, item.Label, hint)
	}

	for {
		fmt.Fprintf(p.Out, "%s ", p.Styler.Dim(fmt.Sprintf("Enter choice [1-%d] (default 1):", len(items))))
		line, err := p.readLine()
		if err != nil {
			return "", err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			return items[0].Value, nil
		}
		idx, err := strconv.Atoi(line)
		if err != nil || idx < 1 || idx > len(items) {
			fmt.Fprintf(p.Out, "%s\n", p.Styler.Yellow(fmt.Sprintf("Please enter a number between 1 and %d.", len(items))))
			continue
		}
		return items[idx-1].Value, nil
	}
}

// MultiSelect asks the user to toggle zero or more items.
// On Unix TTYs backed by *os.File, it provides an interactive arrow-key + Space checkbox TUI;
// otherwise it falls back cleanly to numbered line selection.
func (p *Prompter) MultiSelect(label string, items []Option) ([]string, error) {
	if len(items) == 0 {
		return nil, nil
	}
	if p.IsTTY && runtime.GOOS != "windows" {
		if f, ok := p.In.(*os.File); ok {
			if vals, err := p.multiSelectRaw(f, label, items); err == nil {
				return vals, nil
			}
		}
	}
	return p.multiSelectLine(label, items)
}

func (p *Prompter) multiSelectLine(label string, items []Option) ([]string, error) {
	fmt.Fprintf(p.Out, "\n%s\n", p.Styler.Bold(p.Styler.Cyan("? "+label)))
	var defaults []string
	for i, item := range items {
		box := "[ ]"
		if item.Selected {
			box = "[x]"
			defaults = append(defaults, item.Value)
		}
		hint := ""
		if item.Hint != "" {
			hint = " " + p.Styler.Dim("— "+item.Hint)
		}
		fmt.Fprintf(p.Out, "  %2d) %s %s%s\n", i+1, box, item.Label, hint)
	}

	for {
		fmt.Fprintf(p.Out, "%s ", p.Styler.Dim("Enter numbers (e.g. 1,3,5), 'all', 'none', or Enter to keep defaults:"))
		line, err := p.readLine()
		if err != nil {
			return nil, err
		}
		line = strings.TrimSpace(strings.ToLower(line))
		if line == "" {
			return defaults, nil
		}
		if line == "none" || line == "0" {
			return nil, nil
		}
		if line == "all" || line == "*" {
			all := make([]string, 0, len(items))
			for _, it := range items {
				all = append(all, it.Value)
			}
			return all, nil
		}

		parts := strings.Split(line, ",")
		var out []string
		seen := make(map[string]struct{})
		valid := true
		for _, part := range parts {
			token := strings.TrimSpace(part)
			if token == "" {
				continue
			}
			idx, err := strconv.Atoi(token)
			if err != nil || idx < 1 || idx > len(items) {
				fmt.Fprintf(p.Out, "%s\n", p.Styler.Yellow(fmt.Sprintf("Invalid selection %q. Use numbers 1-%d, 'all', or 'none'.", token, len(items))))
				valid = false
				break
			}
			val := items[idx-1].Value
			if _, ok := seen[val]; !ok {
				seen[val] = struct{}{}
				out = append(out, val)
			}
		}
		if valid {
			return out, nil
		}
	}
}

func (p *Prompter) multiSelectRaw(inFile *os.File, label string, items []Option) ([]string, error) {
	saveCmd := exec.Command("stty", "-g")
	saveCmd.Stdin = inFile
	origStateBytes, err := saveCmd.Output()
	if err != nil {
		return nil, err
	}
	origState := strings.TrimSpace(string(origStateBytes))

	rawCmd := exec.Command("stty", "-icanon", "-echo", "min", "1", "time", "0")
	rawCmd.Stdin = inFile
	if err := rawCmd.Run(); err != nil {
		return nil, err
	}
	defer func() {
		restore := exec.Command("stty", origState)
		restore.Stdin = inFile
		_ = restore.Run()
	}()

	selected := make([]bool, len(items))
	for i, it := range items {
		selected[i] = it.Selected
	}
	cursor := 0

	render := func(first bool) {
		if !first {
			// Move cursor up past previous rendered block and clear down.
			fmt.Fprintf(p.Out, "\033[%dA\033[J", len(items)+2)
		}
		fmt.Fprintf(p.Out, "%s\n", p.Styler.Bold(p.Styler.Cyan("? "+label)))
		fmt.Fprintf(p.Out, "%s\n", p.Styler.Dim("  (↑/↓ or j/k move, Space toggle, a all/none, Enter confirm)"))
		for i, it := range items {
			ptr := "  "
			if i == cursor {
				ptr = p.Styler.Cyan("▸ ")
			}
			box := "[ ]"
			if selected[i] {
				box = p.Styler.Green("[✓]")
			}
			hint := ""
			if it.Hint != "" {
				hint = " " + p.Styler.Dim("— "+it.Hint)
			}
			fmt.Fprintf(p.Out, "%s%s %s%s\n", ptr, box, it.Label, hint)
		}
	}

	fmt.Fprintln(p.Out)
	render(true)

	buf := make([]byte, 3)
	for {
		n, err := inFile.Read(buf[:1])
		if err != nil || n == 0 {
			return nil, fmt.Errorf("read input: %w", err)
		}
		b := buf[0]
		switch b {
		case '\r', '\n':
			var out []string
			for i, it := range items {
				if selected[i] {
					out = append(out, it.Value)
				}
			}
			return out, nil
		case 3: // Ctrl+C
			return nil, fmt.Errorf("cancelled by user")
		case ' ':
			selected[cursor] = !selected[cursor]
		case 'j':
			if cursor < len(items)-1 {
				cursor++
			}
		case 'k':
			if cursor > 0 {
				cursor--
			}
		case 'a', 'A':
			allSelected := true
			for _, s := range selected {
				if !s {
					allSelected = false
					break
				}
			}
			for i := range selected {
				selected[i] = !allSelected
			}
		case 27: // ESC sequence (arrows)
			if _, err := inFile.Read(buf[1:3]); err == nil && buf[1] == '[' {
				switch buf[2] {
				case 'A': // Up
					if cursor > 0 {
						cursor--
					}
				case 'B': // Down
					if cursor < len(items)-1 {
						cursor++
					}
				}
			}
		}
		render(false)
	}
}

// Confirm asks a yes/no question.
func (p *Prompter) Confirm(label string, defaultYes bool) (bool, error) {
	hint := "[y/N]"
	if defaultYes {
		hint = "[Y/n]"
	}
	for {
		fmt.Fprintf(p.Out, "\n%s %s ", p.Styler.Bold("? "+label), p.Styler.Dim(hint))
		line, err := p.readLine()
		if err != nil {
			return false, err
		}
		ans := strings.TrimSpace(strings.ToLower(line))
		if ans == "" {
			return defaultYes, nil
		}
		switch ans {
		case "y", "yes", "д", "да":
			return true, nil
		case "n", "no", "н", "нет":
			return false, nil
		default:
			fmt.Fprintf(p.Out, "%s\n", p.Styler.Yellow("Please answer y or n."))
		}
	}
}

func (p *Prompter) readLine() (string, error) {
	line, err := p.reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	if err == io.EOF && line == "" {
		return "", io.EOF
	}
	return line, nil
}
