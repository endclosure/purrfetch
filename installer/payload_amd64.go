//go:build windows && amd64

package main

import _ "embed"

//go:embed payloads/purrfetch-amd64.exe
var payload []byte
