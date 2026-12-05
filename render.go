package main

import (
	"fmt"
	"regexp"
	"strings"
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

func colorize(c rgb, s string) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s\x1b[0m", c.r, c.g, c.b, s)
}

func paint(s string, c rgb, bold, useColor bool) string {
	if !useColor {
		return s
	}
	if bold {
		return fmt.Sprintf("\x1b[1;38;2;%d;%d;%dm%s\x1b[0m", c.r, c.g, c.b, s)
	}
	return colorize(c, s)
}

func stripANSI(s string) string {
	return ansiRE.ReplaceAllString(s, "")
}

func visibleWidth(s string) int {
	return len([]rune(stripANSI(s)))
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

func render(in info, logo []string, useColor bool, separator string, palette bool) {
	logoWidth := 0
	for _, line := range logo {
		if n := visibleWidth(line); n > logoWidth {
			logoWidth = n
		}
	}

	lines := infoLines(in, useColor, separator, palette)

	if logoWidth == 0 {
		for _, line := range lines {
			fmt.Println(strings.TrimRight(line, " "))
		}
		return
	}

	rows := len(lines)
	if len(logo) > rows {
		rows = len(logo)
	}

	for i := 0; i < rows; i++ {
		left := strings.Repeat(" ", logoWidth)
		if i < len(logo) && strings.TrimSpace(stripANSI(logo[i])) != "" {
			left = padRight(logo[i], logoWidth)
			if useColor && !strings.Contains(logo[i], "\x1b") {
				t := 0.0
				if len(logo) > 1 {
					t = float64(i) / float64(len(logo)-1)
				}
				left = colorize(lerp(logoTop, logoBottom, t), left)
			}
		}

		right := ""
		if i < len(lines) {
			right = lines[i]
		}
		if right == "" {
			fmt.Println(strings.TrimRight(left, " "))
			continue
		}
		fmt.Printf("%s   %s\n", left, right)
	}

	for _, line := range in.Footer {
		if !useColor {
			line = stripANSI(line)
		}
		fmt.Println(strings.TrimRight(line, " "))
	}
}

func infoLines(in info, useColor bool, separator string, palette bool) []string {
	if separator == "" {
		separator = "  "
	}
	sepWidth := len([]rune(separator))

	width := 0
	if !in.Compact {
		for _, f := range in.Fields {
			if f.Raw {
				continue
			}
			if n := len([]rune(f.Key)); n > width {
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
		var painted string
		if useColor && f.Color != "" {
			painted = f.Color + key + "\x1b[0m"
		} else {
			painted = paint(key, accent, true, useColor)
		}

		value := f.Values[0]
		if f.Format != "" {
			value = expandFormat(f.Format, f.Args, f.Names)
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
