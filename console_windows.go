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

var (
	kernel32       = syscall.NewLazyDLL("kernel32.dll")
	getStdHandle   = kernel32.NewProc("GetStdHandle")
	getConsoleMode = kernel32.NewProc("GetConsoleMode")
	setConsoleMode = kernel32.NewProc("SetConsoleMode")
)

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
