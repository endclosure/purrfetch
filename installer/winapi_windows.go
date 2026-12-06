//go:build windows

package main

import "syscall"

const (
	keyReadWrite    = 0x2001F
	regSZ           = 1
	regExpandSZ     = 2
	regDword        = 4
	hwndBroadcast   = 0xFFFF
	wmSettingChange = 0x001A
	smtAbortIfHung  = 0x0002
)

var (
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	regOpenKeyExW    = advapi32.NewProc("RegOpenKeyExW")
	regCreateKeyExW  = advapi32.NewProc("RegCreateKeyExW")
	regQueryValueExW = advapi32.NewProc("RegQueryValueExW")
	regSetValueExW   = advapi32.NewProc("RegSetValueExW")
	regDeleteKeyW    = advapi32.NewProc("RegDeleteKeyW")
	regCloseKey      = advapi32.NewProc("RegCloseKey")

	messageBoxW         = user32.NewProc("MessageBoxW")
	sendMessageTimeoutW = user32.NewProc("SendMessageTimeoutW")

	attachConsole = kernel32.NewProc("AttachConsole")
)
