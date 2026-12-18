package messages

// French holds the messages of the "fr" language — today's French, kept
// verbatim — with the same keys as English, grouped by prefix alike.
var French = map[string]string{
	// status.<code>: the run statuses, state.StatusLabel verbatim.
	"status.completed":        "réussie",
	"status.failed":           "échec",
	"status.timeout":          "délai dépassé",
	"status.interrupted":      "interrompue",
	"status.skipped_precheck": "pré-vérification négative",
	"status.missed":           "manquée",
	"status.running":          "en cours",

	// tui.<view>.<what>: the agenda summary, a plural pair chosen with
	// i18n.Count.
	"tui.agenda.slots.one":   "%d slot dû",
	"tui.agenda.slots.other": "%d slots dus",
}
