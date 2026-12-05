package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type collectOptions struct {
	hostname bool
	ipv6     bool
}

func collectOptionsFromLayout(items []layoutItem) collectOptions {
	var opts collectOptions
	for _, item := range items {
		switch item.Module {
		case "host":
			if optionBool(item.Options, "hostname") {
				opts.hostname = true
			}
		case "localip":
			if value, ok := item.Options["showIpv4"].(bool); ok && !value {
				opts.ipv6 = true
			}
		}
	}
	return opts
}

func optionString(opts map[string]any, key, def string) string {
	if value, ok := opts[key].(string); ok && value != "" {
		return value
	}
	return def
}

func optionBool(opts map[string]any, key string) bool {
	value, ok := opts[key].(bool)
	return ok && value
}

func optionInt(opts map[string]any, key string, def int) int {
	value, ok := opts[key].(float64)
	if !ok {
		return def
	}
	return int(value)
}

func labelOr(label, def string) string {
	if label != "" {
		return label
	}
	return def
}

func expandFormat(format string, args []string, names map[string]string) string {
	if format == "" {
		return ""
	}

	var b strings.Builder
	for i := 0; i < len(format); i++ {
		if format[i] == '{' {
			if end := strings.IndexByte(format[i:], '}'); end > 1 {
				token := format[i+1 : i+end]
				if n, err := strconv.Atoi(token); err == nil {
					if n >= 1 && n <= len(args) {
						b.WriteString(args[n-1])
						i += end
						continue
					}
				} else if value, ok := names[token]; ok {
					b.WriteString(value)
					i += end
					continue
				}
			}
		}
		b.WriteByte(format[i])
	}
	return b.String()
}

func datetimeArgs(now time.Time) []string {
	hour12 := now.Hour() % 12
	if hour12 == 0 {
		hour12 = 12
	}
	dayInWeek := int(now.Weekday())
	if dayInWeek == 0 {
		dayInWeek = 7
	}

	return []string{
		strconv.Itoa(now.Year()),
		now.Format("06"),
		strconv.Itoa(int(now.Month())),
		now.Format("01"),
		now.Format("January"),
		now.Format("Jan"),
		strconv.Itoa(now.YearDay()/7 + 1),
		now.Format("Monday"),
		now.Format("Mon"),
		strconv.Itoa(now.YearDay()),
		strconv.Itoa(now.Day()),
		strconv.Itoa(dayInWeek),
		strconv.Itoa(now.Hour()),
		now.Format("15"),
		strconv.Itoa(hour12),
		now.Format("03"),
		strconv.Itoa(now.Minute()),
		now.Format("04"),
		strconv.Itoa(now.Second()),
		now.Format("05"),
		now.Format("-0700"),
		now.Format("MST"),
		now.Format("02"),
		now.Format("PM"),
	}
}

func runCommand(text string) (string, bool) {
	if strings.TrimSpace(text) == "" {
		return "", false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "sh", "-c", text).Output()
	line := firstLine(string(out))
	if line == "" {
		return "", false
	}
	if err != nil && len(out) == 0 {
		return "", false
	}
	return line, true
}

func mediaArgs() ([]string, bool) {
	out, err := exec.Command("playerctl", "metadata", "--format", "{{artist}}\t{{title}}\t{{album}}").Output()
	if err != nil {
		return nil, false
	}

	parts := strings.Split(strings.TrimRight(string(out), "\n"), "\t")
	for len(parts) < 3 {
		parts = append(parts, "")
	}
	artist, title, album := parts[0], parts[1], parts[2]
	if strings.TrimSpace(artist+title) == "" {
		return nil, false
	}

	return []string{strings.TrimSpace(artist + " - " + title), title, artist, album}, true
}

func loginManager() string {
	if id := os.Getenv("XDG_SESSION_ID"); id != "" {
		for _, line := range splitLines(readFile("/run/systemd/sessions/" + id)) {
			if strings.HasPrefix(line, "SERVICE=") {
				if name := strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(line, "SERVICE=")), ".service"); name != "" {
					return name
				}
			}
		}
	}

	target, err := os.Readlink("/etc/systemd/system/display-manager.service")
	if err != nil {
		return ""
	}
	name := filepath.Base(target)
	return strings.TrimSuffix(name, ".service")
}

func wmTheme() string {
	wm := strings.ToLower(windowManager())
	for _, compositor := range []string{"hyprland", "sway", "river", "wayfire", "labwc"} {
		if strings.Contains(wm, compositor) {
			return ""
		}
	}
	return gtkSetting("gtk-theme")
}

func colorModuleLines(item layoutItem) []string {
	pad := strings.Repeat(" ", optionInt(item.Options, "paddingLeft", 0))

	glyph := ""
	switch optionString(item.Options, "symbol", "block") {
	case "circle":
		glyph = "● "
	case "diamond":
		glyph = "◆ "
	case "triangle":
		glyph = "▲ "
	case "square":
		glyph = "■ "
	case "star":
		glyph = "★ "
	}

	if glyph != "" {
		var b strings.Builder
		b.WriteString(pad)
		for i := 8; i >= 1; i-- {
			fmt.Fprintf(&b, "\x1b[38;5;%dm%s", i, glyph)
		}
		b.WriteString("\x1b[0m")
		return []string{strings.TrimRight(b.String(), " ")}
	}

	lines := paletteLines()
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		out = append(out, pad+line)
	}
	return out
}

func applyLayout(in *info, items []layoutItem) {
	byID := make(map[string][]field, len(in.Fields))
	for _, f := range in.Fields {
		id := moduleID(f.Key)
		byID[id] = append(byID[id], f)
	}

	out := make([]field, 0, len(items))
	for _, item := range items {
		switch item.Module {
		case "":
			if item.Break {
				if len(in.Footer) > 0 {
					in.Footer = append(in.Footer, "")
				} else {
					out = append(out, field{Raw: true, Values: []string{""}})
				}
			} else if item.Text != "" {
				out = append(out, field{Raw: true, Values: []string{item.Text}})
			}
		case "custom":
			out = append(out, field{Raw: true, Values: []string{item.Text}})
		case "title":
			text := renderTitleFormat(item.Text, *in)
			if item.Label != "" {
				text = item.Label + ": " + text
			}
			out = append(out, field{Raw: true, Values: []string{text}})
			in.Title = ""
		case "colors":
			in.Footer = append(in.Footer, colorModuleLines(item)...)
		case "command":
			if value, ok := runCommand(item.Text); ok {
				out = append(out, field{
					Key:    labelOr(item.Label, "Command"),
					Color:  item.Color,
					Values: []string{value},
					Format: item.Format,
					Names:  map[string]string{"result": value},
				})
			}
		case "media":
			if args, ok := mediaArgs(); ok {
				out = append(out, field{
					Key:    labelOr(item.Label, "Media"),
					Color:  item.Color,
					Values: []string{args[0]},
					Format: item.Format,
					Args:   args,
				})
			}
		case "datetime":
			now := time.Now()
			args := datetimeArgs(now)
			f := field{
				Key:    labelOr(item.Label, "Date & Time"),
				Color:  item.Color,
				Format: item.Format,
				Args:   args,
			}
			if item.Format != "" {
				f.Values = []string{expandFormat(item.Format, args, nil)}
			} else {
				f.Values = []string{now.Format("2006-01-02 15:04:05")}
			}
			out = append(out, f)
		case "lm":
			if lm := loginManager(); lm != "" {
				out = append(out, field{Key: labelOr(item.Label, "LM"), Color: item.Color, Values: []string{lm}})
			}
		case "wmtheme":
			if theme := wmTheme(); theme != "" {
				out = append(out, field{Key: labelOr(item.Label, "WM Theme"), Color: item.Color, Values: []string{theme}})
			}
		default:
			candidates := byID[item.Module]
			if len(candidates) == 0 {
				continue
			}
			for _, f := range candidates {
				if item.Label != "" {
					f.Key = item.Label
				}
				if item.Color != "" {
					f.Color = item.Color
				}
				if item.Format != "" {
					f.Format = item.Format
				}
				out = append(out, f)
				if item.Module != "disk" {
					break
				}
			}
		}
	}
	in.Fields = out
}

func defaultUserConfig() string {
	path := filepath.Join(configBaseDir(), "purrfetch", "config.jsonc")
	if _, err := os.Stat(path); err == nil {
		return path
	}
	return ""
}
