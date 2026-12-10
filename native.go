package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/draw"
	"image/gif"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"
	"strings"
)

type imageProtocol int

const (
	protocolHalfblock imageProtocol = iota
	protocolKitty
	protocolITerm
)

func imageProtocolFor() imageProtocol {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("PURRFETCH_LOGO_PROTOCOL"))) {
	case "halfblock", "text", "ascii":
		return protocolHalfblock
	case "kitty":
		return protocolKitty
	case "iterm", "iterm2", "inline":
		return protocolITerm
	}

	term := strings.ToLower(os.Getenv("TERM"))
	program := strings.ToLower(os.Getenv("TERM_PROGRAM"))
	if os.Getenv("KITTY_WINDOW_ID") != "" ||
		strings.Contains(term, "kitty") ||
		strings.Contains(term, "ghostty") ||
		program == "ghostty" {
		return protocolKitty
	}

	switch program {
	case "iterm.app", "wezterm", "mintty", "tabby":
		return protocolITerm
	}
	return protocolHalfblock
}

func renderImage(in info, path string, cols int, useColor bool, separator string, palette bool, protocol imageProtocol) error {
	if cols <= 0 {
		cols = 32
	}
	if cols > 200 {
		cols = 200
	}

	switch protocol {
	case protocolKitty:
		return renderKitty(in, path, cols, useColor, separator, palette)
	case protocolITerm:
		return renderITerm(in, path, cols, useColor, separator, palette)
	}
	return fmt.Errorf("logo %s: no image protocol", path)
}

func renderKitty(in info, path string, cols int, useColor bool, separator string, palette bool) error {
	img, err := readImage(path)
	if err != nil {
		return err
	}

	printKittyImage(img, cols)
	printInfoColumns(in, cols, useColor, separator, palette)
	return nil
}

func renderImageOnly(path string, cols int, protocol imageProtocol) error {
	if cols <= 0 {
		cols = 32
	}
	if cols > 200 {
		cols = 200
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("logo %s: %w", path, err)
	}

	switch protocol {
	case protocolKitty:
		printKittyImage(img, cols)
	case protocolITerm:
		printITermImage(data, img.Bounds(), cols)
	default:
		return fmt.Errorf("logo %s: no image protocol", path)
	}
	return nil
}

func readImage(path string) (image.Image, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("logo %s: %w", path, err)
	}
	return img, nil
}

func printKittyImage(img image.Image, cols int) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		return
	}

	payload := base64.StdEncoding.EncodeToString(encoded.Bytes())
	first := true
	for len(payload) > 0 {
		size := 4096
		if size > len(payload) {
			size = len(payload)
		}
		chunk := payload[:size]
		payload = payload[size:]

		more := 0
		if len(payload) > 0 {
			more = 1
		}
		if first {
			fmt.Fprintf(os.Stdout, "\x1b_Ga=T,f=100,q=2,C=1,c=%d,m=%d;%s\x1b\\", cols, more, chunk)
			first = false
			continue
		}
		fmt.Fprintf(os.Stdout, "\x1b_Gm=%d;%s\x1b\\", more, chunk)
	}
}

func printInfoColumns(in info, cols int, useColor bool, separator string, palette bool) {
	for _, line := range infoLines(in, useColor, separator, palette) {
		fmt.Fprintf(os.Stdout, "\x1b[%dG%s\x1b[0m\r\n", cols+3, line)
	}
	printFooter(in, useColor)
}

func printFooter(in info, useColor bool) {
	for _, line := range in.Footer {
		if !useColor {
			line = stripANSI(line)
		}
		fmt.Fprintf(os.Stdout, "\x1b[1G%s\x1b[0m\r\n", line)
	}
}

func renderKittyAnimated(in info, path string, cols int, useColor bool, separator string, palette bool, spec animationSpec) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	anim, err := gif.DecodeAll(file)
	if err != nil {
		return fmt.Errorf("gif %s: %w", path, err)
	}
	if len(anim.Image) == 0 {
		return fmt.Errorf("gif %s has no frames", path)
	}

	frames := gifRGBAFrames(anim)
	if len(frames) == 0 {
		return fmt.Errorf("gif %s has no frames", path)
	}

	id := os.Getpid()
	if id <= 0 {
		id = 1
	}

	kittyImage(fmt.Sprintf("a=T,f=100,i=%d,q=2,C=1,c=%d", id, cols), frames[0])
	for i := 1; i < len(frames); i++ {
		kittyImage(fmt.Sprintf("a=f,f=100,i=%d,q=2,z=%d", id, gifGap(anim, i)), frames[i])
	}

	if gap := gifGap(anim, 0); gap > 0 {
		fmt.Printf("\x1b_Ga=a,i=%d,r=1,z=%d,q=2\x1b\\", id, gap)
	}

	plays := 1
	if total := gifDurationMS(anim); total > 0 && spec.hasTime && spec.seconds > 0 {
		plays = int(math.Ceil(spec.seconds * 1000 / float64(total)))
		if plays < 1 {
			plays = 1
		}
		plays++
	}
	fmt.Printf("\x1b_Ga=a,i=%d,s=3,v=%d,q=2\x1b\\", id, plays)

	for _, line := range infoLines(in, useColor, separator, palette) {
		fmt.Fprintf(os.Stdout, "\x1b[%dG%s\x1b[0m\r\n", cols+3, line)
	}
	for _, line := range in.Footer {
		if !useColor {
			line = stripANSI(line)
		}
		fmt.Fprintf(os.Stdout, "\x1b[1G%s\x1b[0m\r\n", line)
	}
	return nil
}

func kittyImage(header string, img image.Image) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		return
	}

	payload := base64.StdEncoding.EncodeToString(encoded.Bytes())
	first := true
	for len(payload) > 0 {
		size := 4096
		if size > len(payload) {
			size = len(payload)
		}
		chunk := payload[:size]
		payload = payload[size:]

		more := 0
		if len(payload) > 0 {
			more = 1
		}
		if first {
			fmt.Fprintf(os.Stdout, "\x1b_G%s,m=%d;%s\x1b\\", header, more, chunk)
			first = false
			continue
		}
		fmt.Fprintf(os.Stdout, "\x1b_Gm=%d;%s\x1b\\", more, chunk)
	}
}

func gifRGBAFrames(anim *gif.GIF) []*image.RGBA {
	if anim.Config.Width <= 0 || anim.Config.Height <= 0 {
		return nil
	}

	canvas := image.NewRGBA(image.Rect(0, 0, anim.Config.Width, anim.Config.Height))
	frames := make([]*image.RGBA, 0, len(anim.Image))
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
		frames = append(frames, cloneRGBA(canvas))
	}
	return frames
}

func gifGap(anim *gif.GIF, index int) int {
	if index < 0 || index >= len(anim.Delay) {
		return 0
	}
	return anim.Delay[index] * 10
}

func gifDurationMS(anim *gif.GIF) int {
	total := 0
	for i := range anim.Delay {
		total += gifGap(anim, i)
	}
	return total
}

func renderITerm(in info, path string, cols int, useColor bool, separator string, palette bool) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("logo %s: %w", path, err)
	}

	bounds := img.Bounds()
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		return fmt.Errorf("logo %s: empty image", path)
	}

	printITermImage(data, bounds, cols)
	printInfoColumns(in, cols, useColor, separator, palette)
	return nil
}

func printITermImage(data []byte, bounds image.Rectangle, cols int) {
	payload := base64.StdEncoding.EncodeToString(data)
	fmt.Fprintf(os.Stdout, "\x1b]1337;File=inline=1;width=%d;height=auto;preserveAspectRatio=1:%s\x07", cols, payload)

	if rows := imageRows(bounds.Dx(), bounds.Dy(), cols); rows > 0 {
		fmt.Fprintf(os.Stdout, "\x1b[%dA", rows)
	}
}

func imageRows(width, height, cols int) int {
	if width <= 0 || height <= 0 {
		return 0
	}
	rows := int(math.Ceil(float64(cols) * float64(height) / float64(width) / 2))
	if rows < 1 {
		rows = 1
	}
	return rows
}
