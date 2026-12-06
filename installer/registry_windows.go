//go:build windows

package main

import (
	"strings"
	"syscall"
	"unsafe"
)

const (
	envKey       = `Environment`
	uninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\purrfetch`
)

func openEnvKey() (syscall.Handle, error) {
	p, err := syscall.UTF16PtrFromString(envKey)
	if err != nil {
		return 0, err
	}
	var h syscall.Handle
	r, _, _ := regOpenKeyExW.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(p)), 0, keyReadWrite, uintptr(unsafe.Pointer(&h)))
	if r != 0 {
		return 0, syscall.Errno(r)
	}
	return h, nil
}

func createKey(path string) (syscall.Handle, error) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	var h syscall.Handle
	var disposition uint32
	r, _, _ := regCreateKeyExW.Call(
		uintptr(syscall.HKEY_CURRENT_USER),
		uintptr(unsafe.Pointer(p)),
		0,
		0,
		0,
		keyReadWrite,
		0,
		uintptr(unsafe.Pointer(&h)),
		uintptr(unsafe.Pointer(&disposition)),
	)
	if r != 0 {
		return 0, syscall.Errno(r)
	}
	return h, nil
}

func queryString(h syscall.Handle, name string) (string, uint32, bool, error) {
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return "", 0, false, err
	}
	var typ uint32
	var size uint32
	r, _, _ := regQueryValueExW.Call(uintptr(h), uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&typ)), 0, uintptr(unsafe.Pointer(&size)))
	if r == 2 {
		return "", 0, false, nil
	}
	if r != 0 {
		return "", 0, false, syscall.Errno(r)
	}
	if size < 2 {
		return "", typ, true, nil
	}
	buf := make([]uint16, (size+1)/2)
	r, _, _ = regQueryValueExW.Call(uintptr(h), uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r != 0 {
		return "", 0, false, syscall.Errno(r)
	}
	return syscall.UTF16ToString(buf), typ, true, nil
}

func setString(h syscall.Handle, name, value string, typ uint32) error {
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	v, err := syscall.UTF16FromString(value)
	if err != nil {
		return err
	}
	r, _, _ := regSetValueExW.Call(uintptr(h), uintptr(unsafe.Pointer(p)), 0, uintptr(typ), uintptr(unsafe.Pointer(&v[0])), uintptr(len(v)*2))
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

func setDword(h syscall.Handle, name string, value uint32) error {
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	r, _, _ := regSetValueExW.Call(uintptr(h), uintptr(unsafe.Pointer(p)), 0, regDword, uintptr(unsafe.Pointer(&value)), 4)
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

func addToPath(dir string) error {
	h, err := openEnvKey()
	if err != nil {
		return err
	}
	defer regCloseKey.Call(uintptr(h))

	current, _, _, err := queryString(h, "Path")
	if err != nil {
		return err
	}
	next, changed := addPathEntry(current, dir)
	if !changed {
		return nil
	}
	return setString(h, "Path", next, regExpandSZ)
}

func removeFromPath(dir string) error {
	h, err := openEnvKey()
	if err != nil {
		return err
	}
	defer regCloseKey.Call(uintptr(h))

	current, _, found, err := queryString(h, "Path")
	if err != nil {
		return err
	}
	if !found {
		return nil
	}
	next, changed := removePathEntry(current, dir)
	if !changed {
		return nil
	}
	next = strings.TrimRight(next, ";")
	return setString(h, "Path", next, regExpandSZ)
}

func writeUninstallEntry(dir, exe string) error {
	h, err := createKey(uninstallKey)
	if err != nil {
		return err
	}
	defer regCloseKey.Call(uintptr(h))

	uninstaller := `"` + dir + `\uninstall.exe"`
	values := []struct {
		name  string
		value string
	}{
		{"DisplayName", appName},
		{"DisplayVersion", installVersion},
		{"Publisher", "purrfetch"},
		{"InstallLocation", dir},
		{"DisplayIcon", exe},
		{"URLInfoAbout", "https://github.com/endclosure/purrfetch"},
		{"UninstallString", uninstaller + ` /uninstall`},
		{"QuietUninstallString", uninstaller + ` /uninstall /S`},
	}
	for _, v := range values {
		if err := setString(h, v.name, v.value, regSZ); err != nil {
			return err
		}
	}
	if err := setDword(h, "NoModify", 1); err != nil {
		return err
	}
	return setDword(h, "NoRepair", 1)
}

func deleteUninstallEntry() {
	p, err := syscall.UTF16PtrFromString(uninstallKey)
	if err != nil {
		return
	}
	regDeleteKeyW.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(p)))
}

func broadcastEnv() {
	name, err := syscall.UTF16PtrFromString("Environment")
	if err != nil {
		return
	}
	var result uintptr
	sendMessageTimeoutW.Call(hwndBroadcast, wmSettingChange, 0, uintptr(unsafe.Pointer(name)), smtAbortIfHung, 5000, uintptr(unsafe.Pointer(&result)))
}
