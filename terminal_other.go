//go:build !linux && !darwin && !windows

package main

func terminalWidth() int { return 0 }
