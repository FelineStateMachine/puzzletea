// Package buildinfo names the build that produced a binary.
package buildinfo

import "runtime/debug"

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
