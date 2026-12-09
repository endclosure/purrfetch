package main

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

type rgb struct{ r, g, b int }

var (
	logoTop    = rgb{247, 165, 49}
	logoBottom = rgb{226, 107, 208}
	accent     = rgb{247, 165, 49}
	accent2    = rgb{226, 107, 208}
	muted      = rgb{130, 130, 145}
	ansiRE     = regexp.MustCompile("\x1b\\[[0-9;]*[A-Za-z]")
)

func sgrPrefix(c rgb, bold bool) string {
	var b strings.Builder
	b.Grow(20)
	if bold {
		b.WriteString("\x1b[1;38;2;")
	} else {
		b.WriteString("\x1b[38;2;")
	}
	b.WriteString(strconv.Itoa(c.r))
	b.WriteByte(';')
	b.WriteString(strconv.Itoa(c.g))
	b.WriteByte(';')
	b.WriteString(strconv.Itoa(c.b))
	b.WriteByte('m')
	return b.String()
}

func colorize(c rgb, s string) string {
	return sgrPrefix(c, false) + s + "\x1b[0m"
}

func paint(s string, c rgb, bold, useColor bool) string {
	if !useColor {
		return s
	}
	return sgrPrefix(c, bold) + s + "\x1b[0m"
}

var basicColorCodes = map[string]int{
	"black": 0, "red": 1, "green": 2, "yellow": 3,
	"blue": 4, "magenta": 5, "cyan": 6, "white": 7,
}

func keyColorPrefix(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	if strings.IndexByte(name, 0x1b) >= 0 {
		return name
	}
	if strings.HasPrefix(name, "#") && len(name) == 7 {
		var r, g, b int
		if _, err := fmt.Sscanf(name, "#%02x%02x%02x", &r, &g, &b); err == nil {
			return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r, g, b)
		}
		return ""
	}
	if n, err := strconv.Atoi(name); err == nil && n >= 0 && n <= 255 {
		return fmt.Sprintf("\x1b[38;5;%dm", n)
	}

	lower := strings.ToLower(name)
	bright := false
	for _, mod := range []string{"bright_", "light_"} {
		if strings.HasPrefix(lower, mod) {
			bright = true
			lower = strings.TrimPrefix(lower, mod)
			break
		}
	}
	code, ok := basicColorCodes[lower]
	if !ok {
		return ""
	}
	if bright {
		code += 60
	}
	return fmt.Sprintf("\x1b[%dm", 30+code)
}

func stripANSI(s string) string {
	if strings.IndexByte(s, 0x1b) < 0 {
		return s
	}
	return ansiRE.ReplaceAllString(s, "")
}

func visibleWidth(s string) int {
	if strings.IndexByte(s, 0x1b) < 0 {
		return utf8.RuneCountInString(s)
	}
	return utf8.RuneCountInString(stripANSI(s))
}

func padRight(s string, width int) string {
	if n := width - visibleWidth(s); n > 0 {
		return s + strings.Repeat(" ", n)
	}
	return s
}

func lerp(a, b rgb, t float64) rgb {
	return rgb{
		r: a.r + int(float64(b.r-a.r)*t),
		g: a.g + int(float64(b.g-a.g)*t),
		b: a.b + int(float64(b.b-a.b)*t),
	}
}

func render(in info, logo []string, colors []rgb, useColor bool, separator string, palette bool) {
	for _, line := range fetchLines(in, logo, colors, useColor, separator, palette) {
		os.Stdout.WriteString(line)
		os.Stdout.WriteString("\n")
	}
}

func fetchLines(in info, logo []string, colors []rgb, useColor bool, separator string, palette bool) []string {
	return layoutLines(in, logo, colors, useColor, separator, palette, 0)
}

func layoutLines(in info, logo []string, colors []rgb, useColor bool, separator string, palette bool, wave float64) []string {
	logoWidth := 0
	for _, line := range logo {
		if n := visibleWidth(line); n > logoWidth {
			logoWidth = n
		}
	}

	lines := infoLines(in, useColor, separator, palette)
	blank := strings.Repeat(" ", logoWidth)
	rows := make([]string, 0, len(lines)+len(in.Footer))
	add := func(line string) {
		rows = append(rows, strings.TrimRight(line, " "))
	}

	if logoWidth == 0 {
		for _, line := range lines {
			add(line)
		}
		return rows
	}

	total := len(lines)
	if len(logo) > total {
		total = len(logo)
	}

	for i := 0; i < total; i++ {
		left := blank
		if i < len(logo) && strings.TrimSpace(stripANSI(logo[i])) != "" {
			left = padRight(logo[i], logoWidth)
			if useColor && !strings.Contains(logo[i], "\x1b") {
				t := 0.0
				if len(logo) > 1 {
					t = float64(i) / float64(len(logo)-1)
				}
				c := logoColorAt(colors, t)
				if wave != 0 {
					c = waveColor(c, math.Mod(wave+t*0.35, 1))
				}
				left = colorize(c, left)
			}
		}

		right := ""
		if i < len(lines) {
			right = lines[i]
		}
		if right == "" {
			add(left)
			continue
		}
		add(left + "   " + right)
	}

	for _, line := range in.Footer {
		if !useColor {
			line = stripANSI(line)
		}
		add(line)
	}
	return rows
}

func infoLines(in info, useColor bool, separator string, palette bool) []string {
	if separator == "" {
		separator = "  "
	}
	sepWidth := utf8.RuneCountInString(separator)

	width := 0
	if !in.Compact {
		for _, f := range in.Fields {
			if f.Raw {
				continue
			}
			if n := utf8.RuneCountInString(f.Key); n > width {
				width = n
			}
		}
	}

	var lines []string
	if in.Title != "" {
		lines = append(lines, titleLine(in, useColor))
	}

	for _, f := range in.Fields {
		if f.Raw {
			text := ""
			if len(f.Values) > 0 {
				text = f.Values[0]
			}
			if !useColor {
				text = stripANSI(text)
			}
			lines = append(lines, text)
			continue
		}

		key := f.Key
		if width > 0 {
			key = padRight(key, width)
		}
		painted := paint(key, accent, true, useColor)
		if useColor {
			colorName := f.Color
			if colorName == "" {
				colorName = in.KeyColor
			}
			if prefix := keyColorPrefix(colorName); prefix != "" {
				painted = prefix + key + "\x1b[0m"
			}
		}

		value := f.Values[0]
		if f.Format != "" {
			value = expandFormat(f.Format, f.Args, f.Names, useColor)
		}
		lines = append(lines, painted+separator+value)
		for _, extra := range f.Values[1:] {
			lines = append(lines, strings.Repeat(" ", width+sepWidth)+extra)
		}
	}

	if palette && useColor {
		lines = append(lines, "")
		lines = append(lines, paletteLines()...)
	}
	return lines
}

func titleLine(in info, useColor bool) string {
	if !useColor {
		return in.Title
	}
	return fmt.Sprintf("\x1b[1m%s\x1b[0m%s\x1b[1m%s\x1b[0m",
		colorize(accent, in.User),
		colorize(muted, "@"),
		colorize(accent2, in.Host),
	)
}

func paletteLines() []string {
	rows := make([]string, 0, 2)
	for _, base := range []int{0, 8} {
		var b strings.Builder
		for i := 0; i < 8; i++ {
			fmt.Fprintf(&b, "\x1b[48;5;%dm   \x1b[0m", base+i)
		}
		rows = append(rows, b.String())
	}
	return rows
}
