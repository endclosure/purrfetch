package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/gif"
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
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("logo %s: %w", path, err)
	}

	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		return err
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

	payload := base64.StdEncoding.EncodeToString(data)
	fmt.Fprintf(os.Stdout, "\x1b]1337;File=inline=1;width=%d;height=auto;preserveAspectRatio=1:%s\x07", cols, payload)

	if rows := imageRows(bounds.Dx(), bounds.Dy(), cols); rows > 0 {
		fmt.Fprintf(os.Stdout, "\x1b[%dA", rows)
	}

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
