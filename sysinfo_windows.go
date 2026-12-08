//go:build windows

package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	hkeyLocalMachine = 0x80000002
	keyRead          = 0x20019
	rrfRtRegSz       = 0x00000002
	driveFixed       = 3

	ntKey      = `SOFTWARE\Microsoft\Windows NT\CurrentVersion`
	biosKey    = `HARDWARE\DESCRIPTION\System\BIOS`
	cpuKey     = `HARDWARE\DESCRIPTION\System\CentralProcessor\0`
	displayKey = `SYSTEM\CurrentControlSet\Control\Class\{4D36E968-E325-11CE-BFC1-08002BE10318}`
)

var (
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	user32   = syscall.NewLazyDLL("user32.dll")
	psapi    = syscall.NewLazyDLL("psapi.dll")

	regGetValueW  = advapi32.NewProc("RegGetValueW")
	regOpenKeyExW = advapi32.NewProc("RegOpenKeyExW")
	regEnumKeyExW = advapi32.NewProc("RegEnumKeyExW")
	regCloseKey   = advapi32.NewProc("RegCloseKey")

	getSystemMetrics     = user32.NewProc("GetSystemMetrics")
	getSystemPowerStatus = kernel32.NewProc("GetSystemPowerStatus")
	globalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
	getTickCount64       = kernel32.NewProc("GetTickCount64")
	getDiskFreeSpaceExW  = kernel32.NewProc("GetDiskFreeSpaceExW")
	getDriveTypeW        = kernel32.NewProc("GetDriveTypeW")

	getPerformanceInfo       = psapi.NewProc("GetPerformanceInfo")
	getUserDefaultLocaleName = kernel32.NewProc("GetUserDefaultLocaleName")
)

func gather(opts collectOptions) info {
	user, host := userHost()
	in := info{Title: user + "@" + host, User: user, Host: host}

	gpuList := asyncValue(gpusWindows)

	in.add("OS", osNameWindows())
	in.add("Host", hostModelWindows())
	in.add("Board", boardWindows())
	in.add("BIOS", biosWindows())
	in.add("Kernel", kernelWindows())
	in.add("Uptime", uptimeWindows())
	in.add("Processes", processesWindows())
	if packages, ok := packagesWindows(); ok {
		in.add("Packages", packages)
	}
	in.add("Shell", shellWindows())
	in.add("Resolution", resolutionWindows())
	in.add("Theme", themeWindows())
	in.add("Terminal", terminalWindows())
	in.add("CPU", cpuWindows())
	in.add("GPU", (<-gpuList)...)
	in.add("Memory", memoryWindows())
	in.add("Swap", swapWindows())
	for _, entry := range disksWindows() {
		in.addArgs("Disk", entry.args, entry.value)
	}
	in.add("Local IP", localIP(opts.ipv6))
	in.add("Locale", localeWindows())
	in.add("Battery", batteryWindows())
	return in
}

func detectOSID() string {
	return "windows"
}

func windowManager() string {
	return ""
}

func gtkSetting(string) string {
	return ""
}

func regString(root uintptr, subkey, value string) string {
	sub, err := syscall.UTF16PtrFromString(subkey)
	if err != nil {
		return ""
	}
	var val *uint16
	if value != "" {
		val, err = syscall.UTF16PtrFromString(value)
		if err != nil {
			return ""
		}
	}

	var typ, size uint32
	if r, _, _ := regGetValueW.Call(root, uintptr(unsafe.Pointer(sub)), uintptr(unsafe.Pointer(val)), rrfRtRegSz, uintptr(unsafe.Pointer(&typ)), 0, uintptr(unsafe.Pointer(&size))); r != 0 || size < 2 {
		return ""
	}
	buf := make([]uint16, (size+1)/2)
	if r, _, _ := regGetValueW.Call(root, uintptr(unsafe.Pointer(sub)), uintptr(unsafe.Pointer(val)), rrfRtRegSz, uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size))); r != 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func osNameWindows() string {
	product := regString(hkeyLocalMachine, ntKey, "ProductName")
	if product == "" {
		return "Windows"
	}
	if build, err := strconv.Atoi(regString(hkeyLocalMachine, ntKey, "CurrentBuildNumber")); err == nil && build >= 22000 {
		product = strings.Replace(product, "Windows 10", "Windows 11", 1)
	}

	parts := []string{product}
	if version := regString(hkeyLocalMachine, ntKey, "DisplayVersion"); version != "" {
		parts = append(parts, version)
	}
	name := strings.Join(parts, " ")
	if arch := archName(); arch != "" && !strings.HasSuffix(name, arch) {
		name += " " + arch
	}
	return name
}

func hostModelWindows() string {
	name := cleanDMI(regString(hkeyLocalMachine, biosKey, "SystemProductName"))
	if name == "" {
		if hostname, err := os.Hostname(); err == nil {
			name = hostname
		}
		return name
	}
	vendor := cleanDMI(regString(hkeyLocalMachine, biosKey, "SystemManufacturer"))
	if vendor != "" && !strings.Contains(strings.ToLower(name), strings.ToLower(vendor)) {
		name = vendor + " " + name
	}
	return name
}

func kernelWindows() string {
	build := regString(hkeyLocalMachine, ntKey, "CurrentBuildNumber")
	if build == "" {
		return "Windows NT"
	}
	return "Windows NT 10.0." + build
}

func uptimeWindows() string {
	ms, _, _ := getTickCount64.Call()
	if ms == 0 {
		return ""
	}
	return formatUptime(time.Duration(ms) * time.Millisecond)
}

func shellWindows() string {
	if sh := shellName(); sh != "" {
		return sh
	}
	if comspec := os.Getenv("ComSpec"); comspec != "" {
		return filepath.Base(comspec)
	}
	return ""
}

func resolutionWindows() string {
	width, _, _ := getSystemMetrics.Call(0)
	height, _, _ := getSystemMetrics.Call(1)
	if width == 0 || height == 0 {
		return ""
	}
	return fmt.Sprintf("%dx%d", width, height)
}

func terminalWindows() string {
	if program := strings.TrimSpace(os.Getenv("TERM_PROGRAM")); program != "" && !strings.EqualFold(program, "dumb") {
		return program
	}
	if os.Getenv("WT_SESSION") != "" {
		return "Windows Terminal"
	}
	if term := strings.TrimSpace(os.Getenv("TERM")); term != "" && !strings.EqualFold(term, "dumb") {
		return term
	}
	return ""
}

func cpuWindows() string {
	model := strings.Join(strings.Fields(regString(hkeyLocalMachine, cpuKey, "ProcessorNameString")), " ")
	if model == "" {
		model = archName()
	}
	return fmt.Sprintf("%s (%d)", model, runtime.NumCPU())
}

func gpusWindows() []string {
	p, err := syscall.UTF16PtrFromString(displayKey)
	if err != nil {
		return nil
	}
	var h syscall.Handle
	if r, _, _ := regOpenKeyExW.Call(hkeyLocalMachine, uintptr(unsafe.Pointer(p)), 0, keyRead, uintptr(unsafe.Pointer(&h))); r != 0 {
		return nil
	}
	defer regCloseKey.Call(uintptr(h))

	seen := make(map[string]bool)
	var result []string
	for index := uint32(0); ; index++ {
		buf := make([]uint16, 256)
		size := uint32(len(buf))
		if r, _, _ := regEnumKeyExW.Call(uintptr(h), uintptr(index), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), 0, 0, 0, 0); r != 0 {
			break
		}
		sub := syscall.UTF16ToString(buf[:size])
		desc := strings.Join(strings.Fields(regString(hkeyLocalMachine, displayKey+`\`+sub, "DriverDesc")), " ")
		if desc == "" || seen[desc] {
			continue
		}
		seen[desc] = true
		if vram, ok := regQword(hkeyLocalMachine, displayKey+`\`+sub, "HardwareInformation.qwMemorySize"); ok && vram > 0 {
			desc += fmt.Sprintf(" (%s)", humanBytes(vram))
		}
		result = append(result, desc)
	}
	sort.Strings(result)
	return result
}

type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

func memoryWindows() string {
	var m memoryStatusEx
	m.Length = uint32(unsafe.Sizeof(m))
	if ok, _, _ := globalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&m))); ok == 0 || m.TotalPhys == 0 {
		return ""
	}
	used := m.TotalPhys - m.AvailPhys
	return fmt.Sprintf("%s / %s (%d%%)", humanBytes(used), humanBytes(m.TotalPhys), m.MemoryLoad)
}

type performanceInformation struct {
	cb                uint32
	CommitTotal       uintptr
	CommitLimit       uintptr
	CommitPeak        uintptr
	PhysicalTotal     uintptr
	PhysicalAvailable uintptr
	SystemCache       uintptr
	KernelTotal       uintptr
	KernelPaged       uintptr
	KernelNonpaged    uintptr
	PageSize          uintptr
	HandleCount       uint32
	ProcessCount      uint32
	ThreadCount       uint32
}

func swapWindows() string {
	var pi performanceInformation
	pi.cb = uint32(unsafe.Sizeof(pi))
	if ok, _, _ := getPerformanceInfo.Call(uintptr(unsafe.Pointer(&pi))); ok == 0 || pi.PageSize == 0 {
		return ""
	}
	if pi.CommitLimit <= pi.PhysicalTotal {
		return ""
	}
	pageFileTotal := (pi.CommitLimit - pi.PhysicalTotal) * pi.PageSize
	if pageFileTotal == 0 {
		return ""
	}

	physicalUsed := uintptr(0)
	if pi.PhysicalTotal > pi.PhysicalAvailable {
		physicalUsed = pi.PhysicalTotal - pi.PhysicalAvailable
	}
	pageFileUsed := uintptr(0)
	if pi.CommitTotal > physicalUsed {
		pageFileUsed = pi.CommitTotal - physicalUsed
	}
	if pageFileUsed > pageFileTotal {
		pageFileUsed = pageFileTotal
	}

	percent := int(math.Round(float64(pageFileUsed) / float64(pageFileTotal) * 100))
	return fmt.Sprintf("%s / %s (%d%%)", humanBytes(uint64(pageFileUsed)), humanBytes(uint64(pageFileTotal)), percent)
}

func disksWindows() []diskEntry {
	var entries []diskEntry
	for letter := 'A'; letter <= 'Z'; letter++ {
		root := string(letter) + `:\`
		p, err := syscall.UTF16PtrFromString(root)
		if err != nil {
			continue
		}
		if kind, _, _ := getDriveTypeW.Call(uintptr(unsafe.Pointer(p))); kind != driveFixed {
			continue
		}

		var freeAvailable, total, totalFree uint64
		if ok, _, _ := getDiskFreeSpaceExW.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&freeAvailable)), uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&totalFree))); ok == 0 || total == 0 {
			continue
		}
		used := total - totalFree
		percent := int(math.Round(float64(used) / float64(total) * 100))
		entries = append(entries, diskEntry{
			value: fmt.Sprintf("%s / %s (%d%%)", humanBytes(used), humanBytes(total), percent),
			args: []string{
				humanBytes(used),
				humanBytes(total),
				fmt.Sprintf("%d%%", percent),
				"", "", "", "", "", "",
				root,
			},
		})
	}
	return entries
}

func localeWindows() string {
	buf := make([]uint16, 85)
	if n, _, _ := getUserDefaultLocaleName.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf))); n == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

type systemPowerStatus struct {
	ACLineStatus        byte
	BatteryFlag         byte
	BatteryLifePercent  byte
	SystemStatusFlag    byte
	BatteryLifeTime     uint32
	BatteryFullLifeTime uint32
}

func batteryWindows() string {
	var status systemPowerStatus
	if ok, _, _ := getSystemPowerStatus.Call(uintptr(unsafe.Pointer(&status))); ok == 0 {
		return ""
	}
	if status.BatteryLifePercent > 100 || status.BatteryFlag == 128 {
		return ""
	}

	state := "Unknown"
	switch status.ACLineStatus {
	case 0:
		state = "Discharging"
	case 1:
		if status.BatteryLifePercent >= 100 {
			state = "Full"
		} else {
			state = "Charging"
		}
	}
	return fmt.Sprintf("%d%% [%s]", status.BatteryLifePercent, state)
}

func boardWindows() string {
	return joinDMI(
		cleanDMI(regString(hkeyLocalMachine, biosKey, "BaseBoardManufacturer")),
		cleanDMI(regString(hkeyLocalMachine, biosKey, "BaseBoardProduct")),
		cleanDMI(regString(hkeyLocalMachine, biosKey, "BaseBoardVersion")),
	)
}

func biosWindows() string {
	version := cleanDMI(strings.Join(strings.Fields(regString(hkeyLocalMachine, biosKey, "BIOSVersion")), " "))
	if version == "" {
		return ""
	}
	if date := cleanDMI(regString(hkeyLocalMachine, biosKey, "BIOSReleaseDate")); date != "" {
		return version + " (" + date + ")"
	}
	return version
}

func processesWindows() string {
	var pi performanceInformation
	pi.cb = uint32(unsafe.Sizeof(pi))
	if ok, _, _ := getPerformanceInfo.Call(uintptr(unsafe.Pointer(&pi))); ok == 0 || pi.ProcessCount == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(pi.ProcessCount), 10)
}

const (
	hkeyCurrentUser = 0x80000001
	rrfRtRegDword   = 0x00000010
	rrfRtRegBinary  = 0x00000008
	uninstallKey    = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`
	uninstallWOWKey = `SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`
	personalizeKey  = `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`
)

func regDword(root uintptr, subkey, value string) (uint32, bool) {
	sub, err := syscall.UTF16PtrFromString(subkey)
	if err != nil {
		return 0, false
	}
	val, err := syscall.UTF16PtrFromString(value)
	if err != nil {
		return 0, false
	}

	var data uint32
	size := uint32(unsafe.Sizeof(data))
	if r, _, _ := regGetValueW.Call(root, uintptr(unsafe.Pointer(sub)), uintptr(unsafe.Pointer(val)), rrfRtRegDword, 0, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&size))); r != 0 {
		return 0, false
	}
	return data, true
}

func regQword(root uintptr, subkey, value string) (uint64, bool) {
	sub, err := syscall.UTF16PtrFromString(subkey)
	if err != nil {
		return 0, false
	}
	val, err := syscall.UTF16PtrFromString(value)
	if err != nil {
		return 0, false
	}

	var size uint32
	if r, _, _ := regGetValueW.Call(root, uintptr(unsafe.Pointer(sub)), uintptr(unsafe.Pointer(val)), rrfRtRegBinary, 0, 0, uintptr(unsafe.Pointer(&size))); r != 0 || size == 0 || size > 16 {
		return 0, false
	}
	buf := make([]byte, size)
	if r, _, _ := regGetValueW.Call(root, uintptr(unsafe.Pointer(sub)), uintptr(unsafe.Pointer(val)), rrfRtRegBinary, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size))); r != 0 {
		return 0, false
	}
	switch size {
	case 8:
		return binary.LittleEndian.Uint64(buf), true
	case 4:
		return uint64(binary.LittleEndian.Uint32(buf)), true
	}
	return 0, false
}

func packagesWindows() (string, bool) {
	count := uninstallEntries(uninstallKey) + uninstallEntries(uninstallWOWKey)
	if count == 0 {
		return "", false
	}
	return fmt.Sprintf("%d (registry)", count), true
}

func uninstallEntries(path string) int {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0
	}
	var h syscall.Handle
	if r, _, _ := regOpenKeyExW.Call(hkeyLocalMachine, uintptr(unsafe.Pointer(p)), 0, keyRead, uintptr(unsafe.Pointer(&h))); r != 0 {
		return 0
	}
	defer regCloseKey.Call(uintptr(h))

	count := 0
	for index := uint32(0); ; index++ {
		buf := make([]uint16, 256)
		size := uint32(len(buf))
		if r, _, _ := regEnumKeyExW.Call(uintptr(h), uintptr(index), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), 0, 0, 0, 0); r != 0 {
			break
		}
		name := syscall.UTF16ToString(buf[:size])
		if regString(hkeyLocalMachine, path+`\`+name, "DisplayName") != "" {
			count++
		}
	}
	return count
}

func themeWindows() string {
	value, ok := regDword(hkeyCurrentUser, personalizeKey, "AppsUseLightTheme")
	if !ok {
		return ""
	}
	if value == 0 {
		return "Dark [Apps]"
	}
	return "Light [Apps]"
}
