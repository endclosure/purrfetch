package main

import "strings"

// distroColors holds the brand colors of each bundled OS logo, top to bottom.
// A single color is painted flat; several colors blend vertically into a
// gradient. Logos without an entry (cat, small, custom art) keep the default
// orange-to-pink gradient.
var distroColors = map[string][]rgb{
	"almalinux":   {{14, 74, 117}, {35, 165, 160}},
	"alpine":      {{13, 89, 127}, {42, 127, 168}},
	"amazon":      {{255, 153, 0}, {20, 110, 180}},
	"arch":        {{23, 147, 209}},
	"artix":       {{15, 155, 215}},
	"bedrock":     {{140, 146, 155}, {90, 96, 105}},
	"cachyos":     {{10, 132, 255}, {0, 229, 192}},
	"centos":      {{147, 34, 121}, {239, 167, 36}},
	"debian":      {{215, 10, 83}},
	"deepin":      {{0, 124, 255}, {0, 194, 255}},
	"elementary":  {{54, 137, 230}, {100, 186, 255}},
	"endeavouros": {{127, 63, 191}, {200, 16, 46}},
	"fedora":      {{41, 65, 114}, {81, 162, 218}},
	"gentoo":      {{84, 72, 122}, {110, 95, 155}},
	"kali":        {{39, 119, 255}},
	"linuxmint":   {{134, 190, 67}, {169, 217, 107}},
	"macos":       {{184, 184, 189}, {124, 124, 130}},
	"manjaro":     {{53, 191, 164}},
	"mx":          {{14, 93, 169}, {87, 185, 71}},
	"nixos":       {{82, 119, 195}, {126, 186, 228}},
	"opensuse":    {{115, 186, 37}, {53, 185, 171}},
	"pop":         {{72, 185, 199}},
	"raspbian":    {{197, 26, 74}, {190, 30, 45}},
	"rocky":       {{16, 185, 129}},
	"slackware":   {{62, 106, 142}},
	"ubuntu":      {{233, 84, 32}, {119, 33, 111}},
	"void":        {{71, 128, 97}},
	"windows":     {{0, 120, 212}, {0, 180, 240}},
	"zorin":       {{20, 164, 232}, {12, 193, 224}},
}

// logoColors resolves a logo name the same way loadLogo does (aliases, auto
// detection) and returns its brand colors, or nil when it has none.
func logoColors(name string) []rgb {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" || key == "auto" {
		key = detectOSID()
	} else if canonical, ok := logoAliases[key]; ok {
		key = canonical
	}
	return distroColors[key]
}

// logoColorAt blends a logo's colors for a line at vertical position t (0 at
// the top, 1 at the bottom). No colors fall back to the default gradient.
func logoColorAt(colors []rgb, t float64) rgb {
	switch len(colors) {
	case 0:
		return lerp(logoTop, logoBottom, t)
	case 1:
		return colors[0]
	}

	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	pos := t * float64(len(colors)-1)
	i := int(pos)
	if i >= len(colors)-1 {
		return colors[len(colors)-1]
	}
	return lerp(colors[i], colors[i+1], pos-float64(i))
}
