//go:build windows

package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var installVersion = "1.10.2"

const (
	appName         = "purrfetch"
	aliasName       = "purr"
	mbYesNo         = 0x00000004
	mbIconError     = 0x00000010
	mbIconQuestion  = 0x00000020
	mbIconInfo      = 0x00000040
	mbSetForeground = 0x00010000
	idYes           = 6
	attachParent    = 0xFFFFFFFF
	createNoWindow  = 0x08000000
)

var (
	onConsole bool
	quiet     bool
)

func main() {
	uninstall := false
	assumeYes := false
	for _, arg := range os.Args[1:] {
		switch strings.ToLower(strings.TrimLeft(arg, `/-`)) {
		case "uninstall", "remove":
			uninstall = true
		case "s", "silent", "quiet", "q":
			quiet = true
		case "y", "yes":
			assumeYes = true
		case "h", "help", "?":
			usage()
			return
		}
	}

	setupConsole()
	if uninstall {
		runUninstall(assumeYes)
		return
	}
	runInstall()
}

func setupConsole() {
	r, _, _ := attachConsole.Call(uintptr(attachParent))
	if r == 0 {
		return
	}
	f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0)
	if err != nil {
		return
	}
	os.Stdout = f
	os.Stderr = f
	onConsole = true
}

func say(format string, a ...any) {
	if onConsole {
		fmt.Fprintf(os.Stdout, format+"\r\n", a...)
	}
}

func showBox(text, title string, flags uintptr) {
	t, err := syscall.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	c, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	messageBoxW.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), flags)
}

func finish(msg string) {
	if onConsole {
		fmt.Fprintln(os.Stdout, msg)
		return
	}
	if !quiet {
		showBox(msg, "purrfetch setup", mbIconInfo|mbSetForeground)
	}
}

func fail(format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	if onConsole {
		fmt.Fprintf(os.Stderr, "purrfetch setup: %s\r\n", msg)
	} else if !quiet {
		showBox("purrfetch setup: "+msg, "purrfetch setup", mbIconError|mbSetForeground)
	}
	os.Exit(1)
}

func confirm(text string) bool {
	if onConsole {
		fmt.Fprintf(os.Stdout, "%s [y/N] ", text)
		in, err := os.Open("CONIN$")
		if err != nil {
			return false
		}
		defer in.Close()
		line, err := bufio.NewReader(in).ReadString('\n')
		if err != nil && line == "" {
			return false
		}
		line = strings.ToLower(strings.TrimSpace(line))
		return line == "y" || line == "yes"
	}
	t, err := syscall.UTF16PtrFromString(text)
	if err != nil {
		return false
	}
	c, _ := syscall.UTF16PtrFromString("purrfetch setup")
	r, _, _ := messageBoxW.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), mbYesNo|mbIconQuestion|mbSetForeground)
	return r == idYes
}

func usage() {
	const text = `purrfetch setup %s

Installs purrfetch for the current user and adds it to PATH, so the
command works in Command Prompt and PowerShell. The same binary is also
installed as purr. A starter config file is created in
%%AppData%%\purrfetch\config.json.

Usage:
  install   purrfetch-setup.exe [options]
  uninstall uninstall.exe [options]

Options:
  /S, /silent   install or remove without prompts or messages
  /uninstall    remove purrfetch instead of installing
  /help         show this text
`
	msg := fmt.Sprintf(text, installVersion)
	if onConsole {
		fmt.Fprint(os.Stdout, msg)
		return
	}
	showBox(msg, "purrfetch setup", mbIconInfo|mbSetForeground)
}

func installDir() (string, error) {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		home := os.Getenv("USERPROFILE")
		if home == "" {
			return "", errors.New("LOCALAPPDATA and USERPROFILE are both unset")
		}
		base = filepath.Join(home, "AppData", "Local")
	}
	return filepath.Join(base, "Programs", appName), nil
}

const starterConfig = `{
  "logo": "auto",
  "color": true,
  "structure": "all"
}
`

func configDir() (string, error) {
	base := os.Getenv("APPDATA")
	if base == "" {
		home := os.Getenv("USERPROFILE")
		if home == "" {
			return "", errors.New("APPDATA and USERPROFILE are both unset")
		}
		base = filepath.Join(home, "AppData", "Roaming")
	}
	return filepath.Join(base, appName), nil
}

func writeStarterConfig() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return dir, err
	}
	path := filepath.Join(dir, "config.json")
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	return path, os.WriteFile(path, []byte(starterConfig), 0o644)
}

func runInstall() {
	if len(payload) < 1<<20 || payload[0] != 'M' || payload[1] != 'Z' {
		fail("this setup contains no program; download purrfetch-%s-windows-%s-setup.exe again", installVersion, runtime.GOARCH)
	}

	dir, err := installDir()
	if err != nil {
		fail("%v", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail("could not create %s: %v", dir, err)
	}

	exe := filepath.Join(dir, appName+".exe")
	if err := os.WriteFile(exe, payload, 0o755); err != nil {
		fail("could not write %s: %v", exe, err)
	}
	if err := os.WriteFile(filepath.Join(dir, aliasName+".exe"), payload, 0o755); err != nil {
		say("warning: could not write the %s alias: %v", aliasName, err)
	}

	uninstaller := filepath.Join(dir, "uninstall.exe")
	self, selfErr := os.Executable()
	if selfErr == nil && !samePath(self, uninstaller) {
		if data, err := os.ReadFile(self); err == nil {
			_ = os.WriteFile(uninstaller, data, 0o755)
		}
	}

	if err := addToPath(dir); err != nil {
		fail("purrfetch %s was copied to %s, but adding it to PATH failed: %v\r\n\r\nAdd that folder to your user PATH by hand.", installVersion, dir, err)
	}
	if err := writeUninstallEntry(dir, exe); err != nil {
		say("warning: could not create the uninstall entry: %v", err)
	}
	broadcastEnv()

	msg := fmt.Sprintf("purrfetch %s installed to\r\n%s\r\n\r\nIt is now on your user PATH, as both purrfetch and purr.\r\nOpen a new Command Prompt or PowerShell window, then run:\r\n\r\n    purrfetch", installVersion, dir)
	configFile, cfgErr := writeStarterConfig()
	if cfgErr != nil {
		msg += fmt.Sprintf("\r\n\r\nThe config file %s could not be written: %v", configFile, cfgErr)
	} else {
		msg += fmt.Sprintf("\r\n\r\nSettings live in\r\n%s\r\nEdit that file to change the logo, colours and modules.", configFile)
	}
	finish(msg)
}

func runUninstall(assumeYes bool) {
	dir, err := installDir()
	if err != nil {
		fail("%v", err)
	}
	if !assumeYes && !quiet && !confirm("Remove purrfetch and take it off your PATH?") {
		say("purrfetch was not removed.")
		return
	}

	if err := removeFromPath(dir); err != nil {
		say("warning: could not update PATH: %v", err)
	}
	deleteUninstallEntry()

	os.Remove(filepath.Join(dir, appName+".exe"))
	os.Remove(filepath.Join(dir, aliasName+".exe"))
	broadcastEnv()

	self, selfErr := os.Executable()
	inside := selfErr == nil && samePath(filepath.Dir(self), dir)
	if inside {
		scheduleDirRemoval(dir)
		finish("purrfetch was removed.")
		return
	}

	os.Remove(filepath.Join(dir, "uninstall.exe"))
	os.Remove(dir)
	finish("purrfetch was removed from " + dir + ".")
}

func scheduleDirRemoval(dir string) {
	shell := "cmd.exe"
	if root := os.Getenv("SystemRoot"); root != "" {
		shell = filepath.Join(root, "System32", "cmd.exe")
	}
	c := exec.Command(shell, "/C", `ping -n 3 127.0.0.1 >nul & rmdir /s /q "`+dir+`"`)
	c.Dir = os.TempDir()
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	_ = c.Start()
}
