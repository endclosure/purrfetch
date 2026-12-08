package main

import "testing"

var benchArgs = []string{"29.2 GiB", "45.0 GiB", "68%", "", "", "", "", "", "ext4", "/"}

func benchmarkInfo() info {
	return info{
		Title: "user@host",
		User:  "user",
		Host:  "host",
		Fields: []field{
			{Key: "OS", Values: []string{"Arch Linux x86_64"}},
			{Key: "Kernel", Values: []string{"Linux 6.12.1"}},
			{Key: "CPU", Values: []string{"AMD Ryzen 7 5800X (16) @ 4.70 GHz"}},
			{Key: "GPU", Values: []string{"NVIDIA GeForce RTX 3060 (12.00 GiB) [Discrete]"}},
			{Key: "Memory", Values: []string{"9.2 GiB / 31.3 GiB (29%)"}},
			{Key: "Disk", Values: []string{"120 GiB / 512 GiB (24%)"}, Args: benchArgs},
		},
	}
}

func BenchmarkExpandFormatPlain(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = expandFormat("{1} / {2} ({3})", benchArgs, nil, false)
	}
}

func BenchmarkExpandFormatColor(b *testing.B) {
	format := "{5}: <{#underline_yellow}{1}{#}> {?3}by {#1}{3}{#}{?}"
	for i := 0; i < b.N; i++ {
		_ = expandFormat(format, benchArgs, nil, true)
	}
}

func BenchmarkInfoLines(b *testing.B) {
	in := benchmarkInfo()
	for i := 0; i < b.N; i++ {
		if len(infoLines(in, true, "  ", true)) == 0 {
			b.Fatal("no lines")
		}
	}
}

func BenchmarkApplyStructure(b *testing.B) {
	fields := benchmarkInfo().Fields
	for i := 0; i < b.N; i++ {
		_ = applyStructure(fields, "all:-gpu")
	}
}

func BenchmarkLogoColorAt(b *testing.B) {
	colors := []rgb{{247, 165, 49}, {226, 107, 208}}
	for i := 0; i < b.N; i++ {
		_ = logoColorAt(colors, 0.5)
	}
}

func BenchmarkStripANSI(b *testing.B) {
	line := "\x1b[38;2;247;165;49m/\\_____/\\\x1b[0m"
	for i := 0; i < b.N; i++ {
		_ = stripANSI(line)
	}
}
