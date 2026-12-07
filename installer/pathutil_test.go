package main

import "testing"

func TestAddPathEntry(t *testing.T) {
	dir := `C:\Users\cat\AppData\Local\Programs\purrfetch`
	cases := []struct {
		name    string
		path    string
		want    string
		changed bool
	}{
		{"empty", "", dir, true},
		{"append", `C:\Windows;C:\Windows\System32`, `C:\Windows;C:\Windows\System32;` + dir, true},
		{"trailing separator", `C:\Windows;`, `C:\Windows;` + dir, true},
		{"already there", `C:\Windows;` + dir, `C:\Windows;` + dir, false},
		{"different case", `C:\Windows;c:\users\CAT\appdata\local\programs\purrfetch\`, `C:\Windows;c:\users\CAT\appdata\local\programs\purrfetch\`, false},
		{"quoted", `"` + dir + `"`, `"` + dir + `"`, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, changed := addPathEntry(c.path, dir)
			if got != c.want || changed != c.changed {
				t.Fatalf("addPathEntry(%q) = %q, %v; want %q, %v", c.path, got, changed, c.want, c.changed)
			}
		})
	}
}

func TestRemovePathEntry(t *testing.T) {
	dir := `C:\Users\cat\AppData\Local\Programs\purrfetch`
	cases := []struct {
		name    string
		path    string
		want    string
		changed bool
	}{
		{"only entry", dir, "", true},
		{"middle", `C:\Windows;` + dir + `;C:\Tools`, `C:\Windows;C:\Tools`, true},
		{"case insensitive", `C:\Windows;c:\users\CAT\appdata\local\programs\purrfetch\`, `C:\Windows`, true},
		{"not present", `C:\Windows;C:\Tools`, `C:\Windows;C:\Tools`, false},
		{"trailing separator", `C:\Windows;` + dir + `;`, `C:\Windows`, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, changed := removePathEntry(c.path, dir)
			if got != c.want || changed != c.changed {
				t.Fatalf("removePathEntry(%q) = %q, %v; want %q, %v", c.path, got, changed, c.want, c.changed)
			}
		})
	}
}
