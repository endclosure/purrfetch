//go:build !linux && !windows && !darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func gather(opts collectOptions) info {
	user, host := userHost()
	in := info{Title: user + "@" + host, User: user, Host: host}

	in.add("OS", osNameOther())
	in.add("Kernel", kernelOther())
	in.add("Shell", shellName())
	in.add("Terminal", terminalOther())
	in.add("CPU", fmt.Sprintf("%s (%d)", runtime.GOARCH, runtime.NumCPU()))
	return in
}

func osNameOther() string {
	switch runtime.GOOS {
	case "darwin":
		return "macOS"
	case "windows":
		return "Windows"
	}
	return runtime.GOOS
}

func kernelOther() string {
	out, err := exec.Command("uname", "-sr").Output()
	if err != nil {
		return runtime.GOOS
	}
	return strings.Join(strings.Fields(string(out)), " ")
}

func detectOSID() string {
	switch runtime.GOOS {
	case "darwin":
		return "macos"
	case "windows":
		return "windows"
	}
	return runtime.GOOS
}

func windowManager() string {
	return ""
}

func gtkSetting(string) string {
	return ""
}

func terminalOther() string {
	for _, key := range []string{"TERM_PROGRAM", "TERM"} {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" && value != "dumb" {
			return value
		}
	}
	return ""
}
