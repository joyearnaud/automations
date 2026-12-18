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

	// error.registry.<what>: the user-facing errors of internal/registry,
	// verbatim from the package's former literals.
	"error.registry.homeDir":              "dossier personnel introuvable",
	"error.registry.relativePath":         "chemin « %s » relatif: un chemin absolu est requis",
	"error.registry.scheduleInvalid":      "planification « %s » invalide",
	"error.registry.timezoneUnknown":      "fuseau horaire « %s » inconnu",
	"error.registry.slugInvalid":          "identifiant « %s » invalide: lettres minuscules, chiffres et tirets uniquement",
	"error.registry.nameRequired":         "le nom est obligatoire",
	"error.registry.commandRequired":      "la commande est obligatoire pour l'agent « command »",
	"error.registry.agentUnknown":         "agent « %s » inconnu: choisir parmi pi, ante, command",
	"error.registry.noOccurrence":         "planification « %s »: aucune occurrence future",
	"error.registry.graceNegative":        "grace_minutes doit être positif ou nul: %d",
	"error.registry.timeoutMin":           "timeout_minutes doit être au moins 1: %d",
	"error.registry.precheckTimeoutMin":   "precheck_timeout_seconds doit être au moins 1: %d",
	"error.registry.promptRequired":       "le prompt est obligatoire",
	"error.registry.promptTripleQuote":    "le prompt ne doit pas contenir trois apostrophes consécutives",
	"error.registry.promptCarriageReturn": "le prompt ne doit pas contenir de retour chariot",
	"error.registry.fileRead":             "fichier « %s.toml »",
	"error.registry.fileUnreadable":       "fichier « %s »: lecture impossible",
	"error.registry.fileError":            "fichier « %s »",
	"error.registry.dirRead":              "lecture du dossier « %s » impossible",
	"error.registry.dirCreate":            "création du dossier « %s » impossible",
	"error.registry.tmpWrite":             "écriture du fichier temporaire impossible",
	"error.registry.rename":               "mise en place du fichier impossible",
	"error.registry.delete":               "suppression de « %s » impossible",
	"error.registry.tomlUnreadable":       "fichier « %s »: TOML illisible",
	"error.registry.unknownKey":           "fichier « %s »: clé inconnue « %s »",

	// error.agent.<what>: the user-facing errors of internal/agent, verbatim
	// from the package's former literals.
	"error.agent.unknown":       "agent « %s » inconnu: choisir parmi pi, ante, command",
	"error.agent.notFound":      "« %s » introuvable ou non exécutable dans le PATH",
	"error.agent.isDir":         "%s est un répertoire",
	"error.agent.notExecutable": "%s n'est pas exécutable",

	// error.power.<what>: the user-facing errors of internal/power, verbatim
	// from the package's former literals.
	"error.power.caffeinate":            "caffeinate impossible",
	"error.power.caffeinate.invalidPid": "caffeinate impossible (pid invalide)",
	"error.power.probeTimeout":          "%s : délai de garde dépassé",
	"error.power.probeCancelled":        "%s : appel annulé (%s)",
	"error.power.probeFailed":           "%s a échoué (%s)",

	// error.notify.<what>: the user-facing errors of internal/notify, verbatim
	// from the package's former literals — the osascript poster and the
	// helper app.
	"error.notify.timeout":               "osascript: délai de garde de %s dépassé",
	"error.notify.cancelled":             "osascript: appel annulé (%s)",
	"error.notify.failed":                "osascript a échoué (%s)",
	"error.notify.helperAppMissing":      "notificateur: application absente",
	"error.notify.helperStatusFile":      "notificateur: fichier d'état impossible (%s)",
	"error.notify.helperTimeout":         "notificateur: délai de garde de %s dépassé",
	"error.notify.helperCancelled":       "notificateur: appel annulé (%s)",
	"error.notify.helperFailed":          "notificateur a échoué (%s)",
	"error.notify.helperResponseMissing": "notificateur: réponse de l'application introuvable (%s)",
	"error.notify.emptyRefusal":          "refus sans message",

	// notify.<what>: localized text of internal/notify that is not an error
	// — the usage description of the helper app, the sentence macOS shows
	// the user in the consent dialog of its Apple event.
	"notify.helper.usageDescription": "Automation ouvre une fenêtre Ghostty sur l'interface au clic sur une notification.",
}
