package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseFastfetch(t *testing.T) {
	src := `{
  // comment before anything
  "$schema": "https://example.com/schema.json",
  "logo": {
    "type": "auto",
    "source": "arch",
  },
  "modules": [
    "title",
    "os",
    "kernel",
    {"type": "cpu"},
    "gpu",
    "memory",
    "localIp",
  ],
}`

	got, err := parseFastfetch([]byte(src))
	if err != nil {
		t.Fatalf("parseFastfetch: %v", err)
	}
	if got.Logo != "arch" {
		t.Errorf("logo = %q, want arch", got.Logo)
	}
	want := "os:kernel:cpu:gpu:memory:localip"
	if got.Structure != want {
		t.Errorf("structure = %q, want %q", got.Structure, want)
	}
}

func TestParseFastfetchLogoForms(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"string", `{"logo": "small"}`, "small"},
		{"type none", `{"logo": {"type": "none"}}`, "none"},
		{"path", `{"logo": {"source": "/tmp/art.txt"}}`, "/tmp/art.txt"},
		{"image supported", `{"logo": {"source": "/tmp/logo.png"}, "modules": ["os"]}`, "/tmp/logo.png"},
		{"modules only", `{"modules": ["os"]}`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseFastfetch([]byte(tt.src))
			if err != nil {
				t.Fatalf("parseFastfetch: %v", err)
			}
			if got.Logo != tt.want {
				t.Errorf("logo = %q, want %q", got.Logo, tt.want)
			}
		})
	}
}

func TestParseNeofetch(t *testing.T) {
	src := `#!/usr/bin/env bash
# ascii_distro="ubuntu"
ascii_distro="auto"

print_info() {
    info "OS" distro
    info "Host" model
    info "Kernel" kernel
    # info "Uptime" uptime
    info "CPU" cpu
    info "WM Theme" wm_theme
    info "Memory" memory
}
`
	got, err := parseNeofetch([]byte(src))
	if err != nil {
		t.Fatalf("parseNeofetch: %v", err)
	}
	if got.Logo != "auto" {
		t.Errorf("logo = %q, want auto", got.Logo)
	}
	want := "os:host:kernel:cpu:memory"
	if got.Structure != want {
		t.Errorf("structure = %q, want %q", got.Structure, want)
	}
	if got.Labels["os"] != "OS" {
		t.Errorf("label for os = %q, want OS", got.Labels["os"])
	}
}

func TestParseFastfetchLayout(t *testing.T) {
	src := `{
  "display": {"separator": " -> "},
  "modules": [
    "break",
    {"type": "custom", "format": "HEAD"},
    {"type": "title", "key": " PC", "format": "{user-name}"},
    {"type": "os", "key": " OS", "keyColor": "\u001b[31m"},
    {"type": "memory", "key": " MEM"}
  ]
}`
	got, err := parseFastfetch([]byte(src))
	if err != nil {
		t.Fatalf("parseFastfetch: %v", err)
	}
	if got.Separator != " -> " {
		t.Errorf("separator = %q, want %q", got.Separator, " -> ")
	}
	if got.Structure != "os:memory" {
		t.Errorf("structure = %q, want os:memory", got.Structure)
	}
	if len(got.Layout) != 5 {
		t.Fatalf("layout has %d items, want 5", len(got.Layout))
	}
	if !got.Layout[0].Break {
		t.Errorf("first layout item should be a break")
	}
	if got.Layout[1].Module != "custom" || got.Layout[1].Text != "HEAD" {
		t.Errorf("custom item = %+v", got.Layout[1])
	}
	if got.Labels["os"] != " OS" || got.Colors["os"] != "\x1b[31m" {
		t.Errorf("os label/color = %q/%q", got.Labels["os"], got.Colors["os"])
	}
}

func TestApplyLayout(t *testing.T) {
	in := info{Title: "u@h", User: "u", Host: "h", Fields: []field{
		{Key: "OS", Values: []string{"Arch"}},
		{Key: "CPU", Values: []string{"Ryzen"}},
	}}
	applyLayout(&in, []layoutItem{
		{Break: true},
		{Module: "custom", Text: "HEAD"},
		{Module: "os", Label: " OS", Color: "\x1b[31m"},
		{Module: "title", Text: "{user-name}"},
	})

	if in.Title != "" {
		t.Errorf("title should be cleared when the layout has one, got %q", in.Title)
	}
	if len(in.Fields) != 4 {
		t.Fatalf("got %d fields, want 4", len(in.Fields))
	}
	if !in.Fields[0].Raw || !in.Fields[1].Raw || in.Fields[1].Values[0] != "HEAD" {
		t.Errorf("raw lead-in wrong: %+v %+v", in.Fields[0], in.Fields[1])
	}
	if in.Fields[2].Key != " OS" || in.Fields[2].Color != "\x1b[31m" {
		t.Errorf("os field = %+v", in.Fields[2])
	}
	if !in.Fields[3].Raw || in.Fields[3].Values[0] != "u" {
		t.Errorf("title item = %+v", in.Fields[3])
	}
}

func TestParseNeofetchLogo(t *testing.T) {
	got, err := parseNeofetch([]byte("ascii_distro=\"arch\"\ninfo \"OS\" distro\n"))
	if err != nil {
		t.Fatalf("parseNeofetch: %v", err)
	}
	if got.Logo != "arch" {
		t.Errorf("logo = %q, want arch", got.Logo)
	}
}

func TestStripJSONC(t *testing.T) {
	src := `{"url": "https://example.com/a//b", // tail
  /* block */ "n": [1, 2,],}`
	clean := string(stripJSONC([]byte(src)))
	if strings.Contains(clean, "// tail") || strings.Contains(clean, "block") {
		t.Fatalf("comments not stripped: %s", clean)
	}
	if !strings.Contains(clean, "https://example.com/a//b") {
		t.Fatalf("string content damaged: %s", clean)
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(clean), &out); err != nil {
		t.Fatalf("still invalid JSON: %v (%s)", err, clean)
	}
}

func TestKeyColorPrefix(t *testing.T) {
	tests := map[string]string{
		"blue":        "\x1b[34m",
		"bright_red":  "\x1b[91m",
		"light_green": "\x1b[92m",
		"196":         "\x1b[38;5;196m",
		"#00ff88":     "\x1b[38;2;0;255;136m",
		"\x1b[31m":    "\x1b[31m",
		"":            "",
		"bogus":       "",
		"300":         "",
	}
	for in, want := range tests {
		if got := keyColorPrefix(in); got != want {
			t.Errorf("keyColorPrefix(%q) = %q, want %q", in, got, want)
		}
	}
}
