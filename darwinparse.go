package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

func parseBoottime(s string) (time.Time, bool) {
	i := strings.Index(s, "sec = ")
	if i < 0 {
		return time.Time{}, false
	}
	rest := s[i+len("sec = "):]
	if end := strings.IndexAny(rest, ", }"); end >= 0 {
		rest = rest[:end]
	}
	seconds, err := strconv.ParseInt(strings.TrimSpace(rest), 10, 64)
	if err != nil || seconds <= 0 {
		return time.Time{}, false
	}
	return time.Unix(seconds, 0), true
}

func parseVMStat(s string) (uint64, uint64, bool) {
	pageSize := uint64(4096)
	pages := uint64(0)
	found := false

	for _, line := range splitLines(s) {
		if i := strings.Index(line, "page size of "); i >= 0 {
			rest := line[i+len("page size of "):]
			if end := strings.Index(rest, " bytes"); end > 0 {
				if n, err := strconv.ParseUint(strings.TrimSpace(rest[:end]), 10, 64); err == nil && n > 0 {
					pageSize = n
				}
			}
		}

		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "Pages free", "Pages inactive", "Pages speculative":
			value = strings.TrimSuffix(strings.TrimSpace(value), ".")
			if n, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64); err == nil {
				pages += n
				found = true
			}
		}
	}
	return pageSize, pages, found
}

func parseSwapUsage(s string) (uint64, uint64, bool) {
	used, okUsed := swapField(s, "used")
	total, okTotal := swapField(s, "total")
	if !okUsed || !okTotal || total == 0 {
		return 0, 0, false
	}
	return used, total, true
}

func swapField(s, key string) (uint64, bool) {
	i := strings.Index(s, key+" = ")
	if i < 0 {
		return 0, false
	}
	rest := strings.TrimSpace(s[i+len(key)+3:])
	if end := strings.IndexAny(rest, " \t"); end >= 0 {
		rest = rest[:end]
	}
	if rest == "" {
		return 0, false
	}

	multiplier := float64(1)
	switch rest[len(rest)-1] {
	case 'K', 'k':
		multiplier = 1 << 10
	case 'M', 'm':
		multiplier = 1 << 20
	case 'G', 'g':
		multiplier = 1 << 30
	case 'T', 't':
		multiplier = 1 << 40
	case 'B', 'b':
	default:
		value, err := strconv.ParseFloat(rest, 64)
		if err != nil || value < 0 {
			return 0, false
		}
		return uint64(value), true
	}
	rest = rest[:len(rest)-1]

	value, err := strconv.ParseFloat(rest, 64)
	if err != nil || value < 0 {
		return 0, false
	}
	return uint64(value * multiplier), true
}

func parsePmsetBatt(s string) (int, string, bool) {
	i := strings.IndexByte(s, '%')
	if i < 0 {
		return 0, "", false
	}
	start := i
	for start > 0 && s[start-1] >= '0' && s[start-1] <= '9' {
		start--
	}
	percent, err := strconv.Atoi(s[start:i])
	if err != nil {
		return 0, "", false
	}

	state := ""
	for _, candidate := range []string{"finishing charge", "discharging", "charging", "charged", "AC attached"} {
		if strings.Contains(s, candidate) {
			state = strings.ToUpper(candidate[:1]) + candidate[1:]
			break
		}
	}
	if state == "" {
		state = "Unknown"
	}
	return percent, state, true
}

type systemProfile struct {
	chip       string
	machine    string
	model      string
	resolution string
	gpus       []string
}

func parseSystemJSON(data []byte) systemProfile {
	var root map[string]any
	if json.Unmarshal(data, &root) != nil {
		return systemProfile{}
	}

	var profile systemProfile
	seen := map[string]bool{}

	var walk func(any)
	walk = func(node any) {
		switch value := node.(type) {
		case map[string]any:
			for key, item := range value {
				text, isText := item.(string)
				switch key {
				case "chip_type", "cpu_type":
					if isText && profile.chip == "" {
						profile.chip = cleanProfileValue(text)
					}
				case "machine_name":
					if isText && profile.machine == "" {
						profile.machine = cleanProfileValue(text)
					}
				case "machine_model":
					if isText && profile.model == "" {
						profile.model = cleanProfileValue(text)
					}
				case "sppci_model":
					if isText {
						if name := cleanProfileValue(text); name != "" && !seen[name] {
							seen[name] = true
							profile.gpus = append(profile.gpus, name)
						}
					}
				case "_spdisplays_resolution", "spdisplays_resolution":
					if isText && profile.resolution == "" {
						profile.resolution = normalizeResolution(text)
					}
				}
				walk(item)
			}
		case []any:
			for _, item := range value {
				walk(item)
			}
		}
	}
	walk(root)

	sort.Strings(profile.gpus)
	return profile
}

func cleanProfileValue(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func normalizeResolution(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	s = strings.ReplaceAll(s, " x ", "x")
	if i := strings.Index(s, "@ "); i >= 0 {
		base := strings.TrimSpace(s[:i])
		rate := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s[i+2:]), "Hz"))
		if value, err := strconv.ParseFloat(rate, 64); err == nil {
			return fmt.Sprintf("%s @ %.0f Hz", base, value)
		}
		return strings.TrimSpace(base + " @ " + rate)
	}
	return s
}
