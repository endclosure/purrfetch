package main

import (
	"encoding/json"
	"image"
	"image/color"
	"image/gif"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseAnimationSetting(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		kind    string
		path    string
		fps     int
		seconds float64
		wantErr bool
	}{
		{name: "color wave", raw: `"Color Wave"`, kind: animationColorWave},
		{name: "colour spelling", raw: `"colorwave"`, kind: animationColorWave},
		{name: "decode", raw: `"decode"`, kind: animationDecode},
		{name: "typewriter", raw: `"typewriter"`, kind: animationTypewriter},
		{name: "typewritter", raw: `"typewritter"`, kind: animationTypewriter},
		{name: "off", raw: `"off"`, kind: ""},
		{name: "gif string needs path", raw: `"gif"`, wantErr: true},
		{
			name:    "gif object",
			raw:     `{"type": "gif", "path": "~/cat.gif", "fps": 12, "time": 4}`,
			kind:    animationGIF,
			path:    filepath.Join(mustHome(t), "cat.gif"),
			fps:     12,
			seconds: 4,
		},
		{name: "path implies gif", raw: `{"path": "/tmp/a.gif"}`, kind: animationGIF, path: "/tmp/a.gif"},
		{name: "unknown", raw: `"sparkles"`, wantErr: true},
		{name: "bad shape", raw: `42`, wantErr: true},
		{name: "negative time", raw: `{"type": "decode", "time": -1}`, wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec, err := parseAnimationSetting(json.RawMessage(tc.raw))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %+v", spec)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if spec.kind != tc.kind {
				t.Errorf("kind = %q, want %q", spec.kind, tc.kind)
			}
			if spec.path != tc.path {
				t.Errorf("path = %q, want %q", spec.path, tc.path)
			}
			if spec.fps != tc.fps {
				t.Errorf("fps = %d, want %d", spec.fps, tc.fps)
			}
			if spec.seconds != tc.seconds {
				t.Errorf("seconds = %v, want %v", spec.seconds, tc.seconds)
			}
		})
	}
}

func TestParseAnimationStringNumbers(t *testing.T) {
	spec, err := parseAnimationSetting(json.RawMessage(`{"type": "decode", "fps": "120", "time": "4"}`))
	if err != nil {
		t.Fatal(err)
	}
	if spec.kind != animationDecode || spec.fps != 120 || spec.seconds != 4 || !spec.hasTime {
		t.Errorf("got %+v", spec)
	}
}

func TestFastfetchAnimation(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		kind string
		fps  int
	}{
		{
			name: "top level",
			raw:  `{"logo": "small", "animation": "colorwave", "modules": ["os"]}`,
			kind: animationColorWave,
		},
		{
			name: "inside logo",
			raw:  `{"logo": {"type": "auto", "source": "/tmp/a.png", "animation": {"type": "decode", "fps": "120", "time": 4}}, "modules": ["os"]}`,
			kind: animationDecode,
			fps:  120,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := parseFastfetch([]byte(tc.raw))
			if err != nil {
				t.Fatal(err)
			}
			if out.Animation.kind != tc.kind {
				t.Errorf("kind = %q, want %q", out.Animation.kind, tc.kind)
			}
			if tc.fps != 0 && out.Animation.fps != tc.fps {
				t.Errorf("fps = %d, want %d", out.Animation.fps, tc.fps)
			}
		})
	}
}

func mustHome(t *testing.T) string {
	t.Helper()
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	return home
}

func TestGIFAnimationFrames(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "anim.gif")

	palette := color.Palette{color.Black, color.White}
	first := image.NewPaletted(image.Rect(0, 0, 4, 4), palette)
	second := image.NewPaletted(image.Rect(0, 0, 4, 4), palette)
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			if x < 2 {
				first.SetColorIndex(x, y, 1)
				second.SetColorIndex(x, y, 0)
			} else {
				first.SetColorIndex(x, y, 0)
				second.SetColorIndex(x, y, 1)
			}
		}
	}

	anim := &gif.GIF{
		Image: []*image.Paletted{first, second},
		Delay: []int{5, 7},
		Config: image.Config{
			ColorModel: palette,
			Width:      4,
			Height:     4,
		},
	}

	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := gif.EncodeAll(file, anim); err != nil {
		t.Fatal(err)
	}
	file.Close()

	frames, delays, err := gifFrames(path, 4, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != 2 {
		t.Fatalf("frames = %d, want 2", len(frames))
	}
	for i, frame := range frames {
		if len(frame) != 2 {
			t.Errorf("frame %d rows = %d, want 2", i, len(frame))
			continue
		}
		if got := visibleWidth(frame[0]); got != 4 {
			t.Errorf("frame %d width = %d, want 4", i, got)
		}
	}
	if delays[0] != 50*time.Millisecond || delays[1] != 70*time.Millisecond {
		t.Errorf("delays = %v, want 50ms and 70ms", delays)
	}

	mono, _, err := gifFrames(path, 4, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(mono) != 2 || visibleWidth(mono[0][0]) != 4 {
		t.Errorf("monochrome frames = %d", len(mono))
	}
}

func TestAnimationTogglesWrapping(t *testing.T) {
	old := os.Stdout
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = write

	restore := beginAnimation(true)
	restore()
	restore()

	write.Close()
	os.Stdout = old

	data, err := io.ReadAll(read)
	if err != nil {
		t.Fatal(err)
	}
	out := string(data)
	if !strings.Contains(out, "\x1b[?7l") {
		t.Errorf("wrapping was not turned off: %q", out)
	}
	if got := strings.Count(out, "\x1b[?7h"); got != 1 {
		t.Errorf("wrapping was restored %d times, want 1: %q", got, out)
	}
}

func TestWrapRowsKeepsWrappingAndColour(t *testing.T) {
	line := "\x1b[38;2;1;2;3m" + strings.Repeat("a", 6) + strings.Repeat("b", 6) + resetSGR
	rows := wrapRows([]string{line}, 4)
	if len(rows) != 3 {
		t.Fatalf("rows = %d, want 3", len(rows))
	}
	for i, row := range rows {
		if visibleWidth(row) > 4 {
			t.Errorf("row %d width = %d, want at most 4", i, visibleWidth(row))
		}
		if !strings.HasPrefix(row, "\x1b[38;2;1;2;3m") {
			t.Errorf("row %d lost its colour: %q", i, row)
		}
		if !strings.HasSuffix(row, resetSGR) {
			t.Errorf("row %d does not reset the colour: %q", i, row)
		}
	}
	want := strings.Repeat("a", 6) + strings.Repeat("b", 6)
	if got := stripANSI(strings.Join(rows, "")); got != want {
		t.Errorf("visible text = %q, want %q", got, want)
	}
}

func TestScrambleLinesRevealsEverything(t *testing.T) {
	lines := []string{"os    Arch Linux", "\x1b[1mhost\x1b[0m  framework"}
	scrambled := scrambleLines(lines, 0, 1)
	if len(scrambled) != len(lines) {
		t.Fatalf("rows = %d, want %d", len(scrambled), len(lines))
	}
	for i := range lines {
		if visibleWidth(scrambled[i]) != visibleWidth(lines[i]) {
			t.Errorf("row %d width changed: %d vs %d", i, visibleWidth(scrambled[i]), visibleWidth(lines[i]))
		}
		if stripANSI(scrambled[i]) == stripANSI(lines[i]) {
			t.Errorf("row %d was not scrambled", i)
		}
	}

	final := scrambleLines(lines, 1, 2)
	for i := range lines {
		if final[i] != lines[i] {
			t.Errorf("row %d = %q, want %q", i, final[i], lines[i])
		}
	}
}
