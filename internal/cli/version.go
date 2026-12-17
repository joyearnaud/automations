package cli

import (
	"fmt"
	"io"
	"runtime/debug"
)

// devVersion names a build the Go toolchain stamped no version into, such
// as one built outside a repository.
const devVersion = "développement"

// readBuildInfo returns what the Go toolchain stamped into the running
// binary, and whether there is any. A test replaces it, so version and
// upgrade do not depend on how the test binary was built.
var readBuildInfo = debug.ReadBuildInfo

// injectedVersion is the release tag GoReleaser passes with -ldflags -X:
// a go build from a checkout stamps no module version, so prebuilt release
// binaries would otherwise report développement.
var injectedVersion string

// buildVersion names the build of the running binary.
func buildVersion() string {
	if injectedVersion != "" {
		return injectedVersion
	}
	bi, _ := readBuildInfo()
	return versionString(bi)
}

// versionString names the build bi describes: the version `go install
// pkg@version` stamped into it (v0.1.3, or the pseudo-version Go derives for
// a build from a checkout, such as v0.1.3-0.20261212222225-bc54610dd518),
// or "développement" followed by the commit when there is a revision but no
// version.
func versionString(bi *debug.BuildInfo) string {
	if bi == nil {
		return devVersion
	}
	if v := bi.Main.Version; v != "" && v != "(devel)" {
		return v
	}
	var revision, modified string
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.modified":
			modified = s.Value
		}
	}
	if revision == "" {
		return devVersion
	}
	// The twelve characters of a Go pseudo-version: enough to find the
	// commit in git log.
	if len(revision) > 12 {
		revision = revision[:12]
	}
	if modified == "true" {
		return devVersion + " (" + revision + " modifié)"
	}
	return devVersion + " (" + revision + ")"
}

// version prints the version of the running binary on stdout ("automation
// <version>") and exits 0.
func version(stdout io.Writer) int {
	fmt.Fprintf(stdout, "automation %s\n", buildVersion())
	return 0
}
