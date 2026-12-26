package ui

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestSelect(t *testing.T) {
	var out bytes.Buffer
	p := NewPrompter(strings.NewReader("bad\n2\n"), &out, false)
	got, err := p.Select("Pick", []Option{
		{Value: "a", Label: "Alpha"},
		{Value: "b", Label: "Beta"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != "b" {
		t.Fatalf("got %q, want b", got)
	}
	if !strings.Contains(out.String(), "Please enter a number") {
		t.Fatalf("expected retry hint in output:\n%s", out.String())
	}

	// Default on empty line.
	p2 := NewPrompter(strings.NewReader("\n"), &bytes.Buffer{}, false)
	got2, err := p2.Select("Pick", []Option{{Value: "first", Label: "First"}})
	if err != nil || got2 != "first" {
		t.Fatalf("expected default first, got (%q, %v)", got2, err)
	}
}

func TestMultiSelect(t *testing.T) {
	items := []Option{
		{Value: "go", Label: "Go", Selected: true},
		{Value: "rust", Label: "Rust"},
		{Value: "python", Label: "Python", Selected: true},
	}

	// Explicit indices.
	p := NewPrompter(strings.NewReader("2,3,2\n"), &bytes.Buffer{}, false)
	got, err := p.MultiSelect("Stacks", items)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"rust", "python"}) {
		t.Fatalf("got %v, want [rust python]", got)
	}

	// Defaults on Enter.
	pDef := NewPrompter(strings.NewReader("\n"), &bytes.Buffer{}, false)
	gotDef, err := pDef.MultiSelect("Stacks", items)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotDef, []string{"go", "python"}) {
		t.Fatalf("got %v, want [go python]", gotDef)
	}

	// 'all'.
	pAll := NewPrompter(strings.NewReader("all\n"), &bytes.Buffer{}, false)
	gotAll, err := pAll.MultiSelect("Stacks", items)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotAll, []string{"go", "rust", "python"}) {
		t.Fatalf("got %v", gotAll)
	}

	// 'none'.
	pNone := NewPrompter(strings.NewReader("none\n"), &bytes.Buffer{}, false)
	gotNone, err := pNone.MultiSelect("Stacks", items)
	if err != nil {
		t.Fatal(err)
	}
	if len(gotNone) != 0 {
		t.Fatalf("expected empty slice, got %v", gotNone)
	}

	// Retry on invalid input.
	var out bytes.Buffer
	pRetry := NewPrompter(strings.NewReader("99\n1\n"), &out, false)
	gotRetry, err := pRetry.MultiSelect("Stacks", items)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotRetry, []string{"go"}) {
		t.Fatalf("got %v", gotRetry)
	}
	if !strings.Contains(out.String(), "Invalid selection") {
		t.Fatalf("expected invalid selection message:\n%s", out.String())
	}
}

func TestConfirm(t *testing.T) {
	pYes := NewPrompter(strings.NewReader("\n"), &bytes.Buffer{}, false)
	ok, err := pYes.Confirm("Proceed?", true)
	if err != nil || !ok {
		t.Fatalf("expected true default, got (%v, %v)", ok, err)
	}
	pNo := NewPrompter(strings.NewReader("n\n"), &bytes.Buffer{}, false)
	ok, err = pNo.Confirm("Proceed?", true)
	if err != nil || ok {
		t.Fatalf("expected false, got (%v, %v)", ok, err)
	}
	pRu := NewPrompter(strings.NewReader("да\n"), &bytes.Buffer{}, false)
	ok, err = pRu.Confirm("Продолжить?", false)
	if err != nil || !ok {
		t.Fatalf("expected true for 'да', got (%v, %v)", ok, err)
	}
}
