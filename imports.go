package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type layoutItem struct {
	Module  string
	Label   string
	Color   string
	Text    string
	Format  string
	Break   bool
	Options map[string]any
}

type importedConfig struct {
	Logo        string
	LogoIgnored bool
	LogoWidth   int
	LogoStyle   logoStyle
	Structure   string
	Separator   string
	Animation   animationSpec
	Labels      map[string]string
	Colors      map[string]string
	Layout      []layoutItem
}

var fastfetchModules = map[string]string{
	"os":          "os",
	"host":        "host",
	"kernel":      "kernel",
	"uptime":      "uptime",
	"packages":    "packages",
	"shell":       "shell",
	"display":     "resolution",
	"de":          "de",
	"wm":          "wm",
	"theme":       "theme",
	"icons":       "icons",
	"font":        "font",
	"terminal":    "terminal",
	"cpu":         "cpu",
	"gpu":         "gpu",
	"memory":      "memory",
	"swap":        "swap",
	"disk":        "disk",
	"localip":     "localip",
	"locale":      "locale",
	"battery":     "battery",
	"users":       "users",
	"board":       "board",
	"bios":        "bios",
	"loadavg":     "loadavg",
	"processes":   "processes",
	"sound":       "sound",
	"temperature": "cputemp",
	"lm":          "lm",
	"wmtheme":     "wmtheme",
	"command":     "command",
	"media":       "media",
	"datetime":    "datetime",
	"colors":      "colors",
}

var neofetchModules = map[string]string{
	"distro":     "os",
	"model":      "host",
	"kernel":     "kernel",
	"uptime":     "uptime",
	"packages":   "packages",
	"shell":      "shell",
	"resolution": "resolution",
	"de":         "de",
	"wm":         "wm",
	"theme":      "theme",
	"icons":      "icons",
	"font":       "font",
	"term":       "terminal",
	"cpu":        "cpu",
	"gpu":        "gpu",
	"memory":     "memory",
	"swap":       "swap",
	"disk":       "disk",
	"localip":    "localip",
	"locale":     "locale",
	"battery":    "battery",
	"users":      "users",
}

var (
	neofetchInfo  = regexp.MustCompile(`(?m)^\s*info\s+"([^"]*)"\s+([A-Za-z0-9_]+)`)
	neofetchAscii = regexp.MustCompile(`(?m)^\s*(?:ascii_distro|ascii_logo)\s*=\s*"?([^"#\s]+)"?`)
)

func importConfig(spec string) (importedConfig, error) {
	switch strings.ToLower(strings.TrimSpace(spec)) {
	case "fastfetch":
		return importFile(filepath.Join(configBaseDir(), "fastfetch", "config.jsonc"))
	case "neofetch":
		return importFile(filepath.Join(configBaseDir(), "neofetch", "config.conf"))
	}
	return importFile(expandHome(spec))
}

func importFile(path string) (importedConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return importedConfig{}, fmt.Errorf("no config at %s", path)
		}
		return importedConfig{}, fmt.Errorf("config: %w", err)
	}
	if looksLikeJSON(data) {
		return parseFastfetch(data)
	}
	return parseNeofetch(data)
}

func configBaseDir() string {
	if dir, err := os.UserConfigDir(); err == nil {
		return dir
	}
	return filepath.Join(os.Getenv("HOME"), ".config")
}

func expandHome(path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, path[1:])
		}
	}
	return path
}

func looksLikeJSON(data []byte) bool {
	for _, line := range splitLines(string(data)) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") || strings.HasPrefix(line, "/*") || strings.HasPrefix(line, "#") {
			continue
		}
		return strings.HasPrefix(line, "{")
	}
	return false
}

func stripJSONC(data []byte) []byte {
	src := string(data)
	var b strings.Builder
	inString, escaped := false, false

	for i := 0; i < len(src); i++ {
		c := src[i]
		if inString {
			b.WriteByte(c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			b.WriteByte(c)
			continue
		}
		if c == '/' && i+1 < len(src) && src[i+1] == '/' {
			for i < len(src) && src[i] != '\n' {
				i++
			}
			if i < len(src) {
				b.WriteByte('\n')
			}
			continue
		}
		if c == '/' && i+1 < len(src) && src[i+1] == '*' {
			i += 2
			for i+1 < len(src) && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			i++
			continue
		}
		b.WriteByte(c)
	}

	return []byte(removeTrailingCommas(b.String()))
}

func removeTrailingCommas(src string) string {
	var b strings.Builder
	inString, escaped := false, false

	for i := 0; i < len(src); i++ {
		c := src[i]
		if inString {
			b.WriteByte(c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			b.WriteByte(c)
			continue
		}
		if c == ',' {
			j := i + 1
			for j < len(src) && strings.ContainsRune(" \t\r\n", rune(src[j])) {
				j++
			}
			if j < len(src) && (src[j] == '}' || src[j] == ']') {
				continue
			}
		}
		b.WriteByte(c)
	}
	return b.String()
}

type fastfetchFile struct {
	Logo      json.RawMessage   `json:"logo"`
	Animation json.RawMessage   `json:"animation"`
	Modules   []json.RawMessage `json:"modules"`
	Display   struct {
		Separator string `json:"separator"`
	} `json:"display"`
}

func parseFastfetch(data []byte) (importedConfig, error) {
	var file fastfetchFile
	if err := json.Unmarshal(stripJSONC(data), &file); err != nil {
		return importedConfig{}, fmt.Errorf("fastfetch config: %w", err)
	}

	separator := file.Display.Separator
	if separator == "" {
		separator = ": "
	}
	out := importedConfig{
		Separator: separator,
		Labels:    make(map[string]string),
		Colors:    make(map[string]string),
	}
	out.Logo, out.LogoIgnored = fastfetchLogo(file.Logo)
	out.LogoWidth = fastfetchLogoWidth(file.Logo)
	out.LogoStyle = fastfetchLogoStyle(file.Logo)

	rawAnimation := file.Animation
	if len(rawAnimation) == 0 {
		rawAnimation = fastfetchLogoAnimation(file.Logo)
	}
	if len(rawAnimation) > 0 {
		spec, err := parseAnimationSetting(rawAnimation)
		if err != nil {
			fmt.Fprintf(os.Stderr, "purrfetch: %v\n", err)
		} else {
			out.Animation = spec
		}
	}

	ids := make([]string, 0, len(file.Modules))
	seen := make(map[string]bool, len(file.Modules))

	for _, raw := range file.Modules {
		item, id, ok := fastfetchItem(raw)
		if item != nil {
			out.Layout = append(out.Layout, *item)
		}
		if !ok || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
		if item.Label != "" {
			out.Labels[id] = item.Label
		}
		if item.Color != "" {
			out.Colors[id] = item.Color
		}
	}
	out.Structure = strings.Join(ids, ":")

	if out.Logo == "" && out.Structure == "" && len(out.Layout) == 0 {
		return out, fmt.Errorf("fastfetch config: no logo or modules found")
	}
	return out, nil
}

func fastfetchLogoAnimation(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return nil
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) != nil {
		return nil
	}
	return obj["animation"]
}

func fastfetchItem(raw json.RawMessage) (*layoutItem, string, bool) {
	var name string
	if json.Unmarshal(raw, &name) == nil {
		switch moduleID(name) {
		case "break":
			return &layoutItem{Break: true}, "", false
		case "title":
			return nil, "", false
		}
		id, ok := fastfetchModules[moduleID(name)]
		if !ok {
			return nil, "", false
		}
		return &layoutItem{Module: id}, id, true
	}

	var obj struct {
		Type     string `json:"type"`
		Key      string `json:"key"`
		KeyColor string `json:"keyColor"`
		Format   string `json:"format"`
		Text     string `json:"text"`
	}
	if json.Unmarshal(raw, &obj) != nil {
		return nil, "", false
	}

	options := map[string]any{}
	_ = json.Unmarshal(raw, &options)

	switch moduleID(obj.Type) {
	case "break":
		return &layoutItem{Break: true}, "", false
	case "custom":
		if obj.Format == "" {
			return nil, "", false
		}
		return &layoutItem{Module: "custom", Text: obj.Format}, "", false
	case "title":
		return &layoutItem{Module: "title", Label: obj.Key, Color: obj.KeyColor, Text: obj.Format}, "", false
	case "command":
		return &layoutItem{Module: "command", Label: obj.Key, Color: obj.KeyColor, Text: obj.Text, Format: obj.Format}, "", false
	}

	id, ok := fastfetchModules[moduleID(obj.Type)]
	if !ok {
		return nil, "", false
	}
	return &layoutItem{Module: id, Label: obj.Key, Color: obj.KeyColor, Format: obj.Format, Options: options}, id, true
}

func fastfetchLogo(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 {
		return "", false
	}

	var name string
	if json.Unmarshal(raw, &name) == nil {
		if isImagePath(name) {
			if supportedImage(name) {
				return expandHome(name), false
			}
			return "", true
		}
		return logoToken(name), false
	}

	var obj struct {
		Source string `json:"source"`
		Type   string `json:"type"`
	}
	if json.Unmarshal(raw, &obj) != nil {
		return "", false
	}
	if strings.EqualFold(obj.Type, "none") {
		return "none", false
	}
	if obj.Source != "" {
		if isImagePath(obj.Source) {
			if supportedImage(obj.Source) {
				return expandHome(obj.Source), false
			}
			return "", true
		}
		return logoToken(obj.Source), false
	}
	if strings.EqualFold(obj.Type, "small") {
		return "small", false
	}
	return "", false
}

func fastfetchLogoStyle(raw json.RawMessage) logoStyle {
	obj, ok := parseLogoObject(raw)
	if !ok {
		return logoStyle{}
	}
	return obj.style()
}

func fastfetchLogoWidth(raw json.RawMessage) int {
	var obj struct {
		Width int `json:"width"`
	}
	if json.Unmarshal(raw, &obj) == nil && obj.Width > 0 && obj.Width <= 200 {
		return obj.Width
	}
	return 0
}

func logoToken(name string) string {
	name = strings.TrimSpace(name)
	lower := strings.ToLower(name)
	if hasBuiltinLogo(lower) {
		return lower
	}
	if isImagePath(lower) {
		if supportedImage(lower) {
			return expandHome(name)
		}
		return ""
	}
	if strings.HasSuffix(lower, ".txt") || strings.HasPrefix(name, "/") || strings.HasPrefix(name, "~") || strings.Contains(name, "/") {
		return expandHome(name)
	}
	return ""
}

func parseNeofetch(data []byte) (importedConfig, error) {
	text := string(data)
	out := importedConfig{
		Labels: make(map[string]string),
		Colors: make(map[string]string),
	}

	if match := neofetchAscii.FindStringSubmatch(text); match != nil {
		name := strings.Trim(strings.TrimSpace(match[1]), `"';`)
		if strings.EqualFold(name, "auto") {
			out.Logo = "auto"
		} else if hasBuiltinLogo(strings.ToLower(name)) {
			out.Logo = strings.ToLower(name)
		} else if strings.ContainsAny(name, "/.~") {
			out.Logo = expandHome(name)
		}
	}

	matches := neofetchInfo.FindAllStringSubmatch(text, -1)
	ids := make([]string, 0, len(matches))
	seen := make(map[string]bool)
	for _, match := range matches {
		id, ok := neofetchModules[moduleID(match[2])]
		if !ok || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
		if label := strings.TrimSpace(match[1]); label != "" {
			out.Labels[id] = label
		}
	}
	out.Structure = strings.Join(ids, ":")

	if out.Logo == "" && out.Structure == "" {
		return out, fmt.Errorf("neofetch config: no info lines found")
	}
	return out, nil
}

func renderTitleFormat(format string, in info) string {
	if format == "" {
		return in.Title
	}
	return expandFormat(format, nil, map[string]string{
		"user-name": in.User,
		"username":  in.User,
		"user":      in.User,
		"host-name": in.Host,
		"host":      in.Host,
	}, true)
}

func applyLabels(fields []field, labels, colors map[string]string) []field {
	out := make([]field, len(fields))
	copy(out, fields)
	for i := range out {
		if out[i].Raw {
			continue
		}
		id := moduleID(out[i].Key)
		if label := labels[id]; label != "" {
			out[i].Key = label
		}
		if color := colors[id]; color != "" {
			out[i].Color = color
		}
	}
	return out
}
