package registry

import (
	"errors"
	"fmt"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/joyearnaud/automations/internal/i18n"
)

// Encode validates a then renders the fixed registry layout. Every field is
// written as a basic string (backslash and quote escaped, control characters
// as TOML escapes); the prompt is written as a multi-line literal string,
// which only works because Validate refuses three consecutive apostrophes and
// \r inside it.
func Encode(a Automation) ([]byte, error) {
	if err := Validate(a); err != nil {
		return nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "name = %s\n", tomlString(a.Name))
	fmt.Fprintf(&b, "enabled = %t\n", a.Enabled)
	fmt.Fprintf(&b, "agent = %s\n", tomlString(a.Agent))
	fmt.Fprintf(&b, "model = %s\n", tomlString(a.Model))
	fmt.Fprintf(&b, "command = %s\n", tomlString(a.Command))
	fmt.Fprintf(&b, "cwd = %s\n", tomlString(a.Cwd))
	fmt.Fprintf(&b, "schedule = %s\n", tomlString(a.Schedule))
	fmt.Fprintf(&b, "timezone = %s\n", tomlString(a.Timezone))
	fmt.Fprintf(&b, "grace_minutes = %d\n", a.GraceMinutes)
	fmt.Fprintf(&b, "timeout_minutes = %d\n", a.TimeoutMinutes)
	fmt.Fprintf(&b, "precheck = %s\n", tomlString(a.Precheck))
	fmt.Fprintf(&b, "precheck_timeout_seconds = %d\n", a.PrecheckTimeoutSeconds)
	fmt.Fprintf(&b, "caffeinate = %t\n", a.Caffeinate)
	fmt.Fprintf(&b, "\nprompt = '''\n%s'''\n", a.Prompt)
	return []byte(b.String()), nil
}

// Decode parses data into an Automation, applies the registry defaults for
// keys absent from the file and sets Slug. It does not Validate. A key the
// file holds that the registry has no field for — a typo such as
// timeout_minute — is an error naming the first of them: the file is then
// treated as any broken file, never run on the default in silence.
func Decode(slug string, data []byte) (Automation, error) {
	var a Automation
	md, err := toml.Decode(string(data), &a)
	if err != nil {
		return Automation{}, fmt.Errorf("%s (%w)", i18n.T(i18n.Default(), "error.registry.tomlUnreadable", slug), err)
	}
	if unknown := md.Undecoded(); len(unknown) > 0 {
		return Automation{}, errors.New(i18n.T(i18n.Default(), "error.registry.unknownKey", slug, unknown[0]))
	}
	present := make(map[string]bool, len(md.Keys()))
	for _, k := range md.Keys() {
		if len(k) == 1 {
			present[k[0]] = true
		}
	}
	if !present["enabled"] {
		a.Enabled = true
	}
	if !present["timezone"] {
		a.Timezone = "Europe/Paris"
	}
	if !present["grace_minutes"] {
		a.GraceMinutes = 720
	}
	if !present["timeout_minutes"] {
		a.TimeoutMinutes = 60
	}
	if !present["precheck_timeout_seconds"] {
		a.PrecheckTimeoutSeconds = 60
	}
	if !present["caffeinate"] {
		a.Caffeinate = true
	}
	a.Slug = slug
	return a, nil
}

// tomlString renders s as a TOML basic string.
func tomlString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\b':
			b.WriteString(`\b`)
		case '\t':
			b.WriteString(`\t`)
		case '\n':
			b.WriteString(`\n`)
		case '\f':
			b.WriteString(`\f`)
		case '\r':
			b.WriteString(`\r`)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&b, `\u%04X`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
