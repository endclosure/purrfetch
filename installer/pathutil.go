package main

import "strings"

func normalizePathEntry(p string) string {
	p = strings.TrimSpace(p)
	p = strings.Trim(p, `"`)
	return strings.TrimRight(p, `\/`)
}

func samePath(a, b string) bool {
	return strings.EqualFold(normalizePathEntry(a), normalizePathEntry(b))
}

func pathContains(path, dir string) bool {
	if normalizePathEntry(dir) == "" {
		return false
	}
	for _, entry := range strings.Split(path, ";") {
		if samePath(entry, dir) {
			return true
		}
	}
	return false
}

func addPathEntry(path, dir string) (string, bool) {
	if normalizePathEntry(dir) == "" || pathContains(path, dir) {
		return path, false
	}
	trimmed := strings.TrimRight(strings.TrimSpace(path), ";")
	if trimmed == "" {
		return dir, true
	}
	return trimmed + ";" + dir, true
}

func removePathEntry(path, dir string) (string, bool) {
	if normalizePathEntry(dir) == "" {
		return path, false
	}
	entries := strings.Split(path, ";")
	kept := make([]string, 0, len(entries))
	removed := false
	for _, entry := range entries {
		if samePath(entry, dir) {
			removed = true
			continue
		}
		if strings.TrimSpace(entry) == "" {
			continue
		}
		kept = append(kept, entry)
	}
	return strings.Join(kept, ";"), removed
}
