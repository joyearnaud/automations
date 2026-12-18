package messages

// English holds the messages of the "en" language, grouped by prefix.
var English = map[string]string{
	// status.<code>: the run statuses, state.StatusLabel's English.
	"status.completed":        "completed",
	"status.failed":           "failed",
	"status.timeout":          "timed out",
	"status.interrupted":      "interrupted",
	"status.skipped_precheck": "precheck negative",
	"status.missed":           "missed",
	"status.running":          "running",

	// tui.<view>.<what>: the agenda summary, a plural pair chosen with
	// i18n.Count.
	"tui.agenda.slots.one":   "%d slot due",
	"tui.agenda.slots.other": "%d slots due",
}
