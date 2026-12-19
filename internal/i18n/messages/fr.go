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

	// cli.<what>: the usage, today's French, kept verbatim.
	"cli.usage": `Usage : automation <commande> [arguments]

Commandes :
  (sans argument)                             ouvre l'interface texte
  list                                        tableau des automatisations
  run <slug>                                  lance maintenant et affiche le rapport
  runs <slug>                                 historique des exécutions, la plus récente d'abord
  report <slug> [id]                          affiche le rapport d'une exécution (la dernière sans id)
  prune <slug> --keep N | --older-than JOURS  supprime les anciens runs, jamais le plus récent
  enable <slug>                               active l'automatisation
  disable <slug>                              désactive l'automatisation
  install                                     charge l'horloge dans launchd
  uninstall                                   décharge l'horloge de launchd
  version                                     affiche la version installée
  notify                                      envoie une notification de test et dit quoi vérifier si rien n'apparaît
  execute <slug> [--trigger schedule|manual]  exécute une automatisation sans interface
  tick                                        un passage de l'horloge (utilisé par launchd)
  help                                        cette aide
`,

	// cli.execute.<what>: the argument errors of execute, verbatim.
	"cli.execute.unknownTrigger": "déclencheur « %s » inconnu: choisir schedule ou manual",
	"cli.execute.unexpectedArgs": "arguments inattendus: %s",

	// cli.version.<what>: what version prints of a build the Go toolchain
	// stamped no version into, verbatim.
	"cli.version.development": "développement",
	"cli.version.revision":    "%s (%s)",
	"cli.version.modified":    "%s (%s modifié)",

	// cli.enable / cli.disable.<what>: the line a toggle prints once the
	// registry file is rewritten, verbatim.
	"cli.enable.done":  "%s activée",
	"cli.disable.done": "%s désactivée",

	// cli.install.<what>: what install prints, and the refusals of the plist
	// generation, of launchctl and of the notifier build it warns about,
	// verbatim from the package's former literals.
	"cli.install.installed":            "horloge installée",
	"cli.install.plistGenerated":       "plist généré : %s — ajustable à la main",
	"cli.install.notifierInstalled":    "notificateur installé : %s",
	"cli.install.notifierUnavailable":  "notificateur indisponible (%v) : les notifications gardent l'identité d'osascript",
	"cli.install.binaryPath":           "chemin du binaire introuvable (%v)",
	"cli.install.homeDir":              "dossier personnel introuvable (%v)",
	"cli.install.plistWrite":           "écriture du plist « %s » impossible (%v)",
	"cli.install.stateDirCreate":       "création du dossier d'état « %s » impossible (%v)",
	"cli.install.loadRefused":          "chargement de l'horloge refusé par launchctl (%s)",
	"cli.install.loadRefusedNoRestart": "chargement de l'horloge refusé par launchctl (%s), redémarrage impossible (%s)",
	"cli.install.write":                "écriture de « %s » impossible (%v)",
	"cli.install.writeApp":             "écriture de l'application impossible (%v)",
	"cli.install.swiftcFailed":         "swiftc a échoué (%s)",
	"cli.install.codesignFailed":       "codesign a échoué (%s)",
	"cli.install.register":             "enregistrement de « %s » impossible (%s)",

	// cli.uninstall.<what>: what uninstall prints and the refusal of
	// launchctl, verbatim.
	"cli.uninstall.uninstalled":   "horloge désinstallée",
	"cli.uninstall.alreadyAbsent": "horloge déjà absente",
	"cli.uninstall.unloadRefused": "déchargement de l'horloge refusé par launchctl (%s)",

	// cli.list.<what>: the table of list — its header, the oui/non of the
	// enabled column and the line naming a broken registry file, verbatim.
	"cli.list.header":      "SLUG  NOM  AGENT  HORAIRE  ACTIVÉE  PROCHAINE  DERNIER",
	"cli.list.yes":         "oui",
	"cli.list.no":          "non",
	"cli.list.invalidFile": "fichier invalide: %v",

	// cli.runs.<what>: the trigger column of runs, the labels of the
	// interface; the status column reads status.<code>.
	"cli.runs.trigger.manual":   "manuelle",
	"cli.runs.trigger.schedule": "planifiée",

	// cli.report.<what>: the refusals of report, verbatim.
	"cli.report.noRun": "aucune exécution de « %s » à afficher",

	// cli.notify.<what>: the test notification notify posts and its
	// confirmation, its refusal, and the two help texts that follow the
	// confirmation — what to look at when no banner appeared, for the
	// osascript notifier and for the notifier app — verbatim.
	"cli.notify.subtitle": "notification de test",
	"cli.notify.message":  "Les notifications des exécutions planifiées arriveront comme celle-ci.",
	"cli.notify.sent":     "notification de test envoyée",
	"cli.notify.failed":   "notification impossible (%v)",
	"cli.notify.scriptEditorHelp": `Si la bannière n'apparaît pas, ouvrez le Centre de notifications
(cliquez sur l'heure dans la barre des menus) :
  • elle y est, sans bannière ni son : un mode de concentration la met en
    sourdine. Dans Réglages Système → Concentration, ajoutez « Éditeur de
    script » aux applications autorisées du mode actif, ou désactivez ce
    mode.
  • elle n'y est pas : « Éditeur de script » n'est pas autorisé à envoyer
    des notifications, et macOS ne le demande jamais pour osascript.
    Exécutez une fois « display notification "Bonjour" » dans Éditeur de
    script, puis autorisez « Éditeur de script » dans Réglages Système →
    Notifications.
Pour que la bannière reste à l'écran, choisissez « Alertes » pour « Éditeur
de script » dans Réglages Système → Notifications.
Si vous cliquez sur la bannière ou sur « Afficher », macOS ouvre « Éditeur de
script », l'application à laquelle il attribue la notification, sur sa
fenêtre d'ouverture : il n'y a rien à y choisir, fermez-la.
Pour que le clic ouvre le terminal sur l'interface d'automation, lancez
« automation install » : il compile le notificateur « Automation » qui
poste alors les bannières.`,
	"cli.notify.helperHelp": `Si la bannière n'apparaît pas, ouvrez le Centre de notifications
(cliquez sur l'heure dans la barre des menus) :
  • elle y est, sans bannière ni son : un mode de concentration la met en
    sourdine. Dans Réglages Système → Concentration, ajoutez « Automation »
    aux applications autorisées du mode actif, ou désactivez ce mode.
  • elle n'y est pas : « Automation » n'est pas autorisé à envoyer des
    notifications. Autorisez-le dans Réglages Système → Notifications.
Pour que la bannière reste à l'écran, choisissez « Alertes » pour
« Automation » dans Réglages Système → Notifications.
Un clic sur la bannière ou sur « Afficher » ouvre le terminal par défaut,
celui que macOS associe aux fichiers .command, sur l'interface d'automation.`,

	// tui.<view>.<what>: the agenda summary, a plural pair chosen with
	// i18n.Count.
	"tui.agenda.slots.one":   "%d slot dû",
	"tui.agenda.slots.other": "%d slots dus",

	// runner.<what>: the refusals before a run and the outcomes the runner
	// writes to meta.json's error, in the runner's language (SetLanguage) —
	// today's French, kept verbatim.
	"runner.alreadyRunning":     "exécution de « %s » déjà en cours",
	"runner.warning":            "avertissement : %s",
	"runner.timeout":            "plafond de %d min atteint",
	"runner.cancelled":          "annulée",
	"runner.exitCode":           "code de sortie %d",
	"runner.emptyReport":        "rapport vide",
	"runner.precheckTimeout":    "pré-vérification: plafond de %d s atteint",
	"runner.precheckFailed":     "pré-vérification: %s",
	"runner.precheckExit":       "pré-vérification: code de sortie %d",
	"runner.executableNotFound": "exécutable actuel introuvable",
	"runner.launch":             "lancement de « %s » impossible",

	// io.<what>: the file failures of a run and of the spawner, shared by
	// runner.go and tick.go — today's French, kept verbatim.
	"io.write": "écriture de « %s » impossible",
	"io.read":  "lecture de « %s » impossible",
	"io.open":  "ouverture de « %s » impossible",
	"io.mkdir": "création du dossier « %s » impossible",

	// tick.<what>: the launchd.log lines of one tick pass — today's French,
	// kept verbatim.
	"tick.invalidFile":    "fichier invalide: %v",
	"tick.powerCheck":     "vérification alimentation impossible (%v)",
	"tick.noOccurrence":   "horaire sans prochaine occurrence",
	"tick.missedDetail":   "%s de retard, délai %s",
	"tick.missedReason":   "manquée : %s",
	"tick.missed":         "manquée (%s)",
	"tick.alreadyRunning": "exécution déjà en cours",
	"tick.deferred":       "reportée (capot fermé sur batterie, planifiée %s)",
	"tick.launched":       "lancée (planifiée %s, %s de retard)",
	"tick.notifyFailed":   "notification impossible (%v)",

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

	// notify.<what>: localized text that is not an error — the runner's
	// notification banners (notify.<event>.<subtitle|message> and the agent
	// label) and the usage description of internal/notify's helper app, the
	// sentence macOS shows the user in the consent dialog of its Apple event.
	"notify.start.subtitle":          "exécution lancée à %s",
	"notify.start.message":           "%s · au plus %d min",
	"notify.missed.subtitle":         "créneau manqué",
	"notify.missed.message":          "prévue le %s à %s · %s de retard",
	"notify.missed.grace":            ", délai de rattrapage %s",
	"notify.agent.command":           "commande shell",
	"notify.agent.pi":                "agent pi",
	"notify.agent.other":             "agent %s",
	"notify.helper.usageDescription": "Automation ouvre une fenêtre Ghostty sur l'interface au clic sur une notification.",
}
