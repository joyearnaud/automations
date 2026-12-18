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

	// error.state.<what>: the user-facing errors of internal/state, built
	// with i18n.Default() by the package.
	"error.state.homeDir":                "home directory not found",
	"error.state.runDirCreate":           "cannot create the runs directory of \"%s\"",
	"error.state.runDirClaim":            "cannot create the run directory \"%s\"",
	"error.state.runsRead":               "cannot read the runs of \"%s\"",
	"error.state.metaRead":               "meta of run \"%s\" of \"%s\" unreadable",
	"error.state.metaCorrupt":            "meta of run \"%s\" of \"%s\" corrupted",
	"error.state.reportRead":             "cannot read the report of run \"%s\"",
	"error.state.journalRead":            "cannot read the journal of run \"%s\"",
	"error.state.deadPid":                "interrupted (dead pid)",
	"error.state.tickStateRead":          "tick.state unreadable",
	"error.state.tickStateCorrupt":       "tick.state corrupted",
	"error.state.stateDirCreate":         "cannot create the state directory",
	"error.state.automationStateRead":    "state of \"%s\" unreadable",
	"error.state.automationStateCorrupt": "state of \"%s\" corrupted",
	"error.state.automationDirCreate":    "cannot create the directory of \"%s\"",
	"error.state.rename":                 "cannot rename \"%s\" to \"%s\"",
	"error.state.delete":                 "cannot delete \"%s\"",
	"error.state.deleteRun":              "cannot delete run \"%s\" of \"%s\"",
	"error.state.serialize":              "cannot serialize \"%s\"",
	"error.state.write":                  "cannot write \"%s\"",
	"error.state.renameIntoPlace":        "cannot put \"%s\" in place",
}
