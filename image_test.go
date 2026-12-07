package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImageLogo(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "logo.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.NRGBA{R: 255, A: 255})
		}
	}
	if err := png.Encode(file, img); err != nil {
		t.Fatal(err)
	}
	file.Close()

	lines, err := imageLogo(path, 4, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Errorf("rows = %d, want 2", len(lines))
	}
	for _, line := range lines {
		if got := visibleWidth(line); got != 4 {
			t.Errorf("colored width = %d, want 4", got)
		}
		if !strings.Contains(line, "▀") {
			t.Errorf("expected half blocks in %q", line)
		}
	}

	mono, err := imageLogo(path, 4, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(mono) != 2 || visibleWidth(mono[0]) != 4 {
		t.Errorf("mono rows=%d width=%d", len(mono), visibleWidth(mono[0]))
	}
}
