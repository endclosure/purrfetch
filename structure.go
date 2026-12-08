package main

import (
	"fmt"
	"os"
	"strings"
)

var knownModules = map[string]bool{
	"os": true, "host": true, "kernel": true, "uptime": true,
	"packages": true, "shell": true, "resolution": true, "de": true,
	"wm": true, "theme": true, "icons": true, "font": true,
	"terminal": true, "cpu": true, "gpu": true, "memory": true,
	"swap": true, "disk": true, "localip": true, "locale": true,
	"battery": true, "users": true, "board": true, "bios": true,
	"loadavg": true, "processes": true, "cputemp": true, "sound": true,
}

var moduleAliases = map[string]string{
	"ip":          "localip",
	"mem":         "memory",
	"ram":         "memory",
	"distro":      "os",
	"mainboard":   "board",
	"motherboard": "board",
	"load":        "loadavg",
	"loadaverage": "loadavg",
	"temp":        "cputemp",
	"temperature": "cputemp",
	"sensors":     "cputemp",
	"audio":       "sound",
}

var minimalModules = []string{"os", "host", "kernel", "uptime", "shell", "cpu", "memory"}

func moduleID(key string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(key) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func applyStructure(fields []field, spec string) []field {
	if strings.TrimSpace(spec) == "" || strings.EqualFold(strings.TrimSpace(spec), "all") {
		return fields
	}

	byID := make(map[string]field, len(fields))
	for _, f := range fields {
		byID[moduleID(f.Key)] = f
	}

	tokens := strings.FieldsFunc(spec, func(r rune) bool {
		return r == ':' || r == ',' || r == ';' || r == ' '
	})

	included := make(map[string]bool, len(fields))
	removed := make(map[string]bool)
	result := make([]field, 0, len(fields))

	add := func(id string) {
		if f, ok := byID[id]; ok && !included[id] {
			result = append(result, f)
			included[id] = true
		}
	}

	for _, token := range tokens {
		remove := strings.HasPrefix(token, "-")
		name := moduleID(strings.TrimPrefix(token, "-"))
		if canonical, ok := moduleAliases[name]; ok {
			name = canonical
		}
		if name == "" {
			continue
		}

		if remove {
			removed[name] = true
			continue
		}

		switch name {
		case "all":
			for _, f := range fields {
				add(moduleID(f.Key))
			}
		case "min":
			for _, id := range minimalModules {
				add(id)
			}
		default:
			if !knownModules[name] {
				fmt.Fprintf(os.Stderr, "purrfetch: unknown module %q\n", token)
				continue
			}
			add(name)
		}
	}

	filtered := result[:0]
	for _, f := range result {
		if !removed[moduleID(f.Key)] {
			filtered = append(filtered, f)
		}
	}
	return filtered
}
