package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type settings struct {
	Logo      string
	Color     bool
	Structure string
	LogoStyle logoStyle
}

func defaultSettings() settings {
	return settings{Logo: "auto", Color: true}
}

type configFile struct {
	Logo      json.RawMessage `json:"logo"`
	Color     *bool           `json:"color"`
	Structure *string         `json:"structure"`
}

func configPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "purrfetch", "config.json")
}

func loadSettings() settings {
	s := defaultSettings()
	path := configPath()
	if path == "" {
		return s
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(os.Stderr, "purrfetch: %v\n", err)
		}
		return s
	}

	var cf configFile
	if err := json.Unmarshal(data, &cf); err != nil {
		fmt.Fprintf(os.Stderr, "purrfetch: %s: %v\n", path, err)
		return s
	}

	logo, style, ok := parseLogoSetting(cf.Logo)
	if !ok {
		fmt.Fprintf(os.Stderr, "purrfetch: %s: \"logo\" must be a name, a path, or an object with \"source\"\n", path)
	}
	if logo != "" {
		s.Logo = logo
	}
	s.LogoStyle = style
	if cf.Color != nil {
		s.Color = *cf.Color
	}
	if cf.Structure != nil {
		s.Structure = *cf.Structure
	}
	return s
}

// parseLogoSetting reads the "logo" key of purrfetch's own config. It accepts
// a plain string as before and the object form fastfetch uses, so both
//
//	"logo": "C:/art.txt"
//	"logo": {"source": "C:/art.txt", "color": {"1": "magenta"}}
//
// work. The boolean is false when the value is neither.
func parseLogoSetting(raw json.RawMessage) (string, logoStyle, bool) {
	if len(raw) == 0 {
		return "", logoStyle{}, true
	}

	var name string
	if json.Unmarshal(raw, &name) == nil {
		return strings.TrimSpace(name), logoStyle{}, true
	}

	obj, ok := parseLogoObject(raw)
	if !ok {
		return "", logoStyle{}, false
	}
	return obj.logoSource(), obj.style(), true
}
