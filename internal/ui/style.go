package ui

import "os"

// Styler formats terminal text with ANSI escape codes when enabled.
type Styler struct {
	Color bool
}

// NewStyler enables colors only on TTY streams unless NO_COLOR is set.
func NewStyler(isTTY bool) Styler {
	if !isTTY || os.Getenv("NO_COLOR") != "" {
		return Styler{Color: false}
	}
	return Styler{Color: true}
}

func (s Styler) wrap(code, text string) string {
	if !s.Color {
		return text
	}
	return "\033[" + code + "m" + text + "\033[0m"
}

func (s Styler) Bold(t string) string   { return s.wrap("1", t) }
func (s Styler) Dim(t string) string    { return s.wrap("2", t) }
func (s Styler) Red(t string) string    { return s.wrap("31", t) }
func (s Styler) Green(t string) string  { return s.wrap("32", t) }
func (s Styler) Yellow(t string) string { return s.wrap("33", t) }
func (s Styler) Cyan(t string) string   { return s.wrap("36", t) }
