package cli

import (
	"bytes"
	"runtime/debug"
	"testing"
)

func TestVersionString(t *testing.T) {
	const revision = "bc54610dd5188a8f70a3b5a1a2b3c4d5e6f7a8b9c"
	const pseudo = "v0.1.3-0.20261212222225-bc54610dd518"
	devel := func(settings ...debug.BuildSetting) *debug.BuildInfo {
		return &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}, Settings: settings}
	}
	for _, c := range []struct {
		name string
		bi   *debug.BuildInfo
		want string
	}{
		{"no build info", nil, "développement"},
		{"no version at all", &debug.BuildInfo{}, "développement"},
		{"devel without revision", devel(), "développement"},
		{"devel with a revision", devel(debug.BuildSetting{Key: "vcs.revision", Value: revision}), "développement (bc54610dd518)"},
		{"devel on a modified tree", devel(debug.BuildSetting{Key: "vcs.revision", Value: revision}, debug.BuildSetting{Key: "vcs.modified", Value: "true"}), "développement (bc54610dd518 modifié)"},
		{"release", &debug.BuildInfo{Main: debug.Module{Version: "v0.1.3"}}, "v0.1.3"},
		{"pseudo-version", &debug.BuildInfo{Main: debug.Module{Version: pseudo}}, pseudo},
	} {
		if got := versionString(c.bi); got != c.want {
			t.Errorf("%s: versionString = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestBuildVersion_injected(t *testing.T) {
	orig := injectedVersion
	t.Cleanup(func() { injectedVersion = orig })
	injectedVersion = "v0.1.9"
	stubBuildInfo(t, &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}})
	if got := buildVersion(); got != "v0.1.9" {
		t.Errorf("buildVersion = %q, want %q", got, "v0.1.9")
	}
}

// TestVersion goes through the subcommand with the build info the test
// chooses, since the one the test binary really carries depends on how go
// test built it.
func TestVersion(t *testing.T) {
	stubBuildInfo(t, &debug.BuildInfo{Main: debug.Module{Version: "v0.1.3"}})
	var out bytes.Buffer
	if code := version(&out); code != 0 || out.String() != "automation v0.1.3\n" {
		t.Errorf("version = %d, stdout = %q", code, out.String())
	}
}

// stubBuildInfo makes the version tests read bi as the running build.
func stubBuildInfo(t *testing.T, bi *debug.BuildInfo) {
	t.Helper()
	orig := readBuildInfo
	t.Cleanup(func() { readBuildInfo = orig })
	readBuildInfo = func() (*debug.BuildInfo, bool) { return bi, bi != nil }
}
