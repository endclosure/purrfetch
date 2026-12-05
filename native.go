package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	_ "image/png"
	"os"
	"strings"
)

func kittyCapable() bool {
	switch os.Getenv("PURRFETCH_LOGO_PROTOCOL") {
	case "halfblock":
		return false
	case "kitty":
		return true
	}

	if os.Getenv("KITTY_WINDOW_ID") != "" {
		return true
	}
	term := strings.ToLower(os.Getenv("TERM"))
	if strings.Contains(term, "kitty") || strings.Contains(term, "ghostty") {
		return true
	}
	return strings.EqualFold(os.Getenv("TERM_PROGRAM"), "ghostty")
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

	if cols <= 0 {
		cols = 32
	}
	if cols > 200 {
		cols = 200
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
