// Package registry reads, validates, encodes and writes the automation
// registry: one TOML file per automation in the config directory
// (~/.config/automations by default, AUTOMATIONS_CONFIG_DIR otherwise).
//
// Error strings produced by this package are in the user's language through
// internal/i18n, the language being i18n.Default(). Wrapped errors from os,
// schedule or time keep the translated sentence first, with the original
// detail in parentheses.
package registry

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/schedule"
	"golang.org/x/text/unicode/norm"
)

// Agent kinds accepted in the agent field.
const (
	AgentPi      = "pi"
	AgentAnte    = "ante"
	AgentCommand = "command"
)

// Automation is one registry entry; it maps 1:1 to <slug>.toml.
type Automation struct {
	Slug                   string `toml:"-"`
	Name                   string `toml:"name"`
	Enabled                bool   `toml:"enabled"`
	Agent                  string `toml:"agent"`
	Model                  string `toml:"model"`
	Command                string `toml:"command"`
	Cwd                    string `toml:"cwd"`
	Schedule               string `toml:"schedule"`
	Timezone               string `toml:"timezone"`
	GraceMinutes           int    `toml:"grace_minutes"`
	TimeoutMinutes         int    `toml:"timeout_minutes"`
	Precheck               string `toml:"precheck"`
	PrecheckTimeoutSeconds int    `toml:"precheck_timeout_seconds"`
	Caffeinate             bool   `toml:"caffeinate"`
	Prompt                 string `toml:"prompt"`
}

// DefaultDir returns the registry directory: AUTOMATIONS_CONFIG_DIR when set,
// otherwise $HOME/.config/automations.
func DefaultDir() (string, error) {
	if d := os.Getenv("AUTOMATIONS_CONFIG_DIR"); d != "" {
		return d, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.registry.homeDir"), err)
	}
	return filepath.Join(home, ".config", "automations"), nil
}

// Slugify turns a human name into a filesystem slug: lowercase, accents
// stripped, runs of non letters/digits collapsed to one '-', trimmed. May
// return "" when nothing survives.
func Slugify(name string) string {
	decomposed := norm.NFKD.String(strings.ToLower(name))
	var b strings.Builder
	prevDash := true
	for _, r := range decomposed {
		if r >= 0x80 {
			continue // combining marks left over from the decomposition
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// ExpandPath expands a leading ~ to the home directory and requires the
// result to be absolute.
func ExpandPath(p string) (string, error) {
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.registry.homeDir"), err)
		}
		p = filepath.Join(home, strings.TrimPrefix(p, "~"))
	}
	if !filepath.IsAbs(p) {
		return "", errors.New(i18n.T(i18n.Default(), "error.registry.relativePath", p))
	}
	return p, nil
}

// ParsedSchedule parses the automation's schedule spec in the automation's
// own timezone, so Next is evaluated in the file's location, not time.Local.
func (a Automation) ParsedSchedule() (*schedule.Schedule, error) {
	loc, err := a.Location()
	if err != nil {
		return nil, err
	}
	s, err := schedule.Parse(a.Schedule, loc)
	if err != nil {
		return nil, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.registry.scheduleInvalid", a.Schedule), err)
	}
	return s, nil
}

// Location resolves the automation's timezone; empty means time.Local.
func (a Automation) Location() (*time.Location, error) {
	if a.Timezone == "" {
		return time.Local, nil
	}
	loc, err := time.LoadLocation(a.Timezone)
	if err != nil {
		return nil, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.registry.timezoneUnknown", a.Timezone), err)
	}
	return loc, nil
}

// slugRegexp accepts what Slugify produces: lowercase letters and digits
// separated by single dashes, never empty.
var slugRegexp = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Validate reports whether a is a complete, encodable automation: the slug
// is well-formed and not the reserved "preferences" (that file holds the
// language preference), the name and the agent's inputs are present, the
// prompt is checked against the two inputs that would break a TOML
// multi-line literal string (three consecutive apostrophes and \r), and the
// schedule must have a next occurrence.
func Validate(a Automation) error {
	if !slugRegexp.MatchString(a.Slug) {
		return errors.New(i18n.T(i18n.Default(), "error.registry.slugInvalid", a.Slug))
	}
	if a.Slug == "preferences" {
		return errors.New(i18n.T(i18n.Default(), "error.registry.slugReserved", a.Slug))
	}
	if a.Name == "" {
		return errors.New(i18n.T(i18n.Default(), "error.registry.nameRequired"))
	}
	switch a.Agent {
	case AgentPi, AgentAnte:
	case AgentCommand:
		if a.Command == "" {
			return errors.New(i18n.T(i18n.Default(), "error.registry.commandRequired"))
		}
	default:
		return errors.New(i18n.T(i18n.Default(), "error.registry.agentUnknown", a.Agent))
	}
	s, err := a.ParsedSchedule()
	if err != nil {
		return err
	}
	if s.Next(time.Now()).IsZero() {
		return errors.New(i18n.T(i18n.Default(), "error.registry.noOccurrence", a.Schedule))
	}
	if _, err := a.Location(); err != nil {
		return err
	}
	if a.GraceMinutes < 0 {
		return errors.New(i18n.T(i18n.Default(), "error.registry.graceNegative", a.GraceMinutes))
	}
	if a.TimeoutMinutes < 1 {
		return errors.New(i18n.T(i18n.Default(), "error.registry.timeoutMin", a.TimeoutMinutes))
	}
	if a.PrecheckTimeoutSeconds < 1 {
		return errors.New(i18n.T(i18n.Default(), "error.registry.precheckTimeoutMin", a.PrecheckTimeoutSeconds))
	}
	if a.Prompt == "" {
		return errors.New(i18n.T(i18n.Default(), "error.registry.promptRequired"))
	}
	if strings.Contains(a.Prompt, "'''") {
		return errors.New(i18n.T(i18n.Default(), "error.registry.promptTripleQuote"))
	}
	if strings.Contains(a.Prompt, "\r") {
		return errors.New(i18n.T(i18n.Default(), "error.registry.promptCarriageReturn"))
	}
	if _, err := ExpandPath(a.Cwd); err != nil {
		return err
	}
	return nil
}

// Store is the registry directory. The zero Store has no directory; set Dir.
type Store struct {
	Dir string
}

// Load reads and decodes <slug>.toml; the error satisfies
// errors.Is(err, fs.ErrNotExist) when the file is missing.
func (s Store) Load(slug string) (Automation, error) {
	data, err := os.ReadFile(filepath.Join(s.Dir, slug+".toml"))
	if err != nil {
		return Automation{}, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.registry.fileRead", slug), err)
	}
	a, err := Decode(slug, data)
	if err != nil {
		return Automation{}, err
	}
	return a, nil
}

// List decodes every *.toml file in the directory, sorted by slug, except
// preferences.toml: that file holds the user's language preference, read by
// the cli and never decoded as an automation, whatever it holds. A missing
// directory yields an empty list and a nil error; broken files are skipped
// and named in the joined error.
func (s Store) List() ([]Automation, error) {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.registry.dirRead", s.Dir), err)
	}
	var autos []Automation
	var errs []error
	for _, e := range entries {
		name := e.Name()
		if name == "preferences.toml" {
			continue
		}
		if e.IsDir() || !strings.HasSuffix(name, ".toml") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.Dir, name))
		if err != nil {
			errs = append(errs, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.registry.fileUnreadable", name), err))
			continue
		}
		a, err := Decode(strings.TrimSuffix(name, ".toml"), data)
		if err == nil {
			err = Validate(a)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.registry.fileError", name), err))
			continue
		}
		autos = append(autos, a)
	}
	sort.Slice(autos, func(i, j int) bool { return autos[i].Slug < autos[j].Slug })
	return autos, errors.Join(errs...)
}

// Save validates a and atomically writes <slug>.toml: temp file in Dir, then
// rename, final mode 0o644.
func (s Store) Save(a Automation) error {
	if err := Validate(a); err != nil {
		return err
	}
	data, err := Encode(a)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.registry.dirCreate", s.Dir), err)
	}
	tmp := filepath.Join(s.Dir, fmt.Sprintf(".%s.toml.tmp-%d", a.Slug, os.Getpid()))
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.registry.tmpWrite"), err)
	}
	if err := os.Rename(tmp, filepath.Join(s.Dir, a.Slug+".toml")); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.registry.rename"), err)
	}
	return nil
}

// Delete removes <slug>.toml; the error satisfies
// errors.Is(err, fs.ErrNotExist) when the file is missing.
func (s Store) Delete(slug string) error {
	if err := os.Remove(filepath.Join(s.Dir, slug+".toml")); err != nil {
		return fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.registry.delete", slug), err)
	}
	return nil
}
