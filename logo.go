package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

var (
	catLogo = []string{
		`   /\_____/\   `,
		`  /  o   o  \  `,
		` ( ==  ^  == ) `,
		`  )         (  `,
		` (           ) `,
		`( (  )   (  ) )`,
		`(__(__)___(__)__)`,
		`   ||       ||  `,
		`   ||       ||  `,
		`  _||_     _||_ `,
		` (____)   (____)`,
	}

	smallLogo = []string{
		` /\_/\ `,
		`( o.o )`,
		` > ^ < `,
	}
)

var ownLogos = map[string][]string{
	"cat":   catLogo,
	"small": smallLogo,
	"none":  nil,
}

var logoAliases = map[string]string{
	"archarm":             "arch",
	"arcolinux":           "arch",
	"archcraft":           "arch",
	"blackarch":           "arch",
	"rebornos":            "arch",
	"manjaro-arm":         "manjaro",
	"lmde":                "linuxmint",
	"neon":                "ubuntu",
	"kubuntu":             "ubuntu",
	"xubuntu":             "ubuntu",
	"lubuntu":             "ubuntu",
	"ubuntu-mate":         "ubuntu",
	"devuan":              "debian",
	"funtoo":              "gentoo",
	"opensuse-tumbleweed": "opensuse",
	"opensuse-leap":       "opensuse",
	"suse":                "opensuse",
	"sles":                "opensuse",
	"amzn":                "amazon",
	"centos-stream":       "centos",
}

func isImagePath(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".ico", ".tga", ".svg", ".avif", ".heic":
		return true
	}
	return false
}

func supportedImage(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif":
		return true
	}
	return false
}

func hasBuiltinLogo(name string) bool {
	if _, ok := ownLogos[name]; ok {
		return true
	}
	if _, ok := distroLogos[name]; ok {
		return true
	}
	_, ok := logoAliases[name]
	return ok
}

func logoNames() []string {
	names := make([]string, 0, len(ownLogos)+len(distroLogos)+1)
	names = append(names, "auto")
	for name := range ownLogos {
		names = append(names, name)
	}
	for name := range distroLogos {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func loadLogo(name string, width int, useColor bool) ([]string, error) {
	key := strings.ToLower(strings.TrimSpace(name))

	if key == "" || key == "auto" {
		if lines, ok := distroLogos[detectOSID()]; ok {
			return lines, nil
		}
		return catLogo, nil
	}

	if canonical, ok := logoAliases[key]; ok {
		key = canonical
	}
	if lines, ok := distroLogos[key]; ok {
		return lines, nil
	}
	if lines, ok := ownLogos[key]; ok {
		return lines, nil
	}

	if isImagePath(name) {
		if !supportedImage(name) {
			return nil, fmt.Errorf("logo %q: unsupported image format (png, jpeg and gif work)", name)
		}
		return imageLogo(name, width, useColor)
	}

	data, err := os.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("unknown logo %q (try --list-logos or pass a file path)", name)
	}
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return nil, fmt.Errorf("logo %q is not a text file", name)
	}
	lines := splitLines(strings.TrimRight(string(data), "\r\n"))
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	return lines, nil
}
