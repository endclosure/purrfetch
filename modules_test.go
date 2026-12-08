package main

import (
	"testing"
	"time"
)

func TestExpandFormat(t *testing.T) {
	args := []string{"29.2 GiB", "45.0 GiB", "68%"}

	got := expandFormat("{1} / {2} ({3}) - {9}", args, nil, true)
	want := "29.2 GiB / 45.0 GiB (68%) - {9}"
	if got != want {
		t.Errorf("expandFormat = %q, want %q", got, want)
	}

	got = expandFormat("{user-name}@{host-name}", nil, map[string]string{
		"user-name": "batman",
		"host-name": "batman",
	}, true)
	if got != "batman@batman" {
		t.Errorf("named placeholders = %q", got)
	}

	if got := expandFormat("{result}", nil, map[string]string{"result": "sunny"}, true); got != "sunny" {
		t.Errorf("command placeholder = %q", got)
	}
}

func TestDatetimeArgs(t *testing.T) {
	now := time.Date(2026, 12, 5, 0, 41, 7, 0, time.UTC)
	args := datetimeArgs(now)

	got := expandFormat("{3}/{11}/{1} - {14}:{18} {22}", args, nil, true)
	if want := "12/5/2026 - 00:41 UTC"; got != want {
		t.Errorf("datetime format = %q, want %q", got, want)
	}

	if args[0] != "2026" || args[2] != "12" || args[10] != "5" {
		t.Errorf("datetime args wrong: year=%q month=%q day=%q", args[0], args[2], args[10])
	}
}
