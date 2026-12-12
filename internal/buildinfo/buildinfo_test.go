package buildinfo

import (
	"runtime/debug"
	"testing"
)

func TestVersionKeepsStampedRelease(t *testing.T) {
	if got := Version("v1.2.3"); got != "v1.2.3" {
		t.Fatalf("Version = %q, want v1.2.3", got)
	}
}

func TestFromSettings(t *testing.T) {
	rev := []debug.BuildSetting{{Key: "vcs.revision", Value: "9e2c8e4aabbccddeeff00112233"}}
	dirty := append(rev, debug.BuildSetting{Key: "vcs.modified", Value: "true"})
	for _, tc := range []struct {
		name     string
		settings []debug.BuildSetting
		want     string
	}{
		{"no vcs", nil, "dev"},
		{"clean", rev, "9e2c8e4aabbc"},
		{"dirty", dirty, "9e2c8e4aabbc-dirty"},
	} {
		if got := fromSettings("dev", tc.settings); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
