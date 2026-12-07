//go:build linux

package main

import "testing"

func TestDetectOSIDFrom(t *testing.T) {
	tests := []struct {
		name string
		rel  osRelease
		want string
	}{
		{"direct id", osRelease{ID: "arch"}, "arch"},
		{"direct id ubuntu", osRelease{ID: "ubuntu"}, "ubuntu"},
		{"alias", osRelease{ID: "opensuse-tumbleweed"}, "opensuse"},
		{"alias lmde", osRelease{ID: "lmde"}, "linuxmint"},
		{"bedrock", osRelease{ID: "bedrock"}, "bedrock"},
		{"id_like parent", osRelease{ID: "garuda", Like: []string{"arch"}}, "arch"},
		{"id_like debian", osRelease{ID: "some-derivative", Like: []string{"ubuntu", "debian"}}, "ubuntu"},
		{"unknown", osRelease{ID: "frobnix"}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := detectOSIDFrom(tt.rel); got != tt.want {
				t.Errorf("detectOSIDFrom(%+v) = %q, want %q", tt.rel, got, tt.want)
			}
		})
	}
}
