// Package agent builds the command line, environment and report extraction
// for each agent kind of the registry. Its PATH handling targets launchd,
// whose inherited PATH lacks the usual user directories.
package agent

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
)

// Plan is the executable form of one automation run: the argv to spawn, the
// environment to give it, and the file its stdout must be captured to.
type Plan struct {
	Argv       []string
	Env        []string
	StdoutFile string
}

// pathDirs are the directories prepended to PATH so binaries installed by
// Homebrew, mise, pi and ante stay reachable under launchd, in priority order.
var pathDirs = []string{
	"/opt/homebrew/bin",
	"/usr/local/bin",
}

// homePathDirs are the same, resolved against the HOME of the environment.
var homePathDirs = []string{
	".pi/agent/bin",
	".local/share/mise/shims",
	".ante/bin",
	"bin",
}

// Build turns an automation into the plan to execute. The prompt file is
// passed to command agents through AUTOMATION_PROMPT_FILE; prompt agents get
// the prompt inline as their last argument.
func Build(a registry.Automation, promptFile string) (Plan, error) {
	stdoutFile := "report.md"
	var argv []string
	switch a.Agent {
	case registry.AgentPi:
		argv = []string{"pi", "-p", "--no-session"}
		if a.Model != "" {
			argv = append(argv, "--model", a.Model)
		}
		argv = append(argv, a.Prompt)
	case registry.AgentAnte:
		stdoutFile = "output.json"
		argv = []string{"ante", "-p", a.Prompt, "--output-format", "json"}
		if a.Model != "" {
			argv = append(argv, "--model", a.Model)
		}
	case registry.AgentCommand:
		argv = []string{"sh", "-c", a.Command}
	default:
		return Plan{}, errors.New(i18n.T(i18n.Default(), "error.agent.unknown", a.Agent))
	}
	env := PrepareEnv(os.Environ())
	if a.Agent == registry.AgentCommand {
		env = append(env, "AUTOMATION_PROMPT_FILE="+promptFile, "AUTOMATION_SLUG="+a.Slug)
	}
	return Plan{Argv: argv, Env: env, StdoutFile: stdoutFile}, nil
}

// ExtractReport returns the human-readable report of a run. For pi and
// command the output is already the report; for ante it digs the last
// assistant message out of the JSON event stream, falling back to raw when
// nothing can be extracted (unparseable output, no assistant message).
func ExtractReport(agent string, raw []byte) []byte {
	if agent != registry.AgentAnte {
		return raw
	}
	var last []byte
	for _, line := range bytes.Split(raw, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		var evt struct {
			Event map[string]json.RawMessage `json:"event"`
		}
		if err := json.Unmarshal(line, &evt); err != nil {
			continue
		}
		msgRaw, ok := evt.Event["AgentMessage"]
		if !ok {
			continue
		}
		var msg string
		if err := json.Unmarshal(msgRaw, &msg); err != nil {
			continue
		}
		last = []byte(msg)
	}
	if last == nil {
		return raw
	}
	return last
}

// PrepareEnv returns env with a launchd-safe PATH in first position: the
// existing directories among the known tool locations first, then the
// inherited entries, without duplicates. A missing PATH is treated as
// /usr/bin:/bin. Every other entry is kept unchanged.
func PrepareEnv(env []string) []string {
	home, _ := envValue(env, "HOME")
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	inherited, ok := envValue(env, "PATH")
	if !ok {
		inherited = "/usr/bin:/bin"
	}
	seen := map[string]bool{}
	var entries []string
	add := func(dir string) {
		if dir == "" || seen[dir] {
			return
		}
		seen[dir] = true
		entries = append(entries, dir)
	}
	for _, dir := range pathDirs {
		addIfExisting(dir, add)
	}
	if home != "" {
		for _, rel := range homePathDirs {
			addIfExisting(filepath.Join(home, rel), add)
		}
	}
	for _, dir := range filepath.SplitList(inherited) {
		add(dir)
	}
	out := make([]string, 0, len(env))
	out = append(out, "PATH="+strings.Join(entries, ":"))
	for _, e := range env {
		if !strings.HasPrefix(e, "PATH=") {
			out = append(out, e)
		}
	}
	return out
}

// addIfExisting feeds dir to add when it exists on disk and is a directory.
func addIfExisting(dir string, add func(string)) {
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return
	}
	add(dir)
}

// Resolve finds an executable like exec.LookPath, but searching the PATH of
// env instead of the process one.
func Resolve(name string, env []string) (string, error) {
	notFound := errors.New(i18n.T(i18n.Default(), "error.agent.notFound", name))
	if strings.ContainsRune(name, '/') {
		if err := findExecutable(name); err != nil {
			return "", notFound
		}
		return name, nil
	}
	path, ok := envValue(env, "PATH")
	if !ok {
		path = "/usr/bin:/bin"
	}
	for _, dir := range filepath.SplitList(path) {
		if dir == "" {
			continue
		}
		full := filepath.Join(dir, name)
		if err := findExecutable(full); err == nil {
			return full, nil
		}
	}
	return "", notFound
}

// findExecutable reports whether file exists, is not a directory and is
// executable by the current user.
func findExecutable(file string) error {
	info, err := os.Stat(file)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return errors.New(i18n.T(i18n.Default(), "error.agent.isDir", file))
	}
	if info.Mode()&0o111 == 0 {
		return errors.New(i18n.T(i18n.Default(), "error.agent.notExecutable", file))
	}
	return nil
}

// envValue returns the value of the first KEY= entry of env; ok is false
// when no such entry exists.
func envValue(env []string, key string) (string, bool) {
	prefix := key + "="
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, prefix); ok {
			return v, true
		}
	}
	return "", false
}
