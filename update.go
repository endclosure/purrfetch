package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	updateRepo       = "endclosure/purrfetch"
	latestReleaseURL = "https://api.github.com/repos/" + updateRepo + "/releases/latest"
	maxUpdateSize    = 64 << 20
)

type releaseAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}

type release struct {
	Tag    string         `json:"tag_name"`
	Assets []releaseAsset `json:"assets"`
}

// runUpdate checks the latest GitHub release and, when it is newer than this
// build, downloads and installs the matching binary over the running one.
func runUpdate() {
	target, err := executablePath()
	if err != nil {
		fatal(err)
	}

	fmt.Printf("purrfetch %s: checking for updates...\n", version)

	client := &http.Client{Timeout: 2 * time.Minute}
	rel, err := fetchLatestRelease(client)
	if err != nil {
		fatal(fmt.Errorf("could not check for updates: %w", err))
	}

	latest := strings.TrimPrefix(strings.TrimSpace(rel.Tag), "v")
	if latest == "" {
		fatal(errors.New("the latest release has no version tag"))
	}
	switch compareVersions(latest, version) {
	case 0:
		fmt.Printf("purrfetch %s is up to date.\n", version)
		return
	case -1:
		fmt.Printf("purrfetch %s is newer than the latest release (%s).\n", version, latest)
		return
	}

	asset, ok := chooseAsset(rel, latest, runtime.GOOS, runtime.GOARCH)
	if !ok {
		fatal(fmt.Errorf("release %s has no build for %s/%s", rel.Tag, runtime.GOOS, runtime.GOARCH))
	}

	fmt.Printf("Downloading %s (%s)...\n", asset.Name, humanSize(asset.Size))
	if err := applyRelease(client, rel, target); err != nil {
		fatal(err)
	}
	fmt.Printf("Updated purrfetch %s -> %s\n%s\n", version, latest, target)
	fmt.Println("New terminals will pick it up; this one keeps the old process until you run purrfetch again.")
}

func fetchLatestRelease(client *http.Client) (release, error) {
	req, err := http.NewRequest(http.MethodGet, latestReleaseURL, nil)
	if err != nil {
		return release{}, err
	}
	req.Header.Set("User-Agent", "purrfetch-updater")
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := client.Do(req)
	if err != nil {
		return release{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		msg := strings.TrimSpace(string(body))
		if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
			return release{}, fmt.Errorf("GitHub rate limit reached (HTTP %d); try again later", resp.StatusCode)
		}
		if msg != "" {
			return release{}, fmt.Errorf("HTTP %d: %s", resp.StatusCode, msg)
		}
		return release{}, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	var rel release
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&rel); err != nil {
		return release{}, err
	}
	return rel, nil
}

// applyRelease downloads the asset for this platform from rel and installs it
// over target.
func applyRelease(client *http.Client, rel release, target string) error {
	latest := strings.TrimPrefix(strings.TrimSpace(rel.Tag), "v")
	asset, ok := chooseAsset(rel, latest, runtime.GOOS, runtime.GOARCH)
	if !ok {
		return fmt.Errorf("release %s has no build for %s/%s", rel.Tag, runtime.GOOS, runtime.GOARCH)
	}

	data, err := download(client, asset.URL, asset.Size)
	if err != nil {
		return fmt.Errorf("downloading %s: %w", asset.Name, err)
	}
	bin, err := extractBinary(asset.Name, data)
	if err != nil {
		return fmt.Errorf("%s: %w", asset.Name, err)
	}
	if !looksLikeExecutable(bin, runtime.GOOS) {
		return fmt.Errorf("%s does not contain a %s executable; not replacing anything", asset.Name, runtime.GOOS)
	}
	return replaceBinary(target, bin)
}

func download(client *http.Client, url string, size int64) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "purrfetch-updater")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxUpdateSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxUpdateSize {
		return nil, errors.New("download is larger than expected")
	}
	if size > 0 && int64(len(data)) != size {
		return nil, fmt.Errorf("download is %d bytes, expected %d", len(data), size)
	}
	return data, nil
}

// assetName is the release asset name purrfetch publishes for a version and
// platform, e.g. purrfetch-1.7.0-windows-amd64.zip.
func assetName(ver, goos, goarch string) (string, bool) {
	osName := platformOS(goos)
	arch := platformArch(goarch)
	if osName == "" || arch == "" {
		return "", false
	}
	ext := ".tar.gz"
	if goos == "windows" {
		ext = ".zip"
	}
	return fmt.Sprintf("purrfetch-%s-%s-%s%s", ver, osName, arch, ext), true
}

func platformOS(goos string) string {
	switch goos {
	case "linux", "windows":
		return goos
	case "darwin":
		return "macos"
	}
	return ""
}

func platformArch(goarch string) string {
	switch goarch {
	case "amd64", "arm64", "386":
		return goarch
	}
	return ""
}

// chooseAsset prefers the exact published name and falls back to any archive
// that names this platform, so a renamed asset still updates.
func chooseAsset(rel release, ver, goos, goarch string) (releaseAsset, bool) {
	if name, ok := assetName(ver, goos, goarch); ok {
		for _, a := range rel.Assets {
			if a.Name == name {
				return a, true
			}
		}
	}

	osName := platformOS(goos)
	arch := platformArch(goarch)
	if osName == "" || arch == "" {
		return releaseAsset{}, false
	}
	for _, a := range rel.Assets {
		lower := strings.ToLower(a.Name)
		if !strings.HasPrefix(lower, "purrfetch-") {
			continue
		}
		if !strings.Contains(lower, "-"+osName+"-") || !strings.Contains(lower, "-"+arch) {
			continue
		}
		if strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".zip") {
			return a, true
		}
	}
	return releaseAsset{}, false
}

func extractBinary(assetName string, data []byte) ([]byte, error) {
	lower := strings.ToLower(assetName)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		return unzipBinary(data)
	case strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
		return untarBinary(data)
	}
	return nil, errors.New("not an archive I can unpack")
}

func unzipBinary(data []byte) ([]byte, error) {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	for _, f := range r.File {
		if f.FileInfo().IsDir() || !isBinaryName(f.Name) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return io.ReadAll(io.LimitReader(rc, maxUpdateSize))
	}
	return nil, errors.New("the archive has no purrfetch binary")
}

func untarBinary(data []byte) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if hdr.Typeflag != tar.TypeReg || !isBinaryName(hdr.Name) {
			continue
		}
		return io.ReadAll(io.LimitReader(tr, maxUpdateSize))
	}
	return nil, errors.New("the archive has no purrfetch binary")
}

func isBinaryName(name string) bool {
	base := strings.ToLower(filepath.Base(name))
	return base == "purrfetch" || base == "purrfetch.exe"
}

func looksLikeExecutable(data []byte, goos string) bool {
	switch goos {
	case "windows":
		return len(data) > 1 && data[0] == 'M' && data[1] == 'Z'
	case "linux":
		return len(data) > 4 && string(data[:4]) == "\x7fELF"
	case "darwin":
		if len(data) < 4 {
			return false
		}
		magic := string(data[:4])
		return magic == "\xcf\xfa\xed\xfe" || magic == "\xce\xfa\xed\xfe" ||
			magic == "\xca\xfe\xba\xbe"
	}
	return len(data) > 0
}

func executablePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return exe, nil
}

// replaceBinary writes data next to target and moves it into place, so a
// failure part way through leaves the old binary usable.
func replaceBinary(target string, data []byte) error {
	dir := filepath.Dir(target)
	mode := os.FileMode(0o755)
	if info, err := os.Stat(target); err == nil {
		mode = info.Mode().Perm()
	}

	if runtime.GOOS == "windows" {
		// Leftover from an earlier update while the old file was still in use.
		_ = os.Remove(target + ".old")
	}

	tmp, err := os.CreateTemp(dir, ".purrfetch-update-")
	if err != nil {
		return fmt.Errorf("cannot write in %s: %w%s", dir, err, elevationHint())
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, mode); err != nil && runtime.GOOS != "windows" {
		return err
	}

	if runtime.GOOS == "windows" {
		// A running .exe cannot be overwritten but it can be renamed.
		old := target + ".old"
		if err := os.Rename(target, old); err != nil {
			return fmt.Errorf("cannot replace %s: %w%s", target, err, elevationHint())
		}
		if err := os.Rename(tmpName, target); err != nil {
			_ = os.Rename(old, target)
			return fmt.Errorf("cannot replace %s: %w%s", target, err, elevationHint())
		}
		_ = os.Remove(old)
		return nil
	}

	if err := os.Rename(tmpName, target); err != nil {
		return fmt.Errorf("cannot replace %s: %w%s", target, err, elevationHint())
	}
	return nil
}

func elevationHint() string {
	if runtime.GOOS == "windows" {
		return " (close other purrfetch windows and try again from an administrator prompt)"
	}
	return " (try: sudo purrfetch -update)"
}

func humanSize(n int64) string {
	if n <= 0 {
		return "unknown size"
	}
	if n < 1<<20 {
		return fmt.Sprintf("%d KiB", n/1024)
	}
	return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
}

// compareVersions compares dotted numeric versions, ignoring a leading "v" and
// any pre-release suffix. It returns 1, 0 or -1.
func compareVersions(a, b string) int {
	as := versionParts(a)
	bs := versionParts(b)
	n := len(as)
	if len(bs) > n {
		n = len(bs)
	}
	for i := 0; i < n; i++ {
		var av, bv int
		if i < len(as) {
			av = as[i]
		}
		if i < len(bs) {
			bv = bs[i]
		}
		if av != bv {
			if av > bv {
				return 1
			}
			return -1
		}
	}
	return 0
}

func versionParts(v string) []int {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	if i := strings.IndexAny(v, "-+ "); i >= 0 {
		v = v[:i]
	}
	var parts []int
	for _, field := range strings.Split(v, ".") {
		digits := field
		for i, r := range field {
			if r < '0' || r > '9' {
				digits = field[:i]
				break
			}
		}
		if digits == "" {
			break
		}
		n, err := strconv.Atoi(digits)
		if err != nil {
			break
		}
		parts = append(parts, n)
	}
	return parts
}
