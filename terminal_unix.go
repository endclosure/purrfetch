//go:build linux || darwin

package main

import (
	"os"
	"syscall"
	"unsafe"
)

type winSize struct {
	rows   uint16
	cols   uint16
	xpixel uint16
	ypixel uint16
}

func terminalWidth() int {
	var size winSize
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		os.Stdout.Fd(),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&size)),
	)
	if errno != 0 {
		return 0
	}
	return int(size.cols)
}
