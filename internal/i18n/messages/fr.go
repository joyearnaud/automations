package messages

// French holds the messages of the "fr" language — today's French, kept
// verbatim — with the same keys as English, grouped by prefix alike.
var French = map[string]string{
	// status.<code>: the run statuses, today's French, kept verbatim.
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

	// tui.key.<what>: the footer's key hints — the text of a hint and the
	// name of a special key a hint shows, verbatim.
	"tui.key.up":         "monter",
	"tui.key.down":       "descendre",
	"tui.key.left":       "jour préc.",
	"tui.key.right":      "jour suiv.",
	"tui.key.enter":      "entrée",
	"tui.key.report":     "rapport",
	"tui.key.run":        "lancer",
	"tui.key.toggle":     "(dés)activer",
	"tui.key.history":    "historique",
	"tui.key.agenda":     "agenda",
	"tui.key.graph":      "graphe",
	"tui.key.today":      "aujourd'hui",
	"tui.key.new":        "nouveau",
	"tui.key.edit":       "modifier",
	"tui.key.delete":     "supprimer",
	"tui.key.scroll":     "défiler",
	"tui.key.detail":     "détail",
	"tui.key.prevWeek":   "semaine préc.",
	"tui.key.nextWeek":   "semaine suiv.",
	"tui.key.prevWindow": "fenêtre préc.",
	"tui.key.nextWindow": "fenêtre suiv.",
	"tui.key.esc":        "échap",
	"tui.key.back":       "retour",
	"tui.key.quit":       "quitter",
	"tui.key.nextField":  "champ suivant",
	"tui.key.save":       "enregistrer",
	"tui.key.help":       "aide",
	"tui.key.keep":       "conserver",
	"tui.key.entry":      "entrée",
	"tui.key.grid":       "grille",
	"tui.key.helpOrEsc":  "ctrl+h ou échap",
	"tui.key.backToForm": "retour au formulaire",

	// tui.list.<what>: the list view — its title and the schedule cell of a
	// row; tui.noAutomations is the line saying the registry is empty,
	// verbatim.
	"tui.list.title":    "Automatisations",
	"tui.list.hourly":   "horaire",
	"tui.list.weekdays": "%02d:%02d (j)",
	"tui.noAutomations": "aucune automatisation",

	// tui.banner.<what>: the line warning that the clock looks stopped,
	// verbatim.
	"tui.banner.stopped":  "horloge arrêtée ? —",
	"tui.banner.noTick":   "aucun passage",
	"tui.banner.lastTick": "dernier passage : il y a %s",

	// tui.footer.<what>: the status line under the screen — the outcome of
	// the last action, a run in flight, and the refusal to quit meanwhile,
	// verbatim.
	"tui.footer.running":     "exécution en cours…",
	"tui.footer.quitRefused": "exécution en cours… — attendez la fin (ctrl-c pour abandonner)",
	"tui.footer.failed":      "✗ échec : %s",
	"tui.footer.completed":   "✓ exécutée en %s",
	"tui.footer.saved":       "%s enregistrée",
	"tui.footer.created":     "%s créée",
	"tui.footer.enabled":     "%s activée",
	"tui.footer.disabled":    "%s désactivée",
	"tui.footer.deleted":     "%s supprimée",

	// tui.detail.<what>: the detail pane — its labels, the values of its
	// flags, the schedule in words and the next slot relative to now, verbatim.
	"tui.detail.agent":        "agent %s · %s · %s",
	"tui.detail.state":        "état :",
	"tui.detail.enabled":      "activée",
	"tui.detail.disabled":     "désactivée",
	"tui.detail.model":        "modèle :",
	"tui.detail.folder":       "dossier :",
	"tui.detail.next":         "prochaine :",
	"tui.detail.today":        "aujourd'hui %s",
	"tui.detail.tomorrow":     "demain %s",
	"tui.detail.weekday":      "%s %s %s",
	"tui.detail.late":         " (en retard)",
	"tui.detail.precheck":     "pré-vérification :",
	"tui.detail.noPrecheck":   "aucune",
	"tui.detail.caffeinate":   "caffeinate :",
	"tui.detail.yes":          "oui",
	"tui.detail.no":           "non",
	"tui.detail.last":         "dernière :",
	"tui.detail.neverRun":     "∅ jamais exécutée",
	"tui.detail.verdict":      "verdict :",
	"tui.detail.report":       "rapport",
	"tui.detail.reportScroll": "rapport · ↑↓ défiler · tab liste",
	"tui.detail.hourly":       "chaque heure",
	"tui.detail.daily":        "quotidien %s",
	"tui.detail.weekdays":     "jours ouvrés %s",
	"tui.detail.weekly":       "chaque %s %s",

	// tui.history.<what>: the history view — its title, its column headers
	// and the names of the two triggers, verbatim.
	"tui.history.title":     "Historique — %s",
	"tui.history.id":        "identifiant",
	"tui.history.status":    "statut",
	"tui.history.trigger":   "déclencheur",
	"tui.history.duration":  "durée",
	"tui.history.empty":     "aucune exécution",
	"tui.history.scheduled": "planifiée",
	"tui.history.manual":    "manuelle",

	// tui.report.<what>: the report view and the lines that stand in for a
	// missing report — tui.report.outcome is a run's glyph, status and
	// error on one line — verbatim.
	"tui.report.title":      "Rapport — %s",
	"tui.report.unreadable": "Rapport illisible :",
	"tui.report.outcome":    "%s %s : %s",
	"tui.report.journal":    "journal :",
	"tui.report.missed":     "Exécution manquée : l'agent n'a pas été lancé, il n'y a pas de rapport.",
	"tui.report.running":    "Exécution en cours : le rapport n'est pas encore écrit.",

	// tui.agenda.<what>: the agenda view — its title, the lines of its detail
	// panel and the plural pairs of its summary (chosen with i18n.Count),
	// verbatim.
	"tui.agenda.title":           "Agenda — semaine %d · %s %s · %s",
	"tui.agenda.slots.one":       "%d slot dû",
	"tui.agenda.slots.other":     "%d slots dus",
	"tui.agenda.completed.one":   "%d réussi",
	"tui.agenda.completed.other": "%d réussis",
	"tui.agenda.failed.one":      "%d échec",
	"tui.agenda.failed.other":    "%d échecs",
	"tui.agenda.missed.one":      "%d manqué",
	"tui.agenda.missed.other":    "%d manqués",
	"tui.agenda.skipped.one":     "%d ignoré",
	"tui.agenda.skipped.other":   "%d ignorés",
	"tui.agenda.running.one":     "%d en cours",
	"tui.agenda.running.other":   "%d en cours",
	"tui.agenda.noRun":           "aucune exécution ce jour",
	"tui.agenda.noReport":        "cette entrée n'a pas de rapport",
	"tui.agenda.waiting":         "en attente",
	"tui.agenda.omitted":         "créneaux omis",
	"tui.agenda.others.one":      "… %d autre",
	"tui.agenda.others.other":    "… %d autres",
	"tui.agenda.noSlot":          "0 slot dû",

	// tui.graph.<what>: the graph view — its title, its two chart titles, its
	// stats lines and the rate of a row of its compact list, verbatim.
	"tui.graph.title":         "Graphe — %s → %s · %s",
	"tui.graph.successTitle":  "réussite / échec · %d j",
	"tui.graph.durationTitle": "durée · %d j",
	"tui.graph.success":       "réussite %d %% · %d j",
	"tui.graph.successNone":   "réussite — · 0 j",
	"tui.graph.duration":      "durée max %s · moyenne %s · %s",
	"tui.graph.noDuration":    "aucune durée",
	"tui.graph.runs.one":      "%d exécution",
	"tui.graph.runs.other":    "%d exécutions",
	"tui.graph.rate":          "%3d %% · %d j",

	// tui.openFailed: why the interface could not open, verbatim.
	"tui.openFailed": "ouverture de l'interface impossible",

	// confirm.<what>: the confirmation before deleting an automation, verbatim.
	"confirm.title": "Supprimer « %s » ?",
	"confirm.body":  "L'automatisation et l'historique de ses exécutions seront supprimés.",

	// form.label.<field>: the label of each field of the form, as the view
	// shows it and as a validation error names the field to fix, verbatim.
	"form.label.name":       "nom",
	"form.label.agent":      "agent",
	"form.label.model":      "modèle",
	"form.label.command":    "commande",
	"form.label.frequency":  "fréquence",
	"form.label.time":       "heure",
	"form.label.weekday":    "jour",
	"form.label.cron":       "cron",
	"form.label.timezone":   "fuseau",
	"form.label.folder":     "dossier",
	"form.label.grace":      "rattrapage (min)",
	"form.label.timeout":    "plafond (min)",
	"form.label.precheck":   "pré-vérification",
	"form.label.caffeinate": "caffeinate",
	"form.label.prompt":     "prompt",

	// form.option.<what>: how the frequency field shows each shape of the
	// schedule, verbatim; the value kept is the spec's keyword.
	"form.option.daily":    "quotidien",
	"form.option.weekdays": "jours ouvrés",
	"form.option.weekly":   "hebdomadaire",
	"form.option.hourly":   "horaire",
	"form.option.cron":     "cron",

	// form.title.<what>: the titles of the form — an edit, a creation and
	// the help of a field, verbatim.
	"form.title.edit": "Modification — %s",
	"form.title.new":  "Nouvelle automatisation",
	"form.title.help": "Aide — %s",

	// form.error.<what>: the refusals of the form itself — form.error.field
	// prefixes a validation error with the label of the field that caused
	// it — verbatim.
	"form.error.field":     "%s : %s",
	"form.error.number":    "%s : « %s » n'est pas un nombre entier",
	"form.error.noSlug":    "%s : le nom ne donne aucun slug (lettres et chiffres)",
	"form.error.slugTaken": "%s : le slug « %s » est déjà pris, changez le nom",

	// form.help.<what>: what the help of the form says of pi's and ante's
	// models, under the paragraph of the model field, verbatim.
	"form.help.modelsHeading":  "Modèles de pi sur cette machine (pi --list-models) :",
	"form.help.modelsLoading":  "liste des modèles…",
	"form.help.modelsFallback": "liste indisponible : pi --list-models",
	"form.help.anteCatalogue":  "voir le catalogue d'ante (ante catalog)",

	// form.help.<field>: the help of each field, in form order, verbatim
	// from the form's former literals; the comments above the English
	// texts say the code each paragraph is written from.
	"form.help.name": "Le nom montré dans la liste et en titre du détail ; obligatoire. À la création, il donne l'identifiant de l'automatisation, le nom de son fichier : minuscules, accents retirés, lettres et chiffres gardés, le reste remplacé par des tirets. Un nom sans lettre ni chiffre, ou dont l'identifiant est déjà pris, est refusé. À la modification, l'identifiant ne change pas. Exemple : Sauvegarde de documents, d'où « sauvegarde-de-documents ».",

	"form.help.agent": "Le programme qui exécute le prompt : pi (en mode non interactif, sans session enregistrée), ante (en mode non interactif, sa sortie en JSON dont le dernier message de l'assistant devient le rapport) ou command (une commande shell, voir « commande »). Le choix décide des champs qui comptent : « modèle » pour pi et ante, « commande » pour command. Exemple : pi.",

	"form.help.model": "L'identifiant « fournisseur/modèle » de l'agent, transmis tel quel par --model ; vide, l'agent prend son modèle par défaut. Compte pour pi et ante seulement : pour command, le formulaire l'efface. Rien n'est vérifié à l'enregistrement. Il est montré dans le détail de l'automatisation. Exemple : google/gemini-2.5-flash.",

	"form.help.command": "La commande shell exécutée par sh -c dans le dossier, avec AUTOMATION_PROMPT_FILE (le fichier du prompt) et AUTOMATION_SLUG dans l'environnement. Obligatoire pour command, ignorée pour pi et ante (le formulaire l'efface). Sa sortie standard est le rapport : vide, ou d'un code de sortie non nul, l'exécution échoue. Exemple : uptime.",

	"form.help.frequency": "La forme de la planification : quotidien (chaque jour à l'heure), jours ouvrés (du lundi au vendredi à l'heure), hebdomadaire (le jour choisi, à l'heure), horaire (à chaque heure pleine) ou cron (une expression cron). Les champs « heure », « jour » et « cron » ne comptent que pour les formes qui les utilisent. Exemple : quotidien, avec 09:00 en heure.",

	"form.help.time": "L'heure du passage, HH:MM sur deux chiffres, de 00:00 à 23:59 ; 9:00 est refusé. Pour quotidien, jours ouvrés et hebdomadaire ; ignorée pour horaire et cron. Évaluée dans le fuseau de l'automatisation. Exemple : 09:00.",

	"form.help.weekday": "Le jour de la semaine, de lundi à dimanche, choisi avec ← → ; la valeur écrite est mon, tue, wed, thu, fri, sat ou sun. Pour hebdomadaire seulement. Exemple : lun.",

	"form.help.cron": "Une expression cron à cinq champs (minute heure jour-du-mois mois jour-de-la-semaine), sans secondes ni descripteur, écrite telle quelle après « cron » dans le fichier. Pour la forme cron seulement ; évaluée dans le fuseau de l'automatisation. Exemple : 0 9 * * 1-5, du lundi au vendredi à 9 h.",

	"form.help.timezone": "Le fuseau horaire, un nom de la base IANA ; un nom inconnu est refusé. L'horaire y est évalué et le détail y affiche les dates ; le changer recalcule la prochaine exécution. Vide : l'heure de la machine. Exemple : Europe/Paris, la valeur proposée.",

	"form.help.folder": "Le dossier d'exécution de l'agent, de la commande et de la pré-vérification : un chemin absolu, où ~ désigne le dossier personnel ; un chemin relatif est refusé. Le dossier est créé s'il manque. Exemple : ~/projects/notes.",

	"form.help.grace": "Le délai, en minutes, pendant lequel une exécution manquée est rattrapée : passée l'heure prévue de plus de rattrapage + 1 minute (Mac éteint ou endormi), l'exécution est marquée manquée et la suivante est attendue ; sinon elle est lancée en retard, une seule fois pour les occurrences manquées. Un entier positif ou nul ; 0 ne rattrape que la minute prévue. Exemple : 720, soit 12 h, la valeur proposée.",

	"form.help.timeout": "La durée maximale, en minutes, d'une exécution planifiée ou manuelle : au-delà, le processus est arrêté et l'exécution marquée « délai dépassé ». Un entier d'au moins 1 ; la pré-vérification a son propre délai, 60 s par défaut, réglable dans le fichier (precheck_timeout_seconds). Exemple : 60, la valeur proposée.",

	"form.help.precheck": "Une commande shell exécutée par sh -c dans le dossier avant chaque exécution planifiée (jamais avant un lancement manuel) : code 0, l'exécution suit ; code non nul, erreur ou délai de 60 s par défaut dépassé (precheck_timeout_seconds, réglable dans le fichier), elle est sautée et marquée « pré-vérification négative ». Sa sortie va dans le journal de l'exécution. Vide : aucune. Exemple : test -d /Volumes/Backup.",

	"form.help.caffeinate": "Empêche la mise en veille pendant l'exécution via caffeinate -i -s (veille d'inactivité et réveil de maintenance sur secteur) et reporte les lancements planifiés tant que le capot est fermé sur batterie, dans la limite de « rattrapage (min) ». Sans droits administrateur, macOS ne maintient pas un MacBook éveillé capot fermé sur batterie. « non » désactive le blocage et le report. Exemple : oui, la valeur proposée.",

	"form.help.prompt": "La consigne donnée à l'agent, obligatoire, sur une ou plusieurs lignes (entrée ajoute une ligne) ; trois apostrophes consécutives et les retours chariot sont refusés. Transmis tel quel à pi ou ante ; pour command, écrit dans le fichier désigné par AUTOMATION_PROMPT_FILE. De ce rapport, la première ligne est le verdict (🟢, 🟡 ou 🔴) : elle s'affiche dans le détail et donne sa couleur à la coche de la ligne dans la liste. Demandez à l'agent de commencer par cette ligne. Exemple : Vérifie la sauvegarde de la nuit. Commence par une ligne 🟢, 🟡 ou 🔴, puis détaille.",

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
	"error.registry.slugReserved":         "identifiant « %s » réservé : preferences.toml contient la préférence de langue",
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
