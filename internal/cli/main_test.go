package cli

import (
	"fmt"
	"os"
	"testing"
)

// TestMain stubs swiftc, codesign and lsregister for the whole package:
// installCmd builds the notifier app on every install, and go test must not
// compile it on the host for each test. The fake writes the executable at
// the path swiftc was given.
func TestMain(m *testing.M) {
	swiftc = func(args ...string) (string, error) {
		if len(args) < 3 {
			return "", fmt.Errorf("unexpected swiftc arguments: %v", args)
		}
		out := ""
		for i := 0; i+1 < len(args); i++ {
			if args[i] == "-o" {
				out = args[i+1]
			}
		}
		if out == "" {
			return "", fmt.Errorf("swiftc called without -o: %v", args)
		}
		if err := os.WriteFile(out, []byte("#!/bin/sh\n"), 0o755); err != nil {
			return "", err
		}
		return "", nil
	}
	codesign = func(args ...string) (string, error) { return "", nil }
	lsregister = func(args ...string) (string, error) { return "", nil }
	os.Exit(m.Run())
}
