package agent_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/joyearnaud/automations/internal/agent"
	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/registry"
)

func TestBuild_pi(t *testing.T) {
	a := registry.Automation{Slug: "x", Agent: "pi", Model: "zai/glm-5.3-flash", Prompt: "P"}
	p, err := agent.Build(a, "/r/prompt.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(p.Argv, "\x00"), "pi\x00-p\x00--no-session\x00--model\x00zai/glm-5.3-flash\x00P"; got != want {
		t.Errorf("Argv = %q, want %q", got, want)
	}
	if p.StdoutFile != "report.md" {
		t.Errorf("StdoutFile = %q, want report.md", p.StdoutFile)
	}
	if strings.Contains(strings.Join(p.Env, "\n"), "AUTOMATION_PROMPT_FILE") {
		t.Error("pi plan carries the command-agent variables")
	}
	a.Model = ""
	p, _ = agent.Build(a, "/r/prompt.txt")
	if got, want := strings.Join(p.Argv, "\x00"), "pi\x00-p\x00--no-session\x00P"; got != want {
		t.Errorf("Argv without model = %q", got)
	}
}

func TestBuild_ante(t *testing.T) {
	a := registry.Automation{Slug: "x", Agent: "ante", Model: "m", Prompt: "P"}
	p, _ := agent.Build(a, "/r/prompt.txt")
	if got, want := strings.Join(p.Argv, "\x00"), "ante\x00-p\x00P\x00--output-format\x00json\x00--model\x00m"; got != want {
		t.Errorf("Argv = %q, want %q", got, want)
	}
	if p.StdoutFile != "output.json" {
		t.Errorf("StdoutFile = %q, want output.json", p.StdoutFile)
	}
}

func TestBuild_command(t *testing.T) {
	a := registry.Automation{Slug: "x", Agent: "command", Command: "echo \"$(cat \"$AUTOMATION_PROMPT_FILE\")\"", Prompt: "P"}
	p, err := agent.Build(a, "/r/prompt.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(p.Argv, "\x00"), "sh\x00-c\x00"+a.Command; got != want {
		t.Errorf("Argv = %q", got)
	}
	if p.StdoutFile != "report.md" {
		t.Errorf("StdoutFile = %q, want report.md", p.StdoutFile)
	}
	env := strings.Join(p.Env, "\n")
	if !strings.Contains(env, "AUTOMATION_PROMPT_FILE=/r/prompt.txt\n") && !strings.HasSuffix(env, "AUTOMATION_PROMPT_FILE=/r/prompt.txt") {
		t.Errorf("AUTOMATION_PROMPT_FILE missing in:\n%s", env)
	}
	if !strings.Contains(env, "AUTOMATION_SLUG=x") {
		t.Error("AUTOMATION_SLUG missing")
	}
}

func TestBuild_unknownAgent(t *testing.T) {
	if _, err := agent.Build(registry.Automation{Agent: "claude"}, ""); err == nil {
		t.Error("unknown agent accepted")
	}
}

func TestExtractReport(t *testing.T) {
	raw, err := os.ReadFile("testdata/ante-ok.json")
	if err != nil {
		t.Fatal(err)
	}
	// Two assistant messages: the report is the last one, "ok" after "Je vérifie.".
	if !strings.Contains(string(raw), `"AgentMessage":"Je vérifie."`) {
		t.Fatal("the fixture must hold an earlier assistant message")
	}
	if got := strings.TrimSpace(string(agent.ExtractReport("ante", raw))); got != "ok" {
		t.Errorf("ExtractReport(ante) = %q, want %q", got, "ok")
	}
	if got := agent.ExtractReport("pi", []byte("x")); string(got) != "x" {
		t.Error("pi must be identity")
	}
	if got := agent.ExtractReport("ante", []byte("not json")); string(got) != "not json" {
		t.Error("unparseable ante output must be kept raw")
	}
}

// TestPrepareEnv works in a HOME of its own, holding .pi/agent/bin and bin
// but neither the shims of mise nor .ante/bin: only the directories that
// exist join PATH — the system ones first, then those of the home, then
// the inherited entries — and nothing is assumed of the machine.
func TestPrepareEnv(t *testing.T) {
	home := t.TempDir()
	for _, rel := range []string{".pi/agent/bin", "bin"} {
		if err := os.MkdirAll(filepath.Join(home, rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var want []string
	for _, dir := range []string{"/opt/homebrew/bin", "/usr/local/bin"} {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			want = append(want, dir)
		}
	}
	want = append(want, filepath.Join(home, ".pi/agent/bin"), filepath.Join(home, "bin"), "/usr/bin", "/bin")

	env := agent.PrepareEnv([]string{"HOME=" + home, "PATH=/usr/bin:/bin", "OTHER=1"})
	if len(env) != 3 || env[0] != "PATH="+strings.Join(want, ":") || env[1] != "HOME="+home || env[2] != "OTHER=1" {
		t.Errorf("env = %q, want PATH = %q first, then HOME and the other entries unchanged", env, strings.Join(want, ":"))
	}
	// Without an inherited PATH, the inherited one is /usr/bin:/bin.
	env = agent.PrepareEnv([]string{"HOME=" + home, "OTHER=1"})
	if len(env) != 3 || env[0] != "PATH="+strings.Join(want, ":") {
		t.Errorf("env without a PATH = %q", env)
	}
}

// Resolve searches the PATH of the environment it is given, as launchd
// requires; a binary nowhere is named in the error.
func TestResolve(t *testing.T) {
	env := agent.PrepareEnv([]string{"HOME=" + t.TempDir(), "PATH=/usr/bin:/bin"})
	if got, err := agent.Resolve("sh", env); err != nil || got != "/bin/sh" {
		t.Errorf("Resolve(sh) = %q, %v; want /bin/sh", got, err)
	}
	if _, err := agent.Resolve("definitely-missing-xyz", env); err == nil || !strings.Contains(err.Error(), "definitely-missing-xyz") {
		t.Errorf("Resolve error = %v, want it to name the binary", err)
	}
}

// TestFrenchMessages asserts the user-facing strings of the package once,
// in French; every other test of the package asserts English.
func TestFrenchMessages(t *testing.T) {
	i18n.SetDefault(i18n.French)
	t.Cleanup(func() { i18n.SetDefault(i18n.English) })
	_, err := agent.Build(registry.Automation{Agent: "zzz"}, "")
	if err == nil || err.Error() != "agent « zzz » inconnu: choisir parmi pi, ante, command" {
		t.Errorf("Build = %v", err)
	}
	if _, err := agent.Resolve("nope-xyz", nil); err == nil || err.Error() != "« nope-xyz » introuvable ou non exécutable dans le PATH" {
		t.Errorf("Resolve = %v", err)
	}
}
