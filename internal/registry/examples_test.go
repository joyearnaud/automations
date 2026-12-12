package registry_test

import (
	"path/filepath"
	"testing"

	"github.com/joyearnaud/automations/internal/registry"
)

// TestExamples_validate: each example loads and validates as the registry
// reads it — a reader copies one as is into ~/.config/automations/.
func TestExamples_validate(t *testing.T) {
	st := registry.Store{Dir: filepath.Join("..", "..", "examples")}
	for _, slug := range []string{"status", "inventory", "backup"} {
		a, err := st.Load(slug)
		if err != nil {
			t.Errorf("%s: %v", slug, err)
			continue
		}
		if err := registry.Validate(a); err != nil {
			t.Errorf("%s does not validate: %v", slug, err)
		}
		if !a.Enabled || a.Timezone == "" || a.Prompt == "" || a.GraceMinutes != 720 || a.TimeoutMinutes != 60 || !a.Caffeinate {
			t.Errorf("%s = %+v, want enabled, with a timezone, a prompt and the documented defaults", slug, a)
		}
	}
}

// TestExamples_listByTheStore: read the way the clock reads a registry, the
// three files come sorted by slug, each with the agent, the schedule and the
// precheck its comment announces.
func TestExamples_listByTheStore(t *testing.T) {
	list, err := (registry.Store{Dir: filepath.Join("..", "..", "examples")}).List()
	if err != nil || len(list) != 3 {
		t.Fatalf("List = %+v, %v", list, err)
	}
	for i, slug := range []string{"backup", "inventory", "status"} {
		if list[i].Slug != slug {
			t.Errorf("list[%d] = %s, want %s (sorted by slug)", i, list[i].Slug, slug)
		}
	}
	by := map[string]registry.Automation{}
	for _, a := range list {
		by[a.Slug] = a
	}
	if a := by["status"]; a.Agent != registry.AgentCommand || a.Command != "uptime; df -h / | tail -1" || a.Cwd != "~" || a.Schedule != "weekdays 09:00" || a.Precheck != "" {
		t.Errorf("status = %+v", a)
	}
	if a := by["inventory"]; a.Agent != registry.AgentPi || a.Model != "" || a.Command != "" || a.Cwd != "~/Downloads" || a.Schedule != "weekly mon 11:00" {
		t.Errorf("inventory = %+v", a)
	}
	if a := by["backup"]; a.Agent != registry.AgentCommand || a.Command != "rsync -a --delete ~/Documents/ /Volumes/Backup/Documents/" || a.Cwd != "~" || a.Schedule != "daily 23:00" || a.Precheck != "test -d /Volumes/Backup" {
		t.Errorf("backup = %+v", a)
	}
}
