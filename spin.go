package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func runSpin(args []string) {
	defaults := loadSettings()

	var logoName, structure, importSpec string
	var noColor bool
	var fps int
	var seconds float64

	fs := flag.NewFlagSet("spin", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&logoName, "logo", defaults.Logo, "logo to spin: auto, cat, small, a distro name, or a file path")
	fs.StringVar(&logoName, "l", defaults.Logo, "shorthand for --logo")
	fs.StringVar(&structure, "structure", defaults.Structure, "modules to show")
	fs.StringVar(&structure, "s", defaults.Structure, "shorthand for --structure")
	fs.StringVar(&importSpec, "config", "", "import a config: fastfetch, neofetch, or a path to a config file")
	fs.BoolVar(&noColor, "no-color", !defaults.Color, "disable colors")
	fs.IntVar(&fps, "fps", 20, "frames per second")
	fs.Float64Var(&seconds, "time", 2.5, "seconds to spin (0 = until interrupted)")
	spinUsage := func() {
		fmt.Fprintln(os.Stderr, "Usage: purrfetch spin [options]\n\nOptions:")
		fs.SetOutput(os.Stderr)
		fs.PrintDefaults()
		fs.SetOutput(io.Discard)
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			spinUsage()
			return
		}
		fmt.Fprintf(os.Stderr, "purrfetch spin: %s\n", flagError(err))
		os.Exit(2)
	}

	explicit := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) { explicit[f.Name] = true })

	imported, _ := loadImport(importSpec)
	if imported.Logo != "" && !explicit["logo"] && !explicit["l"] {
		logoName = imported.Logo
	}
	if imported.Structure != "" && !explicit["structure"] && !explicit["s"] {
		structure = imported.Structure
	}

	if !explicit["logo"] && !explicit["l"] && (isImagePath(logoName) || strings.EqualFold(logoName, "none")) {
		logoName = "auto"
	}

	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		noColor = true
	}
	if fps < 1 {
		fps = 1
	}
	if fps > 120 {
		fps = 120
	}

	useColor := !noColor && consoleANSI

	in, layoutUsed := buildInfo(imported, structure, explicit["structure"] || explicit["s"])
	in.KeyColor = defaults.KeyColor
	separator := defaults.Separator
	if separator == "" {
		separator = imported.Separator
	}
	if separator == "" {
		separator = "  "
	}
	palette := defaults.Palette && !layoutUsed

	logo, err := loadLogo(logoName, 0, useColor)
	if err != nil {
		fatal(err)
	}
	if len(logo) == 0 {
		fatal(fmt.Errorf("spin needs a logo, not %q", logoName))
	}

	colors := logoColors(logoName)
	if !isTerminal(os.Stdout) || seconds < 0 {
		render(in, logo, colors, useColor, separator, palette)
		return
	}
	animate(in, logo, colors, useColor, fps, seconds, separator, palette)
}

func animate(in info, logo []string, colors []rgb, useColor bool, fps int, seconds float64, separator string, palette bool) {
	width := 0
	canvas := make([][]rune, len(logo))
	for i, line := range logo {
		runes := []rune(stripANSI(line))
		if len(runes) > width {
			width = len(runes)
		}
		canvas[i] = runes
	}
	for i := range canvas {
		if pad := width - len(canvas[i]); pad > 0 {
			canvas[i] = append(canvas[i], []rune(strings.Repeat(" ", pad))...)
		}
	}

	avail := animationWidth() - width - 3
	if avail < 20 {
		avail = 20
	}
	right := wrapRows(infoLines(in, useColor, separator, palette), avail)
	rows := len(canvas)
	if len(right) > rows {
		rows = len(right)
	}

	frames := 1
	if seconds > 0 {
		frames = int(seconds * float64(fps))
		if frames < 1 {
			frames = 1
		}
	}

	fmt.Print("\x1b[?25l\x1b[?7l")
	restore := func() { fmt.Print("\x1b[?7h\x1b[?25h") }
	defer restore()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-signals:
			restore()
			fmt.Println()
			os.Exit(130)
		case <-done:
		}
	}()

	for frame := 0; ; frame++ {
		angle := 0.0
		if seconds > 0 {
			angle = 4 * math.Pi * float64(frame) / float64(frames)
		} else {
			angle = 12 * math.Pi / 180 * float64(frame)
		}

		if frame > 0 {
			fmt.Printf("\x1b[%dA", rows)
		}
		drawFrame(canvas, width, right, rows, angle, useColor, colors)

		if seconds > 0 && frame >= frames {
			break
		}
		time.Sleep(time.Second / time.Duration(fps))
	}
}

func drawFrame(canvas [][]rune, width int, right []string, rows int, angle float64, useColor bool, colors []rgb) {
	cosine := math.Cos(angle)
	factor := math.Abs(cosine)
	if factor < 0.08 {
		factor = 0.08
	}
	flip := cosine < 0

	for i := 0; i < rows; i++ {
		left := strings.Repeat(" ", width)
		if i < len(canvas) {
			line := center(squash(canvas[i], factor, flip), width)
			if useColor {
				t := 0.0
				if len(canvas) > 1 {
					t = float64(i) / float64(len(canvas)-1)
				}
				line = colorize(logoColorAt(colors, t), line)
			}
			left = line
		}

		fmt.Print("\r\x1b[2K")
		if i < len(right) && right[i] != "" {
			fmt.Printf("%s   %s", left, right[i])
		} else {
			fmt.Print(strings.TrimRight(left, " "))
		}
		fmt.Print("\n")
	}
}

func squash(line []rune, factor float64, flip bool) string {
	width := int(math.Round(float64(len(line)) * factor))
	if width < 1 {
		width = 1
	}

	var b strings.Builder
	b.Grow(width)
	for x := 0; x < width; x++ {
		idx := int(float64(x) * float64(len(line)) / float64(width))
		if flip {
			idx = len(line) - 1 - idx
		}
		if idx >= 0 && idx < len(line) {
			b.WriteRune(line[idx])
		}
	}
	return b.String()
}

func center(s string, width int) string {
	n := len([]rune(s))
	if n >= width {
		return s
	}
	left := (width - n) / 2
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", width-n-left)
}
