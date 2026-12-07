package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.7.0", "1.7.0", 0},
		{"v1.7.0", "1.6.2", 1},
		{"1.6.2", "v1.7.0", -1},
		{"1.10.0", "1.9.9", 1},
		{"2.0", "2.0.1", -1},
		{"1.7.0-rc1", "1.7.0", 0},
	}
	for _, c := range cases {
		if got := compareVersions(c.a, c.b); got != c.want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestChooseAssetSkipsSetupExe(t *testing.T) {
	rel := release{Tag: "v1.7.0", Assets: []releaseAsset{
		{Name: "purrfetch-1.7.0-linux-amd64.tar.gz"},
		{Name: "purrfetch-1.7.0-windows-amd64-setup.exe"},
		{Name: "purrfetch-1.7.0-windows-amd64.zip"},
		{Name: "purrfetch-1.7.0-windows-arm64.zip"},
	}}

	got, ok := chooseAsset(rel, "1.7.0", "windows", "amd64")
	if !ok || got.Name != "purrfetch-1.7.0-windows-amd64.zip" {
		t.Fatalf("windows/amd64 picked %q (ok=%v)", got.Name, ok)
	}
	got, ok = chooseAsset(rel, "1.7.0", "linux", "amd64")
	if !ok || got.Name != "purrfetch-1.7.0-linux-amd64.tar.gz" {
		t.Fatalf("linux/amd64 picked %q (ok=%v)", got.Name, ok)
	}
	if _, ok := chooseAsset(rel, "1.7.0", "plan9", "amd64"); ok {
		t.Fatal("picked an asset for an unsupported platform")
	}
}

func TestExtractBinaryFromArchives(t *testing.T) {
	payload := []byte("binary-bytes")
	dir := "purrfetch-1.7.0-windows-amd64/"

	var tarBuf bytes.Buffer
	gz := gzip.NewWriter(&tarBuf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "purrfetch-1.7.0-linux-amd64/README.md", Mode: 0o644, Size: 3, Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte("doc")); err != nil {
		t.Fatal(err)
	}
	if err := tw.WriteHeader(&tar.Header{Name: "purrfetch-1.7.0-linux-amd64/purrfetch", Mode: 0o755, Size: int64(len(payload)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(payload); err != nil {
		t.Fatal(err)
	}
	tw.Close()
	gz.Close()

	got, err := extractBinary("purrfetch-1.7.0-linux-amd64.tar.gz", tarBuf.Bytes())
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("untarBinary = %q, %v", got, err)
	}

	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	f, err := zw.Create(dir + "purrfetch.exe")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write(payload); err != nil {
		t.Fatal(err)
	}
	zw.Close()

	got, err = extractBinary("purrfetch-1.7.0-windows-amd64.zip", zipBuf.Bytes())
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("unzipBinary = %q, %v", got, err)
	}
}

func TestReplaceBinary(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "purrfetch")
	if err := os.WriteFile(target, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := replaceBinary(target, []byte("new")); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new" {
		t.Fatalf("target holds %q, want %q", got, "new")
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o100 == 0 {
		t.Errorf("target is not executable: %v", info.Mode())
	}

	leftovers, err := filepath.Glob(filepath.Join(dir, ".purrfetch-update-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(leftovers) != 0 {
		t.Errorf("left temporary files behind: %v", leftovers)
	}
}

func TestApplyReleaseRejectsNonExecutable(t *testing.T) {
	gz := gzip.NewWriter(&bytes.Buffer{})
	var buf bytes.Buffer
	gz = gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	payload := []byte("<html>rate limited</html>")
	if err := tw.WriteHeader(&tar.Header{Name: "purrfetch", Mode: 0o755, Size: int64(len(payload)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(payload); err != nil {
		t.Fatal(err)
	}
	tw.Close()
	gz.Close()

	name, ok := assetName("1.7.0", runtime.GOOS, runtime.GOARCH)
	if !ok {
		t.Skipf("no release asset name for %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	archive := buf.Bytes()
	if runtime.GOOS == "windows" {
		var zbuf bytes.Buffer
		zw := zip.NewWriter(&zbuf)
		f, err := zw.Create("purrfetch.exe")
		if err != nil {
			t.Fatal(err)
		}
		f.Write(payload)
		zw.Close()
		archive = zbuf.Bytes()
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(archive)
	}))
	defer srv.Close()

	target := filepath.Join(t.TempDir(), "purrfetch")
	if err := os.WriteFile(target, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}

	rel := release{Tag: "v1.7.0", Assets: []releaseAsset{{
		Name: name,
		URL:  srv.URL + "/" + name,
		Size: int64(len(archive)),
	}}}

	if err := applyRelease(srv.Client(), rel, target); err == nil {
		t.Fatal("applyRelease accepted a non-executable payload")
	}
	if got, err := os.ReadFile(target); err != nil || string(got) != "old" {
		t.Fatalf("target was modified: %q, %v", got, err)
	}
}
