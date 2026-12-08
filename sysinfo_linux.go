//go:build linux

package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

func gather(opts collectOptions) info {
	user, host := userHost()
	in := info{Title: user + "@" + host, User: user, Host: host}

	gpuList := asyncValue(gpus)

	in.add("OS", osName())
	in.add("Host", hostModel(opts.hostname))
	in.add("Board", boardModel())
	in.add("BIOS", biosInfo())
	in.add("Kernel", kernelVersion())
	if d, ok := uptime(); ok {
		in.add("Uptime", formatUptime(d))
	}
	in.add("Processes", processes())
	in.add("Load Avg", loadAverage())
	if p, ok := packages(); ok {
		in.add("Packages", p)
	}
	in.add("Shell", shellName())
	in.add("Resolution", resolution())
	de := desktop()
	wm := windowManager()
	if de == wm {
		de = ""
	}
	in.add("DE", de)
	if wm != "" {
		in.add("WM", wmDisplay(wm))
	}

	theme := asyncValue(themeValue)
	icons := asyncValue(func() string { return gtkSetting("icon-theme") })
	font := asyncValue(func() string { return gtkSetting("font-name") })
	users := asyncValue(loggedInUsers)

	in.add("Theme", <-theme)
	in.add("Icons", <-icons)
	in.add("Font", <-font)
	in.add("Terminal", terminal())
	in.add("CPU", cpuModel())
	in.add("CPU Temp", cpuTemp())
	in.add("GPU", (<-gpuList)...)
	in.add("Sound", soundCard())
	mem := meminfo()
	in.add("Memory", memory(mem))
	in.add("Swap", swap(mem))
	for _, entry := range disks() {
		in.addArgs("Disk", entry.args, entry.value)
	}
	in.add("Local IP", localIP(opts.ipv6))
	in.add("Locale", locale())
	in.add("Battery", battery())
	in.add("Users", <-users)
	return in
}

type osRelease struct {
	ID      string
	Name    string
	Pretty  string
	Version string
	Like    []string
}

var (
	osReleaseOnce sync.Once
	osReleaseData osRelease
)

func readOSRelease() osRelease {
	osReleaseOnce.Do(func() {
		osReleaseData = parseOSRelease(readFile("/etc/os-release"))
	})
	return osReleaseData
}

func parseOSRelease(data string) osRelease {
	var rel osRelease
	for _, line := range splitLines(data) {
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		value = strings.Trim(value, `"'`)
		switch key {
		case "ID":
			rel.ID = strings.ToLower(value)
		case "NAME":
			rel.Name = value
		case "PRETTY_NAME":
			rel.Pretty = value
		case "VERSION_ID":
			rel.Version = value
		case "ID_LIKE":
			rel.Like = strings.Fields(strings.ToLower(value))
		}
	}
	return rel
}

func osName() string {
	rel := readOSRelease()
	name := "Linux"
	if rel.Pretty != "" {
		name = rel.Pretty
	} else if rel.Name != "" {
		name = strings.TrimSpace(rel.Name + " " + rel.Version)
	}
	if arch := archName(); arch != "" && !strings.HasSuffix(name, arch) {
		name += " " + arch
	}
	return name
}

func detectOSID() string {
	return detectOSIDFrom(readOSRelease())
}

func detectOSIDFrom(rel osRelease) string {
	ids := make([]string, 0, 1+len(rel.Like))
	ids = append(ids, rel.ID)
	ids = append(ids, rel.Like...)

	for _, id := range ids {
		if id == "" {
			continue
		}
		if canonical, ok := logoAliases[id]; ok {
			return canonical
		}
		if _, ok := distroLogos[id]; ok {
			return id
		}
	}
	return ""
}

func hostModel(useHostname bool) string {
	name := cleanDMI(readFile("/sys/devices/virtual/dmi/id/product_name"))
	if name == "" {
		if hostname := firstLine(readFile("/etc/hostname")); hostname != "" {
			return hostname
		}
		if hostname, err := os.Hostname(); err == nil {
			return hostname
		}
		return ""
	}
	version := cleanDMI(readFile("/sys/devices/virtual/dmi/id/product_version"))
	if version != "" && !strings.Contains(name, version) {
		name += " " + version
	}
	return name
}

func kernelVersion() string {
	release := readFile("/proc/sys/kernel/osrelease")
	if release == "" {
		return ""
	}
	return "Linux " + release
}

func uptime() (time.Duration, bool) {
	fields := strings.Fields(readFile("/proc/uptime"))
	if len(fields) == 0 {
		return 0, false
	}
	seconds, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || seconds < 0 {
		return 0, false
	}
	return time.Duration(seconds * float64(time.Second)), true
}

func packages() (string, bool) {
	var parts []string
	if n := flatpakPackages(); n > 0 {
		parts = append(parts, fmt.Sprintf("%d (flatpak)", n))
	}
	if n := countPrefixedLines("/var/lib/dpkg/status", "Package:"); n > 0 {
		parts = append(parts, fmt.Sprintf("%d (dpkg)", n))
	}
	if n := pacmanPackages(); n > 0 {
		parts = append(parts, fmt.Sprintf("%d (pacman)", n))
	}
	if n := countPrefixedLines("/lib/apk/db/installed", "P:"); n > 0 {
		parts = append(parts, fmt.Sprintf("%d (apk)", n))
	}
	if len(parts) == 0 {
		if out, err := exec.Command("rpm", "-qa").Output(); err == nil {
			if lines := splitLines(strings.TrimSpace(string(out))); len(lines) > 0 && lines[0] != "" {
				parts = append(parts, fmt.Sprintf("%d (rpm)", len(lines)))
			}
		}
	}
	if len(parts) == 0 {
		return "", false
	}
	return strings.Join(parts, ", "), true
}

func pacmanPackages() int {
	entries, err := os.ReadDir("/var/lib/pacman/local")
	if err != nil {
		return 0
	}
	count := 0
	for _, entry := range entries {
		if entry.IsDir() {
			count++
		}
	}
	return count
}

func flatpakPackages() int {
	out, err := exec.Command("flatpak", "list", "--columns=ref").Output()
	if err != nil {
		return 0
	}
	count := 0
	for _, line := range splitLines(string(out)) {
		line = strings.TrimSpace(line)
		if line == "" || strings.Contains(line, ".Locale/") {
			continue
		}
		count++
	}
	return count
}

func countPrefixedLines(path, prefix string) int {
	file, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer file.Close()

	want := []byte(prefix)
	count := 0
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		if bytes.HasPrefix(scanner.Bytes(), want) {
			count++
		}
	}
	return count
}

func resolution() string {
	modes, _ := filepath.Glob("/sys/class/drm/card*-*/modes")
	sort.Strings(modes)
	for _, modesPath := range modes {
		dir := filepath.Dir(modesPath)
		if status := readFile(filepath.Join(dir, "status")); status != "" && status != "connected" {
			continue
		}
		if mode := firstLine(readFile(modesPath)); mode != "" {
			return mode
		}
	}
	return ""
}

func desktop() string {
	for _, key := range []string{"XDG_CURRENT_DESKTOP", "DESKTOP_SESSION", "GDMSESSION"} {
		if value := os.Getenv(key); value != "" {
			return normalizeDesktop(value)
		}
	}
	return ""
}

func normalizeDesktop(value string) string {
	if parts := strings.FieldsFunc(value, func(r rune) bool { return r == ':' || r == ';' }); len(parts) > 0 {
		value = parts[0]
	}
	lower := strings.ToLower(value)
	switch {
	case lower == "gnome" || lower == "ubuntu" || lower == "pop" || strings.HasPrefix(lower, "gnome-"):
		return "GNOME"
	case strings.HasPrefix(lower, "plasma") || lower == "kde":
		return "KDE Plasma"
	case strings.HasPrefix(lower, "xfce"):
		return "Xfce"
	case lower == "cinnamon":
		return "Cinnamon"
	case lower == "mate":
		return "MATE"
	case lower == "lxde":
		return "LXDE"
	case lower == "lxqt":
		return "LXQt"
	case lower == "budgie":
		return "Budgie"
	}
	return value
}

var wmProcesses = map[string]string{
	"mutter":       "Mutter",
	"kwin_x11":     "KWin",
	"kwin_wayland": "KWin",
	"i3":           "i3",
	"sway":         "Sway",
	"openbox":      "Openbox",
	"xfwm4":        "Xfwm4",
	"bspwm":        "bspwm",
	"dwm":          "dwm",
	"awesome":      "Awesome",
	"qtile":        "Qtile",
	"herbstluftwm": "herbstluftwm",
	"fluxbox":      "Fluxbox",
	"icewm":        "IceWM",
	"xmonad":       "xmonad",
	"hyprland":     "Hyprland",
	"river":        "River",
	"wayfire":      "Wayfire",
	"labwc":        "labwc",
	"marco":        "Marco",
	"metacity":     "Metacity",
}

var (
	wmOnce  sync.Once
	wmValue string
)

func windowManager() string {
	wmOnce.Do(func() { wmValue = detectWindowManager() })
	return wmValue
}

func detectWindowManager() string {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return ""
	}
	found := make(map[string]bool)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if _, err := strconv.Atoi(entry.Name()); err != nil {
			continue
		}
		comm := strings.ToLower(readFile(filepath.Join("/proc", entry.Name(), "comm")))
		if name, ok := wmProcesses[comm]; ok {
			found[name] = true
		}
	}
	if len(found) == 0 {
		return ""
	}
	names := make([]string, 0, len(found))
	for name := range found {
		names = append(names, name)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

var terminalNames = map[string]string{
	"vscode":         "VS Code",
	"apple_terminal": "Apple Terminal",
	"iterm.app":      "iTerm2",
	"hyper":          "Hyper",
	"wezterm":        "WezTerm",
	"tabby":          "Tabby",
}

func terminal() string {
	if program := os.Getenv("TERM_PROGRAM"); program != "" {
		if name, ok := terminalNames[strings.ToLower(program)]; ok {
			return name
		}
		return program
	}
	term := os.Getenv("TERM")
	switch term {
	case "", "dumb", "unknown":
		return ""
	case "xterm-kitty":
		return kittyTerminal()
	}
	term = strings.TrimSuffix(term, "-256color")
	term = strings.TrimSuffix(term, "-color")
	return term
}

func wmDisplay(wm string) string {
	if !strings.EqualFold(wm, "Hyprland") {
		return wm
	}
	out, err := exec.Command("hyprctl", "version").Output()
	if err != nil {
		return wm + " (Wayland)"
	}
	fields := strings.Fields(firstLine(string(out)))
	if len(fields) >= 2 {
		return "Hyprland " + fields[1] + " (Wayland)"
	}
	return wm + " (Wayland)"
}

func kittyTerminal() string {
	out, err := exec.Command("kitty", "--version").Output()
	if err != nil {
		return "kitty"
	}
	fields := strings.Fields(firstLine(string(out)))
	if len(fields) >= 2 {
		return "kitty " + fields[1]
	}
	return "kitty"
}

func cpuModel() string {
	model := ""
	cores := 0
	for _, line := range splitLines(readFile("/proc/cpuinfo")) {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "processor" {
			cores++
		}
		if model == "" {
			switch key {
			case "model name", "Model", "Hardware", "cpu model":
				model = value
			}
		}
	}
	model = clockSuffix.ReplaceAllString(model, "")
	if model == "" {
		model = archName()
	}

	parts := []string{model}
	if cores > 0 {
		parts = append(parts, fmt.Sprintf("(%d)", cores))
	}
	if freq := maxFreq(); freq != "" {
		parts = append(parts, "@ "+freq)
	}
	return strings.Join(parts, " ")
}

func maxFreq() string {
	raw := readFile("/sys/devices/system/cpu/cpu0/cpufreq/cpuinfo_max_freq")
	if raw == "" {
		return ""
	}
	khz, err := strconv.ParseFloat(raw, 64)
	if err != nil || khz <= 0 {
		return ""
	}
	return fmt.Sprintf("%.2f GHz", khz/1e6)
}

var (
	revision    = regexp.MustCompile(`\s*\(rev [0-9a-fA-F]+\)`)
	clockSuffix = regexp.MustCompile(`\s*@\s*[0-9.]+\s*GHz\s*$`)
)

type graphicsCard struct {
	address string
	vendor  string
	driver  string
}

var pciVendors = map[string]string{
	"0x10de": "NVIDIA",
	"0x1002": "AMD",
	"0x8086": "Intel",
	"0x13b5": "ARM",
	"0x106b": "Apple",
	"0x1414": "Microsoft",
	"0x15ad": "VMware",
	"0x1af4": "Red Hat",
	"0x1234": "QEMU",
}

func gpus() []string {
	if names := nvidiaGPUModels(); len(names) > 0 {
		return names
	}

	cards := drmCards()
	names := lspciGPUNames()
	used := make(map[string]bool, len(cards))

	var result []string
	for _, card := range cards {
		name := names[card.address]
		if name == "" {
			name = card.model()
		}
		used[card.address] = true
		result = appendUnique(result, card.annotate(name))
	}
	for address, name := range names {
		if address == "" || used[address] {
			continue
		}
		result = appendUnique(result, name)
	}
	return result
}

func appendUnique(list []string, value string) []string {
	value = strings.Join(strings.Fields(value), " ")
	if value == "" {
		return list
	}
	for _, have := range list {
		if have == value {
			return list
		}
	}
	return append(list, value)
}

func nvidiaGPUModels() []string {
	out, err := exec.Command("nvidia-smi", "--query-gpu=name,memory.total", "--format=csv,noheader,nounits").Output()
	if err != nil {
		return nil
	}

	var models []string
	for _, line := range splitLines(string(out)) {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		name, memory, _ := strings.Cut(line, ",")
		name = strings.Join(strings.Fields(name), " ")
		if name == "" {
			continue
		}
		if mib, err := strconv.ParseUint(strings.TrimSpace(memory), 10, 64); err == nil && mib > 0 {
			name += fmt.Sprintf(" (%s)", humanBytes(mib<<20))
		}
		models = appendUnique(models, name+" [Discrete]")
	}
	return models
}

func drmCards() []graphicsCard {
	paths, _ := filepath.Glob("/sys/class/drm/card[0-9]*")
	sort.Strings(paths)

	var cards []graphicsCard
	for _, path := range paths {
		device := filepath.Join(path, "device")
		if info, err := os.Stat(device); err != nil || !info.IsDir() {
			continue
		}

		card := graphicsCard{
			address: pciAddress(device),
			vendor:  strings.TrimSpace(readFile(filepath.Join(device, "vendor"))),
		}
		for _, line := range splitLines(readFile(filepath.Join(device, "uevent"))) {
			if value, ok := strings.CutPrefix(line, "DRIVER="); ok {
				card.driver = strings.TrimSpace(value)
			}
		}
		cards = append(cards, card)
	}
	return cards
}

func pciAddress(device string) string {
	resolved, err := filepath.EvalSymlinks(device)
	if err != nil {
		resolved = device
	}
	address := filepath.Base(resolved)
	return strings.TrimPrefix(address, "0000:")
}

func (c graphicsCard) model() string {
	vendor, ok := pciVendors[c.vendor]
	if !ok {
		vendor = c.vendor
	}
	if vendor == "" {
		return ""
	}
	if c.driver != "" {
		return vendor + " Graphics (" + c.driver + ")"
	}
	return vendor + " Graphics"
}

func (c graphicsCard) tag() string {
	switch c.driver {
	case "nvidia", "nvidia-drm", "nouveau", "nvidiafb":
		return "Discrete"
	case "i915", "xe", "virtio_gpu", "vmwgfx", "simpledrm", "vboxvideo":
		return "Integrated"
	}
	return ""
}

func (c graphicsCard) annotate(name string) string {
	if name == "" {
		return ""
	}
	if tag := c.tag(); tag != "" && !strings.Contains(name, "["+tag+"]") {
		return name + " [" + tag + "]"
	}
	return name
}

func lspciGPUNames() map[string]string {
	out, err := exec.Command("lspci").Output()
	if err != nil {
		return nil
	}

	names := make(map[string]string)
	for _, line := range splitLines(string(out)) {
		lower := strings.ToLower(line)
		if !strings.Contains(lower, "vga compatible controller") &&
			!strings.Contains(lower, "3d controller") &&
			!strings.Contains(lower, "display controller") {
			continue
		}
		address := ""
		if field, rest, ok := strings.Cut(strings.TrimSpace(line), " "); ok {
			address = strings.TrimPrefix(field, "0000:")
			line = rest
		} else {
			line = field
		}
		if i := strings.Index(line, ": "); i >= 0 {
			line = line[i+2:]
		}
		line = revision.ReplaceAllString(line, "")
		line = strings.TrimSpace(line)
		line = strings.ReplaceAll(line, " Corporation", "")
		line = strings.ReplaceAll(line, " Inc.", "")
		line = strings.ReplaceAll(line, " [AMD/ATI]", "")
		if line == "" {
			continue
		}
		names[address] = line
	}
	return names
}

func boardModel() string {
	return joinDMI(
		cleanDMI(readFile("/sys/devices/virtual/dmi/id/board_vendor")),
		cleanDMI(readFile("/sys/devices/virtual/dmi/id/board_name")),
		cleanDMI(readFile("/sys/devices/virtual/dmi/id/board_version")),
	)
}

func biosInfo() string {
	version := cleanDMI(readFile("/sys/devices/virtual/dmi/id/bios_version"))
	if version == "" {
		return ""
	}
	if date := cleanDMI(readFile("/sys/devices/virtual/dmi/id/bios_date")); date != "" {
		return version + " (" + date + ")"
	}
	return version
}

func processes() string {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return ""
	}
	count := 0
	for _, entry := range entries {
		if _, err := strconv.Atoi(entry.Name()); err == nil {
			count++
		}
	}
	if count == 0 {
		return ""
	}
	return strconv.Itoa(count)
}

func loadAverage() string {
	fields := strings.Fields(readFile("/proc/loadavg"))
	if len(fields) < 3 {
		return ""
	}
	return fmt.Sprintf("%s, %s, %s", fields[0], fields[1], fields[2])
}

func cpuTemp() string {
	if celsius, ok := hwmonCPUTemp(); ok {
		return fmt.Sprintf("%.1f °C", celsius)
	}
	if celsius, ok := thermalZoneTemp(); ok {
		return fmt.Sprintf("%.1f °C", celsius)
	}
	return ""
}

func hwmonCPUTemp() (float64, bool) {
	paths, _ := filepath.Glob("/sys/class/hwmon/hwmon*/temp*_input")
	sort.Strings(paths)

	best := 0.0
	for _, path := range paths {
		label := strings.ToLower(readFile(strings.TrimSuffix(path, "_input") + "_label"))
		if label != "" && !strings.Contains(label, "cpu") && !strings.Contains(label, "package") &&
			!strings.Contains(label, "tctl") && !strings.Contains(label, "tdie") && !strings.Contains(label, "core") {
			continue
		}
		milli, err := strconv.ParseFloat(readFile(path), 64)
		if err != nil || milli <= 0 {
			continue
		}
		if celsius := milli / 1000; celsius > best && celsius < 150 {
			best = celsius
		}
	}
	return best, best > 0
}

func thermalZoneTemp() (float64, bool) {
	paths, _ := filepath.Glob("/sys/class/thermal/thermal_zone*/temp")
	sort.Strings(paths)

	best := 0.0
	for _, path := range paths {
		kind := strings.ToLower(readFile(filepath.Join(filepath.Dir(path), "type")))
		if kind != "" && !strings.Contains(kind, "cpu") && !strings.Contains(kind, "x86_pkg_temp") &&
			!strings.Contains(kind, "soc") && !strings.Contains(kind, "core") {
			continue
		}
		milli, err := strconv.ParseFloat(readFile(path), 64)
		if err != nil || milli <= 0 {
			continue
		}
		if celsius := milli / 1000; celsius > best && celsius < 150 {
			best = celsius
		}
	}
	return best, best > 0
}

func soundCard() string {
	for _, line := range splitLines(readFile("/proc/asound/cards")) {
		i := strings.Index(line, "]:")
		if i < 0 {
			continue
		}
		name := strings.TrimSpace(line[i+2:])
		if name == "" {
			continue
		}
		if _, driver, ok := strings.Cut(name, " - "); ok {
			name = strings.TrimSpace(driver)
		}
		return name
	}
	return ""
}

func meminfo() map[string]uint64 {
	values := make(map[string]uint64)
	for _, line := range splitLines(readFile("/proc/meminfo")) {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields := strings.Fields(value)
		if len(fields) == 0 {
			continue
		}
		if kb, err := strconv.ParseUint(fields[0], 10, 64); err == nil {
			values[key] = kb * 1024
		}
	}
	return values
}

func memory(mem map[string]uint64) string {
	total := mem["MemTotal"]
	if total == 0 {
		return ""
	}
	used := total
	switch {
	case mem["MemAvailable"] > 0:
		used = total - mem["MemAvailable"]
	case mem["MemFree"] > 0:
		used = total - mem["MemFree"]
	}
	percent := 0
	if total > 0 {
		percent = int(math.Round(float64(used) / float64(total) * 100))
	}
	return fmt.Sprintf("%s / %s (%d%%)", humanBytes(used), humanBytes(total), percent)
}

func swap(mem map[string]uint64) string {
	total := mem["SwapTotal"]
	if total == 0 {
		return ""
	}
	used := total - mem["SwapFree"]
	percent := 0
	if total > 0 {
		percent = int(math.Round(float64(used) / float64(total) * 100))
	}
	return fmt.Sprintf("%s / %s (%d%%)", humanBytes(used), humanBytes(total), percent)
}

var physicalFS = map[string]bool{
	"ext2": true, "ext3": true, "ext4": true, "xfs": true, "btrfs": true,
	"f2fs": true, "vfat": true, "ntfs": true, "ntfs3": true, "zfs": true,
}

func disks() []diskEntry {
	seen := make(map[string]bool)
	var entries []diskEntry
	for _, line := range splitLines(readFile("/proc/self/mounts")) {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		device, mount, fsType := fields[0], unescapeMount(fields[1]), fields[2]
		if !physicalFS[fsType] || seen[device] {
			continue
		}

		var st syscall.Statfs_t
		if err := syscall.Statfs(mount, &st); err != nil {
			continue
		}
		blockSize := uint64(st.Bsize)
		total := st.Blocks * blockSize
		if total < 1<<30 {
			continue
		}
		used := total - st.Bfree*blockSize
		percent := int(math.Round(float64(used) / float64(total) * 100))

		seen[device] = true
		entries = append(entries, diskEntry{
			value: fmt.Sprintf("%s / %s (%d%%)", humanBytes(used), humanBytes(total), percent),
			args: []string{
				humanBytes(used),
				humanBytes(total),
				fmt.Sprintf("%d%%", percent),
				"", "", "", "", "",
				fsType,
				mount,
			},
		})
	}
	return entries
}

var mountEscaper = strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)

func unescapeMount(path string) string {
	if strings.IndexByte(path, '\\') < 0 {
		return path
	}
	return mountEscaper.Replace(path)
}

var (
	gtkMu    sync.Mutex
	gtkCache = map[string]string{}
)

func gtkSetting(key string) string {
	gtkMu.Lock()
	value, ok := gtkCache[key]
	gtkMu.Unlock()
	if ok {
		return value
	}

	value = ""
	if out, err := exec.Command("gsettings", "get", "org.gnome.desktop.interface", key).Output(); err == nil {
		value = strings.Trim(strings.TrimSpace(string(out)), "'")
	}

	gtkMu.Lock()
	gtkCache[key] = value
	gtkMu.Unlock()
	return value
}

func loggedInUsers() string {
	type session struct {
		user string
		when time.Time
	}

	var sessions []session
	if data, err := os.ReadFile("/var/run/utmp"); err == nil {
		for offset := 0; offset+384 <= len(data); offset += 384 {
			record := data[offset : offset+384]
			if binary.LittleEndian.Uint16(record[0:2]) != 7 {
				continue
			}
			user := cstring(record[44:76])
			if user == "" {
				continue
			}
			seconds := int64(int32(binary.LittleEndian.Uint32(record[340:344])))
			sessions = append(sessions, session{user: user, when: time.Unix(seconds, 0)})
		}
	}

	if len(sessions) == 0 {
		out, err := exec.Command("who").Output()
		if err != nil {
			return ""
		}
		for _, line := range splitLines(string(out)) {
			fields := strings.Fields(line)
			if len(fields) > 0 {
				sessions = append(sessions, session{user: fields[0]})
			}
		}
	}

	seen := make(map[string]bool)
	users := make([]string, 0, len(sessions))
	for _, s := range sessions {
		if seen[s.user] {
			continue
		}
		seen[s.user] = true
		if s.when.IsZero() || s.when.Year() < 1980 {
			users = append(users, s.user)
			continue
		}
		users = append(users, s.user+" - login time "+s.when.Format("2006-01-02 15:04:05"))
	}
	return strings.Join(users, ", ")
}

func cstring(data []byte) string {
	for i, c := range data {
		if c == 0 {
			return string(data[:i])
		}
	}
	return string(data)
}

func themeValue() string {
	var parts []string
	if qt := qtTheme(); qt != "" {
		parts = append(parts, qt+" [Qt]")
	}
	if gtk := gtkSetting("gtk-theme"); gtk != "" {
		parts = append(parts, gtk+" [GTK2/3/4]")
	}
	return strings.Join(parts, ", ")
}

func qtTheme() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	paths := []string{
		filepath.Join(home, ".config", "qt6ct", "qt6ct.conf"),
		filepath.Join(home, ".config", "qt5ct", "qt5ct.conf"),
		filepath.Join(home, ".config", "kdeglobals"),
	}
	for _, path := range paths {
		section := ""
		for _, line := range splitLines(readFile(path)) {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
				section = line
				continue
			}
			if section != "[Appearance]" && section != "[General]" {
				continue
			}
			for _, key := range []string{"style=", "widgetStyle="} {
				if strings.HasPrefix(line, key) {
					if value := strings.TrimSpace(strings.TrimPrefix(line, key)); value != "" {
						return value
					}
				}
			}
		}
	}
	return ""
}

func battery() string {
	paths, _ := filepath.Glob("/sys/class/power_supply/BAT*")
	sort.Strings(paths)
	var values []string
	for _, path := range paths {
		capacity := readFile(filepath.Join(path, "capacity"))
		if capacity == "" {
			continue
		}
		value := capacity + "%"
		if status := readFile(filepath.Join(path, "status")); status != "" {
			value += " [" + status + "]"
		}
		values = append(values, value)
	}
	return strings.Join(values, ", ")
}
