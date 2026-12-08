package main

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

type field struct {
	Key    string            `json:"key"`
	Values []string          `json:"values"`
	Color  string            `json:"-"`
	Raw    bool              `json:"-"`
	Format string            `json:"-"`
	Args   []string          `json:"-"`
	Names  map[string]string `json:"-"`
}

type info struct {
	Title    string   `json:"title"`
	User     string   `json:"user"`
	Host     string   `json:"host"`
	Compact  bool     `json:"-"`
	KeyColor string   `json:"-"`
	Footer   []string `json:"-"`
	Fields   []field  `json:"fields"`
}

func (i *info) addArgs(key string, args []string, values ...string) {
	i.add(key, values...)
	if n := len(i.Fields); n > 0 && i.Fields[n-1].Key == key {
		i.Fields[n-1].Args = args
	}
}

func (i *info) add(key string, values ...string) {
	clean := make([]string, 0, len(values))
	for _, v := range values {
		v = strings.Join(strings.Fields(v), " ")
		if v != "" {
			clean = append(clean, v)
		}
	}
	if len(clean) == 0 {
		return
	}
	i.Fields = append(i.Fields, field{Key: key, Values: clean})
}

func userHost() (string, string) {
	user := os.Getenv("USER")
	if user == "" {
		user = os.Getenv("USERNAME")
	}
	if user == "" {
		user = "user"
	}

	host, err := os.Hostname()
	if err != nil || host == "" {
		host = "localhost"
	}
	if i := strings.IndexByte(host, '.'); i > 0 {
		host = host[:i]
	}
	return user, host
}

func shellName() string {
	sh := os.Getenv("SHELL")
	if sh == "" {
		return ""
	}
	if i := strings.LastIndexByte(sh, '/'); i >= 0 {
		sh = sh[i+1:]
	}
	if version := shellVersion(sh); version != "" {
		return sh + " " + version
	}
	return sh
}

func shellVersion(name string) string {
	out, err := exec.Command(name, "--version").Output()
	if err != nil {
		return ""
	}
	for _, field := range strings.Fields(firstLine(string(out))) {
		field = strings.Trim(field, ",;")
		if i := strings.IndexByte(field, '('); i > 0 {
			field = field[:i]
		}
		if field == "" || field[0] < '0' || field[0] > '9' || !strings.Contains(field, ".") {
			continue
		}
		return field
	}
	return ""
}

func archName() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x86_64"
	case "386":
		return "i686"
	case "arm64":
		return "aarch64"
	}
	return runtime.GOARCH
}

func asyncValue[T any](fn func() T) <-chan T {
	ch := make(chan T, 1)
	go func() { ch <- fn() }()
	return ch
}

func readFile(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func splitLines(s string) []string {
	if strings.IndexByte(s, '\r') < 0 {
		return strings.Split(s, "\n")
	}
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}

func firstLine(s string) string {
	for len(s) > 0 {
		line := s
		if i := strings.IndexByte(s, '\n'); i >= 0 {
			line, s = s[:i], s[i+1:]
		} else {
			s = ""
		}
		if line = strings.TrimSpace(line); line != "" {
			return line
		}
	}
	return ""
}

func plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func formatUptime(d time.Duration) string {
	total := int(d.Seconds())
	if total < 60 {
		return plural(total, "sec")
	}
	days := total / 86400
	hours := (total % 86400) / 3600
	mins := (total % 3600) / 60

	parts := make([]string, 0, 3)
	if days > 0 {
		parts = append(parts, plural(days, "day"))
	}
	if hours > 0 {
		parts = append(parts, plural(hours, "hour"))
	}
	parts = append(parts, plural(mins, "min"))
	return strings.Join(parts, ", ")
}

func humanBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit && exp < 5; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %ciB", float64(b)/float64(div), "KMGTPE"[exp])
}

var dmiPlaceholders = map[string]bool{
	"to be filled by o.e.m.": true,
	"to be filled by oem":    true,
	"system manufacturer":    true,
	"system product name":    true,
	"system version":         true,
	"default string":         true,
	"not specified":          true,
	"not applicable":         true,
	"none":                   true,
	"unknown":                true,
	"o.e.m.":                 true,
}

func cleanDMI(value string) string {
	if dmiPlaceholders[strings.ToLower(value)] {
		return ""
	}
	return value
}

func joinDMI(parts ...string) string {
	out := make([]string, 0, len(parts))
	lowered := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.Join(strings.Fields(part), " ")
		if part == "" {
			continue
		}
		key := strings.ToLower(part)
		duplicate := false
		for _, have := range lowered {
			if strings.Contains(have, key) || strings.Contains(key, have) {
				duplicate = true
				break
			}
		}
		if duplicate {
			continue
		}
		out = append(out, part)
		lowered = append(lowered, key)
	}
	return strings.Join(out, " ")
}

func locale() string {
	for _, key := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return value
		}
	}
	return ""
}

type diskEntry struct {
	value string
	args  []string
}

func localIP(wantV6 bool) string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ""
	}

	if wantV6 {
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipNet.IP
			if ip.To4() != nil || !ip.IsGlobalUnicast() || ip.IsLinkLocalUnicast() {
				continue
			}
			return ip.String()
		}
	}

	best, bestScore := "", -1
	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}
		ip := ipNet.IP.To4()
		if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
			continue
		}
		score := 0
		switch {
		case ip.IsPrivate():
			score = 2
			if ip[0] == 192 && ip[1] == 168 {
				score = 3
			}
		}
		if score > bestScore {
			best, bestScore = ip.String(), score
		}
	}
	return best
}
