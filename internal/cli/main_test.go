package cli

import (
	"fmt"
	"os"
	"testing"
)

// TestMain stubs swiftc, codesign and lsregister for the whole package:
// installCmd builds the notifier app on every install, and go test must not
// compile it on the host for each test. The fake writes the executable at
// the path swiftc was given. It also pins the language resolution for the
// whole test binary: the system languages are empty, AUTOMATION_LANG is
// English and the registry directory a fresh one, so no test ever reads
// the host's locale or its ~/.config/automations/preferences.toml; a test
// that needs another language or directory sets it with t.Setenv.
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
	systemLanguages = func() []string { return nil }
	os.Setenv("AUTOMATION_LANG", "en")
	cfgDir, err := os.MkdirTemp("", "automations-cli-")
	if err != nil {
		fmt.Fprintf(os.Stderr, "test configuration directory: %v\n", err)
		os.Exit(1)
	}
	os.Setenv("AUTOMATIONS_CONFIG_DIR", cfgDir)
	code := m.Run()
	os.RemoveAll(cfgDir)
	os.Exit(code)
}
