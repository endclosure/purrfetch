package main

import "testing"

func TestFormatMediaLine(t *testing.T) {
	format := `{5}: <{#underline_yellow}{1}{#}> {?3}by {#1}{3}{#}{?}`

	got := expandFormat(format, []string{"artist - title", "title", "artist", "album", "Playing"}, nil, true)
	want := "Playing: <\x1b[4;33martist - title\x1b[0m> by \x1b[1martist\x1b[0m"
	if got != want {
		t.Errorf("media line = %q, want %q", got, want)
	}

	noAlbum := expandFormat(format, []string{"song", "song", "", "", "Playing"}, nil, true)
	if want := "Playing: <\x1b[4;33msong\x1b[0m> "; noAlbum != want {
		t.Errorf("without artist = %q, want %q", noAlbum, want)
	}

	plain := expandFormat(format, []string{"song", "song", "artist", "", "Playing"}, nil, false)
	if want := "Playing: <song> by artist"; plain != want {
		t.Errorf("no color = %q, want %q", plain, want)
	}
}

func TestFormatColors(t *testing.T) {
	tests := []struct {
		format string
		want   string
	}{
		{"{#red}x{#}", "\x1b[31mx\x1b[0m"},
		{"{#bright_red}x", "\x1b[1;31mx\x1b[0m"},
		{"{#light_green}x", "\x1b[92mx\x1b[0m"},
		{"{#38;5;196}x", "\x1b[38;5;196mx\x1b[0m"},
		{"{##ff0000}x", "\x1b[38;2;255;0;0mx\x1b[0m"},
		{"{##f00}x", "\x1b[38;2;255;0;0mx\x1b[0m"},
		{"{#@196}x", "\x1b[38;5;196mx\x1b[0m"},
		{"{#1}bold{#0}plain", "\x1b[1mbold\x1b[0mplain"},
		{"{#notacolor}x", "x"},
	}
	for _, tt := range tests {
		if got := expandFormat(tt.format, nil, nil, true); got != tt.want {
			t.Errorf("expandFormat(%q) = %q, want %q", tt.format, got, tt.want)
		}
	}
}

func TestFormatConditionals(t *testing.T) {
	args := []string{"one", "", "3", "four"}

	if got := expandFormat("{?1}yes{?}", args, nil, true); got != "yes" {
		t.Errorf("set string = %q", got)
	}
	if got := expandFormat("{?2}yes{?}", args, nil, true); got != "" {
		t.Errorf("empty value = %q", got)
	}
	if got := expandFormat("{?3}yes{?}", args, nil, true); got != "yes" {
		t.Errorf("nonzero number = %q", got)
	}
	if got := expandFormat("{/2}fallback{/}", args, nil, true); got != "fallback" {
		t.Errorf("inverse = %q", got)
	}
	if got := expandFormat("{?1}{?2}both{?}{?}end", args, nil, true); got != "end" {
		t.Errorf("nested = %q", got)
	}
	if got := expandFormat("{?9}out of range{?}", args, nil, true); got != "" {
		t.Errorf("out of range = %q", got)
	}
	if got := expandFormat("{?user-name}hi {user-name}{?}", nil, map[string]string{"user-name": "you"}, true); got != "hi you" {
		t.Errorf("named conditional = %q", got)
	}
}

func TestFormatKeepsUnknownTokens(t *testing.T) {
	if got := expandFormat("{9} {nope}", []string{"a"}, nil, true); got != "{9} {nope}" {
		t.Errorf("unknown tokens = %q", got)
	}
	if got := expandFormat("{1}{2}{3}{4}{5}{6}{7}{8}{9}{10}", []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"}, nil, true); got != "abcdefghi{10}" {
		t.Errorf("ten values = %q", got)
	}
}
