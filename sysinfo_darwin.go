//go:build darwin

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

func gather(opts collectOptions) info {
	user, host := userHost()
	in := info{Title: user + "@" + host, User: user, Host: host}

	system := asyncValue(systemDarwin)

	in.add("OS", osNameDarwin())
	profile := <-system
	in.add("Host", hostModelDarwin(profile))
	in.add("Kernel", kernelDarwin())
	if d, ok := uptimeDarwin(); ok {
		in.add("Uptime", formatUptime(d))
	}
	if p, ok := packagesDarwin(); ok {
		in.add("Packages", p)
	}
	in.add("Shell", shellName())
	in.add("Theme", themeDarwin())
	in.add("Terminal", terminalDarwin())
	in.add("CPU", cpuDarwin(profile.chip))
	in.add("Resolution", profile.resolution)
	in.add("GPU", profile.gpus...)
	mem, ok := memoryDarwin()
	if ok {
		in.add("Memory", mem)
	}
	in.add("Swap", swapDarwin())
	for _, entry := range disksDarwin() {
		in.addArgs("Disk", entry.args, entry.value)
	}
	in.add("Local IP", localIP(opts.ipv6))
	in.add("Locale", locale())
	in.add("Battery", batteryDarwin())
	return in
}

func detectOSID() string {
	return "macos"
}

func windowManager() string {
	return "Quartz Compositor"
}

func gtkSetting(string) string {
	return ""
}

var (
	sysctlMu    sync.Mutex
	sysctlCache = map[string]string{}
)

func sysctl(name string) string {
	sysctlMu.Lock()
	value, ok := sysctlCache[name]
	sysctlMu.Unlock()
	if ok {
		return value
	}

	value = ""
	if out, err := exec.Command("sysctl", "-n", name).Output(); err == nil {
		value = strings.TrimSpace(string(out))
	}

	sysctlMu.Lock()
	sysctlCache[name] = value
	sysctlMu.Unlock()
	return value
}

func osNameDarwin() string {
	version := ""
	if out, err := exec.Command("sw_vers", "-productVersion").Output(); err == nil {
		version = strings.TrimSpace(string(out))
	}
	name := "macOS"
	if version != "" {
		name += " " + version
	}
	if arch := archName(); arch != "" {
		name += " " + arch
	}
	return name
}

func hostModelDarwin(profile systemProfile) string {
	if profile.machine != "" {
		return profile.machine
	}
	if profile.model != "" {
		return profile.model
	}
	if model := sysctl("hw.model"); model != "" {
		return model
	}
	if hostname, err := os.Hostname(); err == nil {
		return hostname
	}
	return ""
}

func kernelDarwin() string {
	if release := sysctl("kern.osrelease"); release != "" {
		return "Darwin " + release
	}
	return "Darwin"
}

func uptimeDarwin() (time.Duration, bool) {
	boot, ok := parseBoottime(sysctl("kern.boottime"))
	if !ok {
		return 0, false
	}
	elapsed := time.Since(boot)
	if elapsed < 0 {
		return 0, false
	}
	return elapsed, true
}

var brewRoots = []string{"/opt/homebrew", "/usr/local"}

func packagesDarwin() (string, bool) {
	count := 0
	for _, root := range brewRoots {
		count += countDirectories(filepath.Join(root, "Cellar"))
		count += countDirectories(filepath.Join(root, "Caskroom"))
	}
	if count == 0 {
		return "", false
	}
	return fmt.Sprintf("%d (brew)", count), true
}

func countDirectories(path string) int {
	entries, err := os.ReadDir(path)
	if err != nil {
		return 0
	}
	count := 0
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			count++
		}
	}
	return count
}

func themeDarwin() string {
	out, err := exec.Command("defaults", "read", "-g", "AppleInterfaceStyle").Output()
	if err == nil && strings.EqualFold(strings.TrimSpace(string(out)), "dark") {
		return "Dark"
	}
	return "Light"
}

var darwinTerminals = map[string]string{
	"apple_terminal": "Apple Terminal",
	"iterm.app":      "iTerm2",
	"wezterm":        "WezTerm",
	"vscode":         "VS Code",
	"hyper":          "Hyper",
	"tabby":          "Tabby",
	"ghostty":        "Ghostty",
}

func terminalDarwin() string {
	if program := strings.TrimSpace(os.Getenv("TERM_PROGRAM")); program != "" {
		if name, ok := darwinTerminals[strings.ToLower(program)]; ok {
			return name
		}
		return program
	}
	term := os.Getenv("TERM")
	if term == "" || term == "dumb" || term == "unknown" {
		return ""
	}
	return strings.TrimSuffix(strings.TrimSuffix(term, "-256color"), "-color")
}

func cpuDarwin(chip string) string {
	model := sysctl("machdep.cpu.brand_string")
	if model == "" {
		model = chip
	}
	if model == "" {
		model = sysctl("hw.model")
	}
	if model == "" {
		model = archName()
	}

	parts := []string{model}
	if cores, err := strconv.Atoi(sysctl("hw.logicalcpu")); err == nil && cores > 0 {
		parts = append(parts, fmt.Sprintf("(%d)", cores))
	}
	return strings.Join(parts, " ")
}

func memoryDarwin() (string, bool) {
	total, err := strconv.ParseUint(sysctl("hw.memsize"), 10, 64)
	if err != nil || total == 0 {
		return "", false
	}

	free := uint64(0)
	if out, err := exec.Command("vm_stat").Output(); err == nil {
		if pageSize, pages, ok := parseVMStat(string(out)); ok {
			free = pageSize * pages
			if free > total {
				free = total
			}
		}
	}

	used := total - free
	percent := int(float64(used)/float64(total)*100 + 0.5)
	return fmt.Sprintf("%s / %s (%d%%)", humanBytes(used), humanBytes(total), percent), true
}

func swapDarwin() string {
	out, err := exec.Command("sysctl", "-n", "vm.swapusage").Output()
	if err != nil {
		return ""
	}
	used, total, ok := parseSwapUsage(string(out))
	if !ok {
		return ""
	}
	percent := 0
	if total > 0 {
		percent = int(float64(used)/float64(total)*100 + 0.5)
	}
	return fmt.Sprintf("%s / %s (%d%%)", humanBytes(used), humanBytes(total), percent)
}

func disksDarwin() []diskEntry {
	var st syscall.Statfs_t
	if err := syscall.Statfs("/", &st); err != nil {
		return nil
	}
	blockSize := uint64(st.Bsize)
	total := st.Blocks * blockSize
	if total == 0 {
		return nil
	}
	used := total - st.Bfree*blockSize
	percent := int(float64(used)/float64(total)*100 + 0.5)
	return []diskEntry{{
		value: fmt.Sprintf("%s / %s (%d%%)", humanBytes(used), humanBytes(total), percent),
		args: []string{
			humanBytes(used),
			humanBytes(total),
			fmt.Sprintf("%d%%", percent),
			"", "", "", "", "", "", "/",
		},
	}}
}

func batteryDarwin() string {
	out, err := exec.Command("pmset", "-g", "batt").Output()
	if err != nil {
		return ""
	}
	percent, state, ok := parsePmsetBatt(string(out))
	if !ok {
		return ""
	}
	return fmt.Sprintf("%d%% [%s]", percent, state)
}

func systemDarwin() systemProfile {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "system_profiler", "-json", "SPHardwareDataType", "SPDisplaysDataType").Output()
	if err != nil {
		return systemProfile{}
	}
	return parseSystemJSON(out)
}
