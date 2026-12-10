package main

import (
	"os"
	"path/filepath"
	"runtime"
)

func ensureAlias() {
	if runtime.GOOS == "windows" {
		return
	}
	target, err := executablePath()
	if err != nil || filepath.Base(target) != "purrfetch" {
		return
	}
	alias := filepath.Join(filepath.Dir(target), "purr")
	if _, err := os.Lstat(alias); err == nil {
		return
	}
	_ = os.Symlink("purrfetch", alias)
}
