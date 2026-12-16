package tui

import (
	"strings"

	bkey "github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

// viewConfirm asks whether the confirmed automation should be deleted, and
// what goes with it.
func viewConfirm(m *model) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(rule("Supprimer « "+m.confirmName()+" » ?", max(m.width-2, 20))) + "\n")
	b.WriteString("L'automatisation et l'historique de ses exécutions seront supprimés.\n\n")
	b.WriteString(m.footer())
	return b.String()
}

// confirmName is the name of the automation the confirm view asks about;
// its slug when it is no longer listed.
func (m *model) confirmName() string {
	for _, a := range m.items {
		if a.Slug == m.confirmSlug {
			return a.Name
		}
	}
	return m.confirmSlug
}

// confirmKey answers the question: y deletes, n and escape keep it and
// return to the view the question was asked from.
func (m *model) confirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case bkey.Matches(msg, keys.Confirm):
		return m.deleteConfirmed()
	case bkey.Matches(msg, keys.Refuse), bkey.Matches(msg, keys.Back):
		m.closeConfirm()
	}
	return m, nil
}

// closeConfirm drops the question and returns to the view it was asked
// from, the list by default.
func (m *model) closeConfirm() {
	from := m.confirmFrom
	m.confirmSlug, m.mode, m.confirmFrom = "", from, modeList
}

// deleteConfirmed removes the confirmed automation from the registry, then
// its state with its runs, and reloads with the selection clamped; a
// failure is reported and stops there. The view the question was asked from
// returns once it is answered.
func (m *model) deleteConfirmed() (tea.Model, tea.Cmd) {
	slug, name := m.confirmSlug, m.confirmName()
	m.closeConfirm()
	if err := m.act.Delete(slug); err != nil {
		return m, func() tea.Msg { return actionErrMsg{err} }
	}
	if err := m.act.DeleteState(slug); err != nil {
		return m, func() tea.Msg { return actionErrMsg{err} }
	}
	m.reload()
	m.status = name + " supprimée"
	return m, nil
}
