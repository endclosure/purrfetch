//go:build windows && arm64

package main

import _ "embed"

//go:embed payloads/purrfetch-arm64.exe
var payload []byte
