// Package buildinfo names the build that produced a binary.
package buildinfo

import "runtime/debug"

// Stamped is the release version, set once for the whole binary by ldflags:
//
//	go build -ldflags "-X github.com/FelineStateMachine/puzzletea/internal/buildinfo.Stamped=v1.0.0"
var Stamped = "dev"

// Current returns the version of this binary: Stamped, or the VCS revision
// when the build was not stamped.
func Current() string { return Version(Stamped) }

// Version returns stamped when a release build set it through ldflags, and
// otherwise the VCS revision Go embedded at build time, so plain go build
// binaries still identify the generator and Elo evaluator they ran.
func Version(stamped string) string {
	if stamped != "dev" {
		return stamped
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return stamped
	}
	return fromSettings(stamped, info.Settings)
}

func fromSettings(stamped string, settings []debug.BuildSetting) string {
	revision, dirty := "", false
	for _, s := range settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if revision == "" {
		return stamped
	}
	if len(revision) > 12 {
		revision = revision[:12]
	}
	if dirty {
		revision += "-dirty"
	}
	return revision
}
