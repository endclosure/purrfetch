package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type settings struct {
	Logo      string
	Color     bool
	Structure string
}

func defaultSettings() settings {
	return settings{Logo: "auto", Color: true}
}

type configFile struct {
	Logo      *string `json:"logo"`
	Color     *bool   `json:"color"`
	Structure *string `json:"structure"`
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
	if cf.Logo != nil && *cf.Logo != "" {
		s.Logo = *cf.Logo
	}
	if cf.Color != nil {
		s.Color = *cf.Color
	}
	if cf.Structure != nil {
		s.Structure = *cf.Structure
	}
	return s
}
