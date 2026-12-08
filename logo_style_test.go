package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseLogoSettingObject(t *testing.T) {
	src := `{
  "source": "C:/AppData/Roaming/purrfetch/art.txt",
  "color": {
    "1": "magenta",
    "2": "blue",
    "3": "cyan",
    "4": "green",
    "5": "black",
    "6": "white",
    "7": "red",
    "9": "reset_"
  },
  "padding": {
    "right": 2
  }
}`

	name, style, ok := parseLogoSetting(json.RawMessage(src))
	if !ok {
		t.Fatal("parseLogoSetting rejected a logo object")
	}
	if name != "C:/AppData/Roaming/purrfetch/art.txt" {
		t.Errorf("source = %q", name)
	}
	if got := style.Colors["1"]; got != "magenta" {
		t.Errorf(`color 1 = %q, want magenta`, got)
	}
	if got := style.Colors["9"]; got != "reset_" {
		t.Errorf(`color 9 = %q, want reset_`, got)
	}
	if style.Padding.Right != 2 {
		t.Errorf("padding right = %d, want 2", style.Padding.Right)
	}
}

func TestParseLogoSettingForms(t *testing.T) {
	tests := []struct {
		name  string
		src   string
		want  string
		ok    bool
		empty bool
	}{
		{"string", `"cat"`, "cat", true, true},
		{"empty", ``, "", true, true},
		{"none type", `{"type": "none"}`, "none", true, true},
		{"source", `{"source": "~/art.txt"}`, expandHome("~/art.txt"), true, true},
		{"garbage", `[1, 2]`, "", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, style, ok := parseLogoSetting(json.RawMessage(tt.src))
			if ok != tt.ok {
				t.Fatalf("ok = %v, want %v", ok, tt.ok)
			}
			if got != tt.want {
				t.Errorf("logo = %q, want %q", got, tt.want)
			}
			if style.empty() != tt.empty {
				t.Errorf("style = %+v, want empty=%v", style, tt.empty)
			}
		})
	}
}

func TestStyleLogoPerLine(t *testing.T) {
	style := logoStyle{
		Colors:  map[string]string{"1": "magenta", "2": "blue"},
		Padding: logoPadding{Right: 2},
	}
	got := styleLogo([]string{"one", "two", "three"}, style, true)
	want := []string{"\x1b[35mone\x1b[0m  ", "\x1b[34mtwo\x1b[0m  ", "three  "}
	if len(got) != len(want) {
		t.Fatalf("got %d lines, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestStyleLogoPlaceholders(t *testing.T) {
	colors := map[string]string{"1": "red", "2": "cyan", "9": "reset_"}
	lines := []string{"$1red$2cyan$9plain"}

	got := expandLogoPlaceholders(lines[0], colors, true)
	want := "\x1b[31mred\x1b[0m\x1b[36mcyan\x1b[0mplain"
	if got != want {
		t.Errorf("coloured = %q, want %q", got, want)
	}

	if plain := expandLogoPlaceholders(lines[0], colors, false); plain != "redcyanplain" {
		t.Errorf("uncoloured = %q, want redcyanplain", plain)
	}
}

func TestPadLogo(t *testing.T) {
	got := padLogo([]string{"x", ""}, logoPadding{Top: 1, Left: 2, Right: 3, Bottom: 1})
	want := []string{"", "  x   ", "", ""}
	if len(got) != len(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d = %q, want %q", i, got[i], want[i])
		}
	}

	clamped := padLogo([]string{"x"}, logoPadding{Right: -5, Left: 500})
	if clamped[0] != strings.Repeat(" ", 80)+"x" {
		t.Errorf("clamped = %q", clamped[0])
	}
}
