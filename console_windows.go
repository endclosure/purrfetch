//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

const (
	stdOutputHandle                 = ^uintptr(0) - 10
	stdErrorHandle                  = ^uintptr(0) - 11
	enableProcessedOutput           = 0x0001
	enableWrapAtEol                 = 0x0002
	enableVirtualTerminalProcessing = 0x0004
)

type consoleCoord struct{ x, y int16 }

type consoleRect struct {
	left, top, right, bottom int16
}

type consoleScreenBufferInfo struct {
	size              consoleCoord
	cursorPosition    consoleCoord
	attributes        uint16
	window            consoleRect
	maximumWindowSize consoleCoord
}

var (
	kernel32                   = syscall.NewLazyDLL("kernel32.dll")
	getStdHandle               = kernel32.NewProc("GetStdHandle")
	getConsoleMode             = kernel32.NewProc("GetConsoleMode")
	setConsoleMode             = kernel32.NewProc("SetConsoleMode")
	getConsoleScreenBufferInfo = kernel32.NewProc("GetConsoleScreenBufferInfo")
)

func terminalWidth() int {
	h, _, _ := getStdHandle.Call(stdOutputHandle)
	if h == 0 || h == ^uintptr(0) {
		return 0
	}
	var info consoleScreenBufferInfo
	if ok, _, _ := getConsoleScreenBufferInfo.Call(h, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return 0
	}
	width := int(info.window.right-info.window.left) + 1
	if width <= 0 {
		return 0
	}
	return width
}

var consoleANSI = enableConsoleANSI()

func enableConsoleANSI() bool {
	stdout := enableVT(stdOutputHandle)
	enableVT(stdErrorHandle)
	return stdout
}

func enableVT(handle uintptr) bool {
	h, _, _ := getStdHandle.Call(handle)
	if h == 0 || h == ^uintptr(0) {
		return true
	}

	var mode uint32
	if ok, _, _ := getConsoleMode.Call(h, uintptr(unsafe.Pointer(&mode))); ok == 0 {
		return true
	}

	mode |= enableProcessedOutput | enableWrapAtEol | enableVirtualTerminalProcessing
	ok, _, _ := setConsoleMode.Call(h, uintptr(mode))
	return ok != 0
}
