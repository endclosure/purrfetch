package main

import (
	"encoding/json"
	"strconv"
	"strings"
)

// logoPadding is the fastfetch "logo.padding" object, measured in character
// cells around the art.
type logoPadding struct {
	Top    int `json:"top"`
	Right  int `json:"right"`
	Bottom int `json:"bottom"`
	Left   int `json:"left"`
}

// logoObject is the object form a config may use for its "logo" key, so a
// fastfetch-style logo block works in purrfetch's own config too:
//
//	{"source": "art.txt", "color": {"1": "magenta"}, "padding": {"right": 2}}
type logoObject struct {
	Source  string            `json:"source"`
	Type    string            `json:"type"`
	Color   map[string]string `json:"color"`
	Padding logoPadding       `json:"padding"`
	Width   int               `json:"width"`
}

func parseLogoObject(raw json.RawMessage) (logoObject, bool) {
	var obj logoObject
	if len(raw) == 0 || json.Unmarshal(raw, &obj) != nil {
		return logoObject{}, false
	}
	return obj, true
}

// logoSource returns the logo name or art file the object asks for, with ~
// paths expanded so one config works on Linux, macOS and Windows.
func (o logoObject) logoSource() string {
	source := strings.TrimSpace(o.Source)
	switch {
	case source != "":
		return expandHome(source)
	case strings.EqualFold(o.Type, "none"):
		return "none"
	case strings.EqualFold(o.Type, "small"):
		return "small"
	}
	return ""
}

// style keeps the colour map and padding, dropping nothing but the "$" some
// configs put in front of the placeholder numbers.
func (o logoObject) style() logoStyle {
	style := logoStyle{Padding: o.Padding}
	if len(o.Color) > 0 {
		style.Colors = make(map[string]string, len(o.Color))
		for key, value := range o.Color {
			style.Colors[strings.TrimPrefix(strings.TrimSpace(key), "$")] = value
		}
	}
	return style
}

type logoStyle struct {
	Colors  map[string]string
	Padding logoPadding
}

func (s logoStyle) empty() bool {
	return len(s.Colors) == 0 && s.Padding == logoPadding{}
}

const (
	resetSGR       = "\x1b[0m"
	maxLogoPadding = 80
)

// styleLogo applies a config's logo colours and padding to loaded art.
func styleLogo(lines []string, style logoStyle, useColor bool) []string {
	if len(style.Colors) > 0 {
		lines = colorLogo(lines, style.Colors, useColor)
	}
	return padLogo(lines, style.Padding)
}

// logoColorCode turns one entry of "logo.color" into an SGR prefix. "reset"
// and "reset_" clear the colour, matching fastfetch's $9.
func logoColorCode(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "reset", "reset_", "default", "none":
		return resetSGR
	}
	return keyColorPrefix(name)
}

// colorLogo paints art with the colours a config maps. Art that uses
// fastfetch's $1-$9 placeholders (the usual case) switches colour at each
// placeholder; art without them gets one colour per line, line 1 using "1".
func colorLogo(lines []string, colors map[string]string, useColor bool) []string {
	placeholders := false
	for _, line := range lines {
		if strings.IndexByte(line, '$') >= 0 {
			placeholders = true
			break
		}
	}

	out := make([]string, len(lines))
	for i, line := range lines {
		if placeholders {
			out[i] = expandLogoPlaceholders(line, colors, useColor)
			continue
		}
		if !useColor || strings.TrimSpace(stripANSI(line)) == "" {
			out[i] = line
			continue
		}
		code, ok := colors[strconv.Itoa(i+1)]
		if !ok {
			out[i] = line
			continue
		}
		out[i] = logoColorCode(code) + line + resetSGR
	}
	return out
}

// expandLogoPlaceholders replaces $1-$9 with the matching config colour and
// drops the placeholders entirely when colour is off.
func expandLogoPlaceholders(line string, colors map[string]string, useColor bool) string {
	if strings.IndexByte(line, '$') < 0 {
		return line
	}

	var b strings.Builder
	b.Grow(len(line) + 24)
	open := false

	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '$' && i+1 < len(line) && line[i+1] >= '1' && line[i+1] <= '9' {
			i++
			if !useColor {
				continue
			}
			if open {
				b.WriteString(resetSGR)
				open = false
			}
			if code, ok := colors[string(line[i])]; ok {
				if prefix := logoColorCode(code); prefix != resetSGR {
					b.WriteString(prefix)
					open = true
				}
			}
			continue
		}
		b.WriteByte(c)
	}

	if open {
		b.WriteString(resetSGR)
	}
	return b.String()
}

// padLogo adds the blank space a config asks for around the art. Blank lines
// stay blank instead of turning into runs of spaces.
func padLogo(lines []string, padding logoPadding) []string {
	p := padding.clamped()
	if p == (logoPadding{}) {
		return lines
	}

	out := make([]string, 0, len(lines)+p.Top+p.Bottom)
	for i := 0; i < p.Top; i++ {
		out = append(out, "")
	}

	left, right := strings.Repeat(" ", p.Left), strings.Repeat(" ", p.Right)
	for _, line := range lines {
		if line == "" {
			out = append(out, "")
			continue
		}
		out = append(out, left+line+right)
	}

	for i := 0; i < p.Bottom; i++ {
		out = append(out, "")
	}
	return out
}

func (p logoPadding) clamped() logoPadding {
	clamp := func(n int) int {
		switch {
		case n < 0:
			return 0
		case n > maxLogoPadding:
			return maxLogoPadding
		}
		return n
	}
	return logoPadding{
		Top:    clamp(p.Top),
		Right:  clamp(p.Right),
		Bottom: clamp(p.Bottom),
		Left:   clamp(p.Left),
	}
}
