package main

import (
	"strconv"
	"strings"
)

var formatColorNames = map[string]string{
	"black":   "30",
	"red":     "31",
	"green":   "32",
	"yellow":  "33",
	"blue":    "34",
	"magenta": "35",
	"cyan":    "36",
	"white":   "37",
	"default": "39",
}

var formatColorModifiers = map[string]string{
	"reset":     "0",
	"bold":      "1",
	"bright":    "1",
	"dim":       "2",
	"italic":    "3",
	"underline": "4",
	"blink":     "5",
	"inverse":   "7",
	"hidden":    "8",
	"strike":    "9",
}

func expandFormat(format string, args []string, names map[string]string, useColor bool) string {
	if format == "" {
		return ""
	}

	var b strings.Builder
	b.Grow(len(format) + 16)
	var conds []bool
	colored := false

	active := func() bool {
		for _, ok := range conds {
			if !ok {
				return false
			}
		}
		return true
	}

	for i := 0; i < len(format); i++ {
		if format[i] != '{' {
			if active() {
				b.WriteByte(format[i])
			}
			continue
		}

		end := strings.IndexByte(format[i:], '}')
		if end < 1 {
			if active() {
				b.WriteByte(format[i])
			}
			continue
		}
		token := format[i+1 : i+end]
		i += end

		switch {
		case token == "?" || token == "/":
			if len(conds) > 0 {
				conds = conds[:len(conds)-1]
			}
		case strings.HasPrefix(token, "?"):
			conds = append(conds, formatValueSet(token[1:], args, names))
		case strings.HasPrefix(token, "/"):
			conds = append(conds, !formatValueSet(token[1:], args, names))
		case strings.HasPrefix(token, "#"):
			if !active() || !useColor {
				continue
			}
			code := formatColorSGR(token[1:])
			if code == "" {
				continue
			}
			b.WriteString(code)
			colored = code != resetSGR
		case token == "-":
			if active() && useColor {
				b.WriteString(resetSGR)
			}
			colored = false
		default:
			if !active() {
				continue
			}
			if n, err := strconv.Atoi(token); err == nil {
				if n >= 1 && n <= len(args) {
					b.WriteString(args[n-1])
				} else {
					b.WriteString("{" + token + "}")
				}
				continue
			}
			if value, ok := names[token]; ok {
				b.WriteString(value)
				continue
			}
			b.WriteString("{" + token + "}")
		}
	}

	if colored && useColor {
		b.WriteString(resetSGR)
	}
	return b.String()
}

func formatValueSet(token string, args []string, names map[string]string) bool {
	if n, err := strconv.Atoi(token); err == nil {
		if n < 1 || n > len(args) {
			return false
		}
		return valueSet(args[n-1])
	}
	return valueSet(names[token])
}

func valueSet(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if f, err := strconv.ParseFloat(value, 64); err == nil {
		return f > 0
	}
	return true
}

func formatColorSGR(spec string) string {
	s := strings.TrimSpace(spec)
	lower := strings.ToLower(s)

	switch lower {
	case "", "0", "reset", "reset_":
		return resetSGR
	case "keys":
		return sgrPrefix(accent, true)
	case "title":
		return sgrPrefix(accent, false)
	case "separator":
		return sgrPrefix(muted, false)
	}

	if strings.HasPrefix(s, "#") {
		if r, g, b, ok := parseHexColor(s); ok {
			return "\x1b[38;2;" + strconv.Itoa(r) + ";" + strconv.Itoa(g) + ";" + strconv.Itoa(b) + "m"
		}
		return ""
	}
	if strings.HasPrefix(s, "@") {
		if n, err := strconv.Atoi(s[1:]); err == nil && n >= 0 && n <= 255 {
			return "\x1b[38;5;" + strconv.Itoa(n) + "m"
		}
		return ""
	}
	if isSGRParams(s) {
		return "\x1b[" + s + "m"
	}

	var codes []string
	name := lower
	light := false

	for {
		matched := false
		for modifier, code := range formatColorModifiers {
			if strings.HasPrefix(name, modifier+"_") {
				codes = append(codes, code)
				name = strings.TrimPrefix(name, modifier+"_")
				matched = true
				break
			}
		}
		if !matched {
			break
		}
	}

	if strings.HasPrefix(name, "light_") {
		light = true
		name = strings.TrimPrefix(name, "light_")
	}

	code, ok := formatColorNames[name]
	if !ok {
		if name == "" && len(codes) > 0 {
			return "\x1b[" + strings.Join(codes, ";") + "m"
		}
		return ""
	}
	if n, err := strconv.Atoi(code); err == nil && light && n >= 30 && n <= 37 {
		code = strconv.Itoa(n + 60)
	}
	codes = append(codes, code)
	return "\x1b[" + strings.Join(codes, ";") + "m"
}

func isSGRParams(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if (s[i] < '0' || s[i] > '9') && s[i] != ';' {
			return false
		}
	}
	return true
}

func parseHexColor(s string) (int, int, int, bool) {
	s = strings.TrimPrefix(s, "#")
	s = strings.TrimPrefix(s, "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return 0, 0, 0, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return int(v >> 16 & 0xff), int(v >> 8 & 0xff), int(v & 0xff), true
}
