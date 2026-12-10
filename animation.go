package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/gif"
	"math"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
)

const (
	animationColorWave  = "colorwave"
	animationGIF        = "gif"
	animationDecode     = "decode"
	animationTypewriter = "typewriter"

	defaultAnimationFPS = 20
	defaultGIFWidth     = 32
)

var scrambleRunes = []rune("!<>-_\\/[]{}()=+*^?#%&@$")

type animationSpec struct {
	kind    string
	path    string
	fps     int
	seconds float64
	hasTime bool
}

func parseAnimationSetting(raw json.RawMessage) (animationSpec, error) {
	if len(raw) == 0 {
		return animationSpec{}, nil
	}

	var name string
	if json.Unmarshal(raw, &name) == nil {
		kind, ok := parseAnimationKind(name)
		if !ok {
			return animationSpec{}, fmt.Errorf("unknown animation %q (use colorwave, gif, decode or typewriter)", name)
		}
		if kind == animationGIF {
			return animationSpec{}, errors.New(`animation "gif" needs a "path" to a .gif file`)
		}
		return animationSpec{kind: kind}, nil
	}

	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return animationSpec{}, errors.New(`"animation" must be a name or an object with "type"`)
	}

	kindName := rawString(obj["type"])
	path := strings.TrimSpace(rawString(obj["path"]))
	if path == "" {
		path = strings.TrimSpace(rawString(obj["file"]))
	}
	if kindName == "" && path != "" {
		kindName = animationGIF
	}

	kind, ok := parseAnimationKind(kindName)
	if !ok {
		return animationSpec{}, fmt.Errorf("unknown animation %q (use colorwave, gif, decode or typewriter)", kindName)
	}

	spec := animationSpec{kind: kind, path: expandHome(path)}
	if fps, ok := looseInt(obj["fps"]); ok {
		spec.fps = fps
	}
	if seconds, ok := looseFloat(obj["time"]); ok {
		if seconds < 0 {
			return animationSpec{}, errors.New(`"time" must be zero or more seconds`)
		}
		spec.seconds = seconds
		spec.hasTime = true
	}
	if spec.kind == animationGIF && spec.path == "" {
		return animationSpec{}, errors.New(`animation "gif" needs a "path" to a .gif file`)
	}
	return spec, nil
}

func rawString(raw json.RawMessage) string {
	var s string
	if len(raw) == 0 || json.Unmarshal(raw, &s) != nil {
		return ""
	}
	return s
}

func looseInt(raw json.RawMessage) (int, bool) {
	value, ok := looseFloat(raw)
	if !ok {
		return 0, false
	}
	return int(value), true
}

func looseFloat(raw json.RawMessage) (float64, bool) {
	if len(raw) == 0 {
		return 0, false
	}
	var n float64
	if json.Unmarshal(raw, &n) == nil {
		return n, true
	}
	text := strings.TrimSpace(rawString(raw))
	if text == "" {
		return 0, false
	}
	if n, err := strconv.ParseFloat(text, 64); err == nil {
		return n, true
	}
	return 0, false
}

func parseAnimationKind(name string) (string, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	key = strings.NewReplacer(" ", "", "-", "", "_", "").Replace(key)

	switch key {
	case "", "none", "off":
		return "", true
	case "colorwave", "wave":
		return animationColorWave, true
	case "gif":
		return animationGIF, true
	case "decode", "decoding":
		return animationDecode, true
	case "typewriter", "typewritter":
		return animationTypewriter, true
	}
	return "", false
}

func (a animationSpec) duration(defaultSeconds float64) (time.Duration, bool) {
	if a.hasTime {
		if a.seconds <= 0 {
			return 0, true
		}
		return time.Duration(a.seconds * float64(time.Second)), false
	}
	return time.Duration(defaultSeconds * float64(time.Second)), false
}

func runAnimation(spec animationSpec, in info, logo []string, colors []rgb, useColor bool, separator string, palette bool, logoWidth int) (int, error) {
	switch spec.kind {
	case animationGIF:
		return playGIF(spec, in, logo, colors, useColor, separator, palette, logoWidth)
	case animationColorWave:
		return playColorWave(spec, in, logo, colors, useColor, separator, palette), nil
	case animationDecode:
		return playDecode(spec, in, logo, colors, useColor, separator, palette), nil
	case animationTypewriter:
		return playTypewriter(spec, in, logo, colors, useColor, separator, palette), nil
	}
	return 0, nil
}

type frameSink interface {
	draw([]string)
}

type textFrameWriter struct {
	col   int
	drawn int
}

func (w *textFrameWriter) draw(lines []string) {
	if w.drawn > 0 {
		fmt.Printf("\x1b[%dA", w.drawn)
	}
	for _, line := range lines {
		fmt.Printf("\x1b[%dG\x1b[K%s\x1b[0m\r\n", w.col, line)
	}
	w.drawn = len(lines)
}

type logoFrameWriter struct {
	logo   []string
	width  int
	writer frameWriter
}

func (w *logoFrameWriter) draw(right []string) {
	w.writer.draw(joinLogoRows(w.logo, w.width, right))
}

func joinLogoRows(logo []string, width int, right []string) []string {
	rows := len(logo)
	if len(right) > rows {
		rows = len(right)
	}

	blank := strings.Repeat(" ", width)
	out := make([]string, rows)
	for i := 0; i < rows; i++ {
		left := blank
		if i < len(logo) {
			left = padRight(logo[i], width)
		}
		if i < len(right) && right[i] != "" {
			out[i] = strings.TrimRight(left+"   "+right[i], " ")
			continue
		}
		out[i] = strings.TrimRight(left, " ")
	}
	return out
}

func animationWidth() int {
	if width := terminalWidth(); width > 0 {
		return width
	}
	return 80
}

func animationTextWidth(sink frameSink) int {
	width := animationWidth()
	switch w := sink.(type) {
	case *textFrameWriter:
		width -= w.col
	case *logoFrameWriter:
		width -= w.width + 3
	}
	if width < 20 {
		width = 20
	}
	return width
}

func wrapRows(rows []string, width int) []string {
	if width <= 0 {
		return rows
	}
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		if visibleWidth(row) <= width {
			out = append(out, row)
			continue
		}
		out = append(out, wrapRow(row, width)...)
	}
	return out
}

func wrapRow(row string, width int) []string {
	lines := make([]string, 0, 2)
	var (
		line   strings.Builder
		active strings.Builder
		column int
	)

	flush := func() {
		if active.Len() > 0 {
			line.WriteString(resetSGR)
		}
		lines = append(lines, line.String())
		line.Reset()
		line.WriteString(active.String())
		column = 0
	}

	for i := 0; i < len(row); {
		if row[i] == 0x1b && i+1 < len(row) && row[i+1] == '[' {
			j := i + 2
			for j < len(row) && !(row[j] >= '@' && row[j] <= '~') {
				j++
			}
			if j < len(row) {
				j++
			}
			seq := row[i:j]
			if strings.HasSuffix(seq, "m") {
				if seq == resetSGR || seq == "\x1b[m" {
					active.Reset()
				} else {
					active.WriteString(seq)
				}
			}
			line.WriteString(seq)
			i = j
			continue
		}

		r, size := utf8.DecodeRuneInString(row[i:])
		i += size
		if column >= width {
			flush()
		}
		line.WriteRune(r)
		column++
	}

	if line.Len() > 0 || len(lines) == 0 {
		if active.Len() > 0 {
			line.WriteString(resetSGR)
		}
		lines = append(lines, line.String())
	}
	return lines
}

func animateInfo(spec animationSpec, in info, useColor bool, separator string, palette bool, sink frameSink) {
	lines := wrapRows(infoLines(in, useColor, separator, palette), animationTextWidth(sink))

	fps := spec.fps
	if fps <= 0 {
		fps = 30
	}
	if fps > 120 {
		fps = 120
	}

	duration, forever := spec.duration(1.4)
	if duration < 300*time.Millisecond {
		duration = 300 * time.Millisecond
	}
	if forever {
		duration = 1400 * time.Millisecond
	}
	frames := int(duration.Seconds() * float64(fps))
	if frames < 8 {
		frames = 8
	}

	end := beginAnimation(true)
	defer end()

	for frame := 0; forever || frame < frames; frame++ {
		step := frame % frames
		progress := float64(step+1) / float64(frames)

		var shown []string
		switch spec.kind {
		case animationDecode:
			shown = scrambleLines(lines, progress, frame)
		default:
			shown = revealLines(lines, progress)
		}

		sink.draw(shown)
		time.Sleep(time.Second / time.Duration(fps))
	}
	sink.draw(lines)
}

func revealLines(lines []string, progress float64) []string {
	total := 0
	for _, line := range lines {
		total += visibleWidth(line)
	}

	revealed := int(progress * float64(total))
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = revealLine(line, &revealed)
	}
	return out
}

func revealLine(line string, revealed *int) string {
	var b strings.Builder
	b.Grow(len(line))
	truncated := false

	for i := 0; i < len(line); {
		if line[i] == 0x1b && i+1 < len(line) && line[i+1] == '[' {
			j := i + 2
			for j < len(line) && !(line[j] >= '@' && line[j] <= '~') {
				j++
			}
			if j < len(line) {
				j++
			}
			b.WriteString(line[i:j])
			i = j
			continue
		}

		r, size := utf8.DecodeRuneInString(line[i:])
		i += size
		if *revealed > 0 {
			b.WriteRune(r)
			*revealed--
			continue
		}
		truncated = true
	}

	if truncated {
		b.WriteString("\x1b[0m")
	}
	return b.String()
}

func clearRenderedBlock(rows int) {
	if rows <= 0 {
		return
	}
	fmt.Printf("\x1b[%dA", rows)
	for i := 0; i < rows; i++ {
		fmt.Print("\r\x1b[2K")
		if i < rows-1 {
			fmt.Print("\n")
		}
	}
	if rows > 1 {
		fmt.Printf("\x1b[%dA", rows-1)
	}
}

type frameWriter struct {
	drawn int
}

func (w *frameWriter) draw(rows []string) {
	if w.drawn > 0 {
		fmt.Printf("\x1b[%dA", w.drawn)
	}
	total := len(rows)
	if w.drawn > total {
		total = w.drawn
	}
	for i := 0; i < total; i++ {
		row := ""
		if i < len(rows) {
			row = rows[i]
		}
		fmt.Print("\r\x1b[2K")
		fmt.Print(row)
		fmt.Print("\n")
	}
	w.drawn = total
}

func beginAnimation(noWrap bool) func() {
	if noWrap {
		fmt.Print("\x1b[?25l\x1b[?7l")
	} else {
		fmt.Print("\x1b[?25l")
	}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	done := make(chan struct{})

	var once sync.Once
	restore := func() {
		once.Do(func() {
			if noWrap {
				fmt.Print("\x1b[?7h")
			}
			fmt.Print("\x1b[?25h")
			signal.Stop(signals)
			close(done)
		})
	}

	go func() {
		select {
		case <-signals:
			restore()
			fmt.Println()
			os.Exit(130)
		case <-done:
		}
	}()

	return restore
}

func playColorWave(spec animationSpec, in info, logo []string, colors []rgb, useColor bool, separator string, palette bool) int {
	fps := spec.fps
	if fps <= 0 {
		fps = defaultAnimationFPS
	}
	if fps > 120 {
		fps = 120
	}

	duration, forever := spec.duration(2.5)
	end := beginAnimation(true)
	defer end()

	limit := animationWidth()
	settled := wrapRows(fetchLines(in, logo, colors, useColor, separator, palette), limit)

	writer := &frameWriter{}
	start := time.Now()
	for frame := 0; ; frame++ {
		wave := math.Mod(float64(frame)/float64(fps)/2.5, 1)
		writer.draw(wrapRows(layoutLines(in, logo, colors, useColor, separator, palette, wave), limit))
		if !forever && time.Since(start) >= duration {
			break
		}
		time.Sleep(time.Second / time.Duration(fps))
	}
	writer.draw(settled)
	return writer.drawn
}

func playDecode(spec animationSpec, in info, logo []string, colors []rgb, useColor bool, separator string, palette bool) int {
	fps := spec.fps
	if fps <= 0 {
		fps = 30
	}
	if fps > 120 {
		fps = 120
	}

	duration, forever := spec.duration(1.4)
	if duration < 300*time.Millisecond {
		duration = 300 * time.Millisecond
	}
	if forever {
		duration = 1400 * time.Millisecond
	}
	frames := int(duration.Seconds() * float64(fps))
	if frames < 8 {
		frames = 8
	}

	lines := wrapRows(fetchLines(in, logo, colors, useColor, separator, palette), animationWidth())

	end := beginAnimation(true)
	defer end()

	writer := &frameWriter{}
	for frame := 0; frame < frames; frame++ {
		progress := float64(frame+1) / float64(frames)
		writer.draw(scrambleLines(lines, progress, frame))
		time.Sleep(time.Second / time.Duration(fps))
	}
	writer.draw(lines)
	return writer.drawn
}

func playTypewriter(spec animationSpec, in info, logo []string, colors []rgb, useColor bool, separator string, palette bool) int {
	lines := fetchLines(in, logo, colors, useColor, separator, palette)

	total := 0
	for _, line := range lines {
		total += utf8.RuneCountInString(line) + 1
	}
	if total == 0 {
		return 0
	}

	duration := 1200 * time.Millisecond
	if spec.hasTime && spec.seconds > 0 {
		duration = time.Duration(spec.seconds * float64(time.Second))
	}
	delay := duration / time.Duration(total)
	if delay < 100*time.Microsecond {
		delay = 100 * time.Microsecond
	}
	if delay > 25*time.Millisecond {
		delay = 25 * time.Millisecond
	}

	end := beginAnimation(false)
	defer end()

	for _, line := range lines {
		for _, r := range line {
			fmt.Print(string(r))
			time.Sleep(delay)
		}
		fmt.Print("\n")
	}
	return len(lines)
}

func playGIF(spec animationSpec, in info, logo []string, colors []rgb, useColor bool, separator string, palette bool, logoWidth int) (int, error) {
	width := logoWidth
	if width <= 0 {
		width = defaultGIFWidth
	}
	limit := animationWidth()

	frames, delays, err := gifFrames(spec.path, width, useColor)
	if err != nil {
		return 0, err
	}
	if len(frames) == 0 {
		return 0, fmt.Errorf("gif %s has no frames", spec.path)
	}

	right := infoLines(in, useColor, separator, palette)
	rows := len(right)
	for _, frame := range frames {
		if len(frame) > rows {
			rows = len(frame)
		}
	}

	block := make([][]string, len(frames))
	for i, frame := range frames {
		lines := make([]string, rows)
		for row := 0; row < rows; row++ {
			left := ""
			if row < len(frame) {
				left = padRight(frame[row], width)
			}
			text := ""
			if row < len(right) {
				text = right[row]
			}
			if text == "" {
				lines[row] = strings.TrimRight(left, " ")
				continue
			}
			lines[row] = strings.TrimRight(left+"   "+text, " ")
		}
		block[i] = wrapRows(lines, limit)
	}

	duration, forever := spec.duration(3)
	end := beginAnimation(true)
	defer end()

	writer := &frameWriter{}
	start := time.Now()
	for frame := 0; ; frame++ {
		index := frame % len(block)
		writer.draw(block[index])

		if !forever && time.Since(start) >= duration {
			break
		}

		wait := delays[index]
		if spec.fps > 0 {
			wait = time.Second / time.Duration(spec.fps)
		}
		if wait <= 0 {
			wait = 80 * time.Millisecond
		}
		if wait < 10*time.Millisecond {
			wait = 10 * time.Millisecond
		}
		time.Sleep(wait)
	}

	writer.draw(wrapRows(fetchLines(in, logo, colors, useColor, separator, palette), limit))
	return writer.drawn, nil
}

func scrambleLines(lines []string, progress float64, frame int) []string {
	total := 0
	for _, line := range lines {
		total += visibleWidth(line)
	}

	revealed := int(progress * float64(total))
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = scrambleLine(line, &revealed, frame*97+i)
	}
	return out
}

func scrambleLine(line string, revealed *int, seed int) string {
	var b strings.Builder
	b.Grow(len(line))

	for i := 0; i < len(line); {
		if line[i] == 0x1b && i+1 < len(line) && line[i+1] == '[' {
			j := i + 2
			for j < len(line) && !(line[j] >= '@' && line[j] <= '~') {
				j++
			}
			if j < len(line) {
				j++
			}
			b.WriteString(line[i:j])
			i = j
			continue
		}

		r, size := utf8.DecodeRuneInString(line[i:])
		i += size
		if *revealed > 0 {
			b.WriteRune(r)
			*revealed--
			continue
		}
		b.WriteRune(scrambleGlyph(seed + i))
	}
	return b.String()
}

func scrambleGlyph(seed int) rune {
	x := uint32(seed)*2654435761 + 0x9e3779b9
	x ^= x >> 15
	x *= 0x85ebca6b
	x ^= x >> 13
	return scrambleRunes[int(x)%len(scrambleRunes)]
}

func gifFrames(path string, width int, useColor bool) ([][]string, []time.Duration, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()

	anim, err := gif.DecodeAll(file)
	if err != nil {
		return nil, nil, fmt.Errorf("gif %s: %w", path, err)
	}
	if len(anim.Image) == 0 {
		return nil, nil, fmt.Errorf("gif %s has no frames", path)
	}
	if anim.Config.Width <= 0 || anim.Config.Height <= 0 {
		return nil, nil, fmt.Errorf("gif %s has no size", path)
	}

	canvas := image.NewRGBA(image.Rect(0, 0, anim.Config.Width, anim.Config.Height))
	frames := make([][]string, 0, len(anim.Image))
	delays := make([]time.Duration, 0, len(anim.Image))
	var previous *image.RGBA

	for i, frame := range anim.Image {
		if i > 0 {
			switch disposalAt(anim, i-1) {
			case gif.DisposalBackground:
				draw.Draw(canvas, anim.Image[i-1].Bounds(), image.Transparent, image.Point{}, draw.Src)
			case gif.DisposalPrevious:
				if previous != nil {
					copy(canvas.Pix, previous.Pix)
				}
			}
		}
		if disposalAt(anim, i) == gif.DisposalPrevious {
			previous = cloneRGBA(canvas)
		}

		draw.Draw(canvas, frame.Bounds(), frame, frame.Bounds().Min, draw.Over)
		frames = append(frames, halfblockLines(canvas, width, useColor))
		delays = append(delays, time.Duration(anim.Delay[i])*10*time.Millisecond)
	}
	return frames, delays, nil
}

func disposalAt(anim *gif.GIF, index int) byte {
	if index < 0 || index >= len(anim.Disposal) {
		return gif.DisposalNone
	}
	return anim.Disposal[index]
}

func cloneRGBA(src *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	copy(dst.Pix, src.Pix)
	return dst
}

func waveColor(c rgb, phase float64) rgb {
	h, s, v := rgbToHSV(c)
	h = math.Mod(h+phase*360, 360)
	return hsvToRGB(h, s, v)
}

func rgbToHSV(c rgb) (float64, float64, float64) {
	r := float64(c.r) / 255
	g := float64(c.g) / 255
	b := float64(c.b) / 255

	max := math.Max(r, math.Max(g, b))
	min := math.Min(r, math.Min(g, b))
	delta := max - min

	h := 0.0
	if delta > 0 {
		switch max {
		case r:
			h = math.Mod((g-b)/delta, 6)
		case g:
			h = (b-r)/delta + 2
		default:
			h = (r-g)/delta + 4
		}
		h *= 60
		if h < 0 {
			h += 360
		}
	}

	s := 0.0
	if max > 0 {
		s = delta / max
	}
	return h, s, max
}

func hsvToRGB(h, s, v float64) rgb {
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c

	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}

	channel := func(value float64) int {
		n := int(math.Round((value + m) * 255))
		if n < 0 {
			return 0
		}
		if n > 255 {
			return 255
		}
		return n
	}
	return rgb{channel(r), channel(g), channel(b)}
}
