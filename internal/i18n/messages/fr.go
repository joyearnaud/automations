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

	// error.state.<what>: the user-facing errors of internal/state, verbatim
	// from the package's former literals.
	"error.state.homeDir":                "dossier personnel introuvable",
	"error.state.runDirCreate":           "création du dossier des runs de « %s » impossible",
	"error.state.runDirClaim":            "création du dossier du run « %s » impossible",
	"error.state.runsRead":               "lecture des runs de « %s » impossible",
	"error.state.metaRead":               "méta du run « %s » de « %s » illisible",
	"error.state.metaCorrupt":            "méta du run « %s » de « %s » corrompue",
	"error.state.reportRead":             "lecture du rapport du run « %s » impossible",
	"error.state.journalRead":            "lecture du journal du run « %s » impossible",
	"error.state.deadPid":                "interrompue (pid mort)",
	"error.state.tickStateRead":          "tick.state illisible",
	"error.state.tickStateCorrupt":       "tick.state corrompu",
	"error.state.stateDirCreate":         "création du dossier d'état impossible",
	"error.state.automationStateRead":    "état de « %s » illisible",
	"error.state.automationStateCorrupt": "état de « %s » corrompu",
	"error.state.automationDirCreate":    "création du dossier de « %s » impossible",
	"error.state.rename":                 "renommage de « %s » vers « %s » impossible",
	"error.state.delete":                 "suppression de « %s » impossible",
	"error.state.deleteRun":              "suppression du run « %s » de « %s » impossible",
	"error.state.serialize":              "sérialisation de « %s » impossible",
	"error.state.write":                  "écriture de « %s » impossible",
	"error.state.renameIntoPlace":        "mise en place de « %s » impossible",
}
