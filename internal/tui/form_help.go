package tui

import (
	"strings"

	"github.com/joyearnaud/automations/internal/registry"
)

// modelSection is what follows the model paragraph given the agent chosen:
// for pi, its models once the lister answered, or the line saying they are
// coming or unavailable; for ante, a pointer to its catalogue; nothing for
// command, which ignores the model. models is what the lister answered, nil
// until then.
func (f *form) modelSection(models []string) string {
	switch f.text(fieldAgent) {
	case registry.AgentPi:
		switch {
		case models == nil && (f.helpModelsErr || f.lister == nil):
			return f.T("form.help.modelsFallback")
		case models == nil:
			return f.T("form.help.modelsLoading")
		case len(models) == 0:
			return ""
		}
		return f.T("form.help.modelsHeading") + "\n" + modelLines(models)
	case registry.AgentAnte:
		return f.T("form.help.anteCatalogue")
	}
	return ""
}

// modelIDs are the models in the lines of `pi --list-models`, "provider
// model …" a line: provider and model joined by a slash, the header and the
// blank lines left out. Never nil: an answer without a model is an empty
// list, which tells an unanswered one.
func modelIDs(lines []string) []string {
	ids := make([]string, 0, len(lines))
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 2 || (fields[0] == "provider" && fields[1] == "model") {
			continue
		}
		ids = append(ids, fields[0]+"/"+fields[1])
	}
	return ids
}

// modelLines lists the ids one provider a line, two spaces between them, in
// the order of the list: the help wraps each line at its width.
func modelLines(ids []string) string {
	var lines []string
	provider := ""
	for _, id := range ids {
		p, _, _ := strings.Cut(id, "/")
		if p != provider {
			lines, provider = append(lines, id), p
		} else {
			lines[len(lines)-1] += "  " + id
		}
	}
	return strings.Join(lines, "\n")
}
