package messages

// English holds the messages of the "en" language, grouped by prefix.
var English = map[string]string{
	// status.<code>: the run statuses' English.
	"status.completed":        "completed",
	"status.failed":           "failed",
	"status.timeout":          "timed out",
	"status.interrupted":      "interrupted",
	"status.skipped_precheck": "precheck negative",
	"status.missed":           "missed",
	"status.running":          "running",

	// cli.<what>: the usage, which cli.usageText repeats for the docs
	// script (a test pins the equality).
	"cli.usage": `Usage: automation <command> [arguments]

Commands:
  (no argument)                               opens the text interface
  list                                        table of the automations
  run <slug>                                  runs now and prints the report
  runs <slug>                                 run history, the most recent first
  report <slug> [id]                          prints the report of a run (the latest without id)
  prune <slug> --keep N | --older-than DAYS   deletes the old runs, never the most recent
  enable <slug>                               enables the automation
  disable <slug>                              disables the automation
  install                                     loads the clock into launchd
  uninstall                                   unloads the clock from launchd
  version                                     prints the installed version
  notify                                      sends a test notification and says what to check if nothing appears
  execute <slug> [--trigger schedule|manual]  runs an automation without the interface
  tick                                        one pass of the clock (used by launchd)
  help                                        this help
`,

	// cli.execute.<what>: the argument errors of execute.
	"cli.execute.unknownTrigger": "unknown trigger \"%s\": choose schedule or manual",
	"cli.execute.unexpectedArgs": "unexpected arguments: %s",

	// cli.version.<what>: what version prints of a build the Go toolchain
	// stamped no version into — the development version, alone or followed
	// by the commit (marked modified on a dirty tree).
	"cli.version.development": "development",
	"cli.version.revision":    "%s (%s)",
	"cli.version.modified":    "%s (%s modified)",

	// cli.enable / cli.disable.<what>: the line a toggle prints once the
	// registry file is rewritten.
	"cli.enable.done":  "%s enabled",
	"cli.disable.done": "%s disabled",

	// cli.install.<what>: what install prints, and the refusals of the plist
	// generation, of launchctl and of the notifier build it warns about.
	"cli.install.installed":            "clock installed",
	"cli.install.plistGenerated":       "plist generated: %s — editable by hand",
	"cli.install.notifierInstalled":    "notifier installed: %s",
	"cli.install.notifierUnavailable":  "notifier unavailable (%v): the notifications keep the identity of osascript",
	"cli.install.binaryPath":           "binary path not found (%v)",
	"cli.install.homeDir":              "home directory not found (%v)",
	"cli.install.plistWrite":           "cannot write the plist \"%s\" (%v)",
	"cli.install.stateDirCreate":       "cannot create the state directory \"%s\" (%v)",
	"cli.install.loadRefused":          "loading the clock refused by launchctl (%s)",
	"cli.install.loadRefusedNoRestart": "loading the clock refused by launchctl (%s), cannot restart (%s)",
	"cli.install.write":                "cannot write \"%s\" (%v)",
	"cli.install.writeApp":             "cannot write the application (%v)",
	"cli.install.swiftcFailed":         "swiftc failed (%s)",
	"cli.install.codesignFailed":       "codesign failed (%s)",
	"cli.install.register":             "cannot register \"%s\" (%s)",

	// cli.uninstall.<what>: what uninstall prints and the refusal of
	// launchctl.
	"cli.uninstall.uninstalled":   "clock uninstalled",
	"cli.uninstall.alreadyAbsent": "clock already absent",
	"cli.uninstall.unloadRefused": "unloading the clock refused by launchctl (%s)",

	// cli.list.<what>: the table of list — its header, the yes/no of the
	// enabled column and the line naming a broken registry file.
	"cli.list.header":      "SLUG  NAME  AGENT  SCHEDULE  ENABLED  NEXT  LAST",
	"cli.list.yes":         "yes",
	"cli.list.no":          "no",
	"cli.list.invalidFile": "invalid file: %v",

	// cli.report.<what>: the refusals of report.
	"cli.report.noRun": "no run of \"%s\" to display",

	// cli.notify.<what>: the test notification notify posts and its
	// confirmation, its refusal, and the two help texts that follow the
	// confirmation — what to look at when no banner appeared, for the
	// osascript notifier and for the notifier app.
	"cli.notify.subtitle": "test notification",
	"cli.notify.message":  "The notifications of the scheduled runs will arrive like this one.",
	"cli.notify.sent":     "test notification sent",
	"cli.notify.failed":   "notification failed (%v)",
	"cli.notify.scriptEditorHelp": `If the banner does not appear, open Notification Center
(click the time in the menu bar):
  • it is there, without banner or sound: a Focus mode mutes it. In
    System Settings → Focus, add "Script Editor" to the allowed apps of the
    active mode, or turn that mode off.
  • it is not there: "Script Editor" is not allowed to send notifications,
    and macOS never asks for osascript. Run 'display notification "Hello"' once in
    Script Editor, then allow "Script Editor" in System Settings →
    Notifications.
To keep the banner on screen, choose "Alerts" for "Script Editor" in System
Settings → Notifications.
If you click the banner or on "Show", macOS opens "Script Editor", the app
it attributes the notification to, on its opening panel: there is nothing to
pick there, close it.
For the click to open the terminal on the automation interface, run
"automation install": it compiles the "Automation" notifier, which then
posts the banners.`,
	"cli.notify.helperHelp": `If the banner does not appear, open Notification Center
(click the time in the menu bar):
  • it is there, without banner or sound: a Focus mode mutes it. In
    System Settings → Focus, add "Automation" to the allowed apps of the
    active mode, or turn that mode off.
  • it is not there: "Automation" is not allowed to send notifications.
    Allow it in System Settings → Notifications.
To keep the banner on screen, choose "Alerts" for "Automation" in System
Settings → Notifications.
A click on the banner or on "Show" opens the default terminal, the one macOS
associates with .command files, on the automation interface.`,

	// tui.key.<what>: the footer's key hints — the text of a hint
	// (tui.key.up: monter) and the name of a special key a hint shows
	// (tui.key.enter: entrée).
	"tui.key.up":         "up",
	"tui.key.down":       "down",
	"tui.key.left":       "prev day",
	"tui.key.right":      "next day",
	"tui.key.enter":      "enter",
	"tui.key.report":     "report",
	"tui.key.run":        "run",
	"tui.key.toggle":     "toggle",
	"tui.key.history":    "history",
	"tui.key.agenda":     "agenda",
	"tui.key.graph":      "graph",
	"tui.key.today":      "today",
	"tui.key.new":        "new",
	"tui.key.edit":       "edit",
	"tui.key.delete":     "delete",
	"tui.key.scroll":     "scroll",
	"tui.key.detail":     "detail",
	"tui.key.prevWeek":   "prev week",
	"tui.key.nextWeek":   "next week",
	"tui.key.prevWindow": "prev window",
	"tui.key.nextWindow": "next window",
	"tui.key.esc":        "esc",
	"tui.key.back":       "back",
	"tui.key.quit":       "quit",
	"tui.key.nextField":  "next field",
	"tui.key.save":       "save",
	"tui.key.help":       "help",
	"tui.key.keep":       "keep",
	"tui.key.entry":      "entry",
	"tui.key.grid":       "grid",
	"tui.key.helpOrEsc":  "ctrl+h or esc",
	"tui.key.backToForm": "back to the form",

	// tui.list.<what>: the list view — its title and the schedule cell of a
	// row; tui.noAutomations is the line saying the registry is empty.
	"tui.list.title":    "Automations",
	"tui.list.hourly":   "hourly",
	"tui.list.weekdays": "%02d:%02d (d)",
	"tui.noAutomations": "no automations",

	// tui.banner.<what>: the line warning that the clock looks stopped.
	"tui.banner.stopped":  "clock stopped? —",
	"tui.banner.noTick":   "no tick yet",
	"tui.banner.lastTick": "last tick: %s ago",

	// tui.footer.<what>: the status line under the screen — the outcome of
	// the last action, a run in flight, and the refusal to quit meanwhile.
	"tui.footer.running":     "run in progress…",
	"tui.footer.quitRefused": "run in progress… — wait for its end (ctrl-c to abandon)",
	"tui.footer.failed":      "✗ failed: %s",
	"tui.footer.completed":   "✓ ran in %s",
	"tui.footer.saved":       "%s saved",
	"tui.footer.created":     "%s created",
	"tui.footer.enabled":     "%s enabled",
	"tui.footer.disabled":    "%s disabled",
	"tui.footer.deleted":     "%s deleted",

	// tui.detail.<what>: the detail pane — its labels, the values of its
	// flags, the schedule in words and the next slot relative to now.
	"tui.detail.agent":        "agent %s · %s · %s",
	"tui.detail.state":        "state:",
	"tui.detail.enabled":      "enabled",
	"tui.detail.disabled":     "disabled",
	"tui.detail.model":        "model:",
	"tui.detail.folder":       "folder:",
	"tui.detail.next":         "next:",
	"tui.detail.today":        "today %s",
	"tui.detail.tomorrow":     "tomorrow %s",
	"tui.detail.weekday":      "%s %s %s",
	"tui.detail.late":         " (late)",
	"tui.detail.precheck":     "precheck:",
	"tui.detail.noPrecheck":   "none",
	"tui.detail.caffeinate":   "caffeinate:",
	"tui.detail.yes":          "yes",
	"tui.detail.no":           "no",
	"tui.detail.last":         "last:",
	"tui.detail.neverRun":     "∅ never ran",
	"tui.detail.verdict":      "verdict:",
	"tui.detail.report":       "report",
	"tui.detail.reportScroll": "report · ↑↓ scroll · tab list",
	"tui.detail.hourly":       "hourly",
	"tui.detail.daily":        "daily %s",
	"tui.detail.weekdays":     "weekdays %s",
	"tui.detail.weekly":       "every %s %s",

	// tui.history.<what>: the history view — its title, its column headers
	// and the names of the two triggers.
	"tui.history.title":     "History — %s",
	"tui.history.id":        "identifier",
	"tui.history.status":    "status",
	"tui.history.trigger":   "trigger",
	"tui.history.duration":  "duration",
	"tui.history.empty":     "no run",
	"tui.history.scheduled": "scheduled",
	"tui.history.manual":    "manual",

	// tui.report.<what>: the report view and the lines that stand in for a
	// missing report — tui.report.outcome is a run's glyph, status and
	// error on one line.
	"tui.report.title":      "Report — %s",
	"tui.report.unreadable": "Unreadable report:",
	"tui.report.outcome":    "%s %s: %s",
	"tui.report.journal":    "journal:",
	"tui.report.missed":     "Missed run: the agent was not launched, there is no report.",
	"tui.report.running":    "Run in progress: the report is not written yet.",

	// tui.agenda.<what>: the agenda view — its title, the lines of its detail
	// panel and the plural pairs of its summary, chosen with i18n.Count.
	"tui.agenda.title":           "Agenda — week %d · %s %s · %s",
	"tui.agenda.slots.one":       "%d slot due",
	"tui.agenda.slots.other":     "%d slots due",
	"tui.agenda.completed.one":   "%d completed",
	"tui.agenda.completed.other": "%d completed",
	"tui.agenda.failed.one":      "%d failed",
	"tui.agenda.failed.other":    "%d failed",
	"tui.agenda.missed.one":      "%d missed",
	"tui.agenda.missed.other":    "%d missed",
	"tui.agenda.skipped.one":     "%d skipped",
	"tui.agenda.skipped.other":   "%d skipped",
	"tui.agenda.running.one":     "%d running",
	"tui.agenda.running.other":   "%d running",
	"tui.agenda.noRun":           "no run that day",
	"tui.agenda.noReport":        "this entry has no report",
	"tui.agenda.waiting":         "waiting",
	"tui.agenda.omitted":         "slots left out",
	"tui.agenda.others.one":      "… %d other",
	"tui.agenda.others.other":    "… %d others",
	"tui.agenda.noSlot":          "0 slots due",

	// tui.graph.<what>: the graph view — its title, its two chart titles, its
	// stats lines and the rate of a row of its compact list.
	"tui.graph.title":         "Graph — %s → %s · %s",
	"tui.graph.successTitle":  "success / failure · %d d",
	"tui.graph.durationTitle": "duration · %d d",
	"tui.graph.success":       "success %d %% · %d d",
	"tui.graph.successNone":   "success — · 0 d",
	"tui.graph.duration":      "longest %s · average %s · %s",
	"tui.graph.noDuration":    "no duration",
	"tui.graph.runs.one":      "%d run",
	"tui.graph.runs.other":    "%d runs",
	"tui.graph.rate":          "%3d %% · %d d",

	// tui.openFailed: why the interface could not open.
	"tui.openFailed": "cannot open the interface",

	// confirm.<what>: the confirmation before deleting an automation.
	"confirm.title": "Delete \"%s\"?",
	"confirm.body":  "The automation and the history of its runs will be deleted.",

	// form.label.<field>: the label of each field of the form, as the view
	// shows it and as a validation error names the field to fix.
	"form.label.name":       "name",
	"form.label.agent":      "agent",
	"form.label.model":      "model",
	"form.label.command":    "command",
	"form.label.frequency":  "frequency",
	"form.label.time":       "time",
	"form.label.weekday":    "weekday",
	"form.label.cron":       "cron",
	"form.label.timezone":   "timezone",
	"form.label.folder":     "folder",
	"form.label.grace":      "grace (min)",
	"form.label.timeout":    "timeout (min)",
	"form.label.precheck":   "precheck",
	"form.label.caffeinate": "caffeinate",
	"form.label.prompt":     "prompt",

	// form.option.<what>: how the frequency field shows each shape of the
	// schedule; the value kept is the spec's keyword.
	"form.option.daily":    "daily",
	"form.option.weekdays": "weekdays",
	"form.option.weekly":   "weekly",
	"form.option.hourly":   "hourly",
	"form.option.cron":     "cron",

	// form.title.<what>: the titles of the form — an edit, a creation and
	// the help of a field.
	"form.title.edit": "Edit — %s",
	"form.title.new":  "New automation",
	"form.title.help": "Help — %s",

	// form.error.<what>: the refusals of the form itself — form.error.field
	// prefixes a validation error with the label of the field that caused
	// it.
	"form.error.field":     "%s: %s",
	"form.error.number":    "%s: \"%s\" is not a whole number",
	"form.error.noSlug":    "%s: the name gives no slug (letters and digits)",
	"form.error.slugTaken": "%s: the slug \"%s\" is already taken, change the name",

	// form.help.<what>: what the help of the form says of pi's and ante's
	// models, under the paragraph of the model field.
	"form.help.modelsHeading":  "pi's models on this machine (pi --list-models):",
	"form.help.modelsLoading":  "listing the models…",
	"form.help.modelsFallback": "list unavailable: pi --list-models",
	"form.help.anteCatalogue":  "see ante's catalogue (ante catalog)",

	// form.help.<field>: the help of each field, in form order. Each entry
	// is preceded by the code it is written from: keep the two in step.

	// registry.Validate: the name is required. form.value: at a creation
	// the slug is registry.Slugify(name) and must be free; an edition keeps
	// the original slug. registry.Slugify: lowercase, accents stripped,
	// letters and digits kept, runs of other signs to a dash.
	"form.help.name": "The name shown in the list and as the detail's title; required. At a creation, it gives the automation's slug, the name of its file: lowercase, accents stripped, letters and digits kept, the rest replaced with dashes. A name without a letter or a digit, or whose slug is already taken, is refused. On an edit, the slug does not change. Example: Nightly document backup, hence \"nightly-document-backup\".",

	// agent.Build: pi runs `pi -p --no-session`, ante `ante -p … --output-format json` whose last assistant message becomes the report, command `sh -c` over the command field. registry.Validate: only these three agents.
	"form.help.agent": "The program that runs the prompt: pi (non-interactive, with no session recorded), ante (non-interactive, its output in JSON, whose last assistant message becomes the report) or command (a shell command, see \"command\"). The choice decides which fields count: \"model\" for pi and ante, \"command\" for command. Example: pi.",

	// agent.Build: --model carries the model to pi and ante as written, only when it is set. form.value: command drops the model. registry.Validate: the model is not checked.
	"form.help.model": "The agent's \"provider/model\" identifier, passed as is by --model; empty, the agent takes its default model. Counts for pi and ante only: for command, the form clears it. Nothing is checked when saving. It is shown in the automation's detail. Example: google/gemini-2.5-flash.",

	// agent.Build: command runs `sh -c <command>` with AUTOMATION_PROMPT_FILE and AUTOMATION_SLUG, its standard output captured as the report. registry.Validate: the command is required for command. runner.run: an empty report or a non-zero exit code fails the run.
	"form.help.command": "The shell command run by sh -c in the folder, with AUTOMATION_PROMPT_FILE (the prompt's file) and AUTOMATION_SLUG in the environment. Required for command, ignored for pi and ante (the form clears it). Its standard output is the report: empty, or with a non-zero exit code, the run fails. Example: uptime.",

	// schedule.Parse: the five forms — daily and weekdays take HH:MM, weekly ddd HH:MM, hourly takes no time, cron an expression; Next: hourly is the next full hour. form.applies: the clock, the weekday and the cron spec count for their forms only.
	"form.help.frequency": "The shape of the schedule: daily (every day at the time), weekdays (Monday to Friday at the time), weekly (the chosen day, at the time), hourly (at every full hour) or cron (a cron expression). The \"time\", \"weekday\" and \"cron\" fields count only for the shapes that use them. Example: daily, with 09:00 as the time.",

	// schedule.parseClock: a strict two-digit HH:MM (time.Parse "15:04"). schedule.Next: evaluated in the schedule's location. form.applies: not for hourly and cron.
	"form.help.time": "The time of the pass, HH:MM on two digits, from 00:00 to 23:59; 9:00 is refused. For daily, weekdays and weekly; ignored for hourly and cron. Evaluated in the automation's timezone. Example: 09:00.",

	// form.dayOptions: the seven weekdays, Monday first, shown abbreviated, the spec's keyword as value. schedule.Parse: weekly expects ddd HH:MM, ddd among mon, tue, wed, thu, fri, sat, sun.
	"form.help.weekday": "The day of the week, from Monday to Sunday, chosen with ← →; the value written is mon, tue, wed, thu, fri, sat or sun. For weekly only. Example: Mon.",

	// schedule.Parse: cron expects exactly 5 fields, parsed by cron.ParseStandard in the automation's location. form.schedule: the spec is written \"cron\" then the expression.
	"form.help.cron": "A five-field cron expression (minute hour day-of-month month day-of-week), without seconds or descriptors, written as is after \"cron\" in the file. For the cron shape only; evaluated in the automation's timezone. Example: 0 9 * * 1-5, Monday to Friday at 9:00.",

	// registry.Location: time.LoadLocation of the name, empty meaning time.Local. registry.Decode and form.newForm: Europe/Paris by default. runner.AfterSave: a new timezone resets the next slot.
	"form.help.timezone": "The timezone, an IANA database name; an unknown name is refused. The schedule is evaluated in it and the detail shows the dates in it; changing it recalculates the next run. Empty: the machine's time. Example: Europe/Paris, the proposed value.",

	// registry.ExpandPath: a leading ~ is expanded, the path must be absolute. runner.run: the folder is created if missing and is where the precheck, the agent and the command run.
	"form.help.folder": "The folder where the agent, the command and the precheck run: an absolute path, where ~ stands for the home folder; a relative path is refused. The folder is created when missing. Example: ~/projects/notes.",

	// registry.Validate: grace_minutes is positive or zero; registry.Decode: 720 by default. runner.tickAutomation: a due slot is caught up while the delay since it is at most grace + one minute (the clock's interval), else recorded missed; one launch covers every slot missed.
	"form.help.grace": "The delay, in minutes, during which a missed run is caught up: past the scheduled time by more than the grace + 1 minute (Mac off or asleep), the run is marked missed and the next one is awaited; otherwise it is launched late, once only for the occurrences missed. A positive or zero integer; 0 catches up the scheduled minute only. Example: 720, that is 12 h, the proposed value.",

	// registry.Validate: timeout_minutes is at least 1; registry.Decode: 60 by default. runner.run: the agent or the command runs under context.WithTimeout of that many minutes; its deadline stops the process and marks the run timeout. runner.precheck: the precheck has its own cap, precheck_timeout_seconds, 60 by default (registry.Decode) and not on the form.
	"form.help.timeout": "The maximum length, in minutes, of a scheduled or manual run: past it, the process is stopped and the run marked \"timed out\". An integer of at least 1; the precheck has its own cap, 60 s by default, adjustable in the file (precheck_timeout_seconds). Example: 60, the proposed value.",

	// runner.run: the precheck runs before a scheduled run only, never before a manual one. runner.precheck: `sh -c` in the folder, under precheck_timeout_seconds (60 by default, not on the form); any outcome but exit 0 skips the run as skipped_precheck. views.detailLines: \"none\" when empty.
	"form.help.precheck": "A shell command run by sh -c in the folder before each scheduled run (never before a manual one): exit code 0, the run follows; a non-zero code, an error or a cap of 60 s by default exceeded (precheck_timeout_seconds, adjustable in the file), it is skipped and marked \"precheck negative\". Its output goes to the run's journal. Empty: none. Example: test -d /Volumes/Backup.",

	// runner.run: holds /usr/bin/caffeinate -i -s -w <pid> across precheck and agent when caffeinate is true (registry.Decode: true by default). runner.tickAutomation: defers due scheduled slots when the MacBook lid is closed on battery within grace_minutes. views.detailLines: \"yes\" or \"no\".
	"form.help.caffeinate": "Prevents sleep during the run through caffeinate -i -s (idle sleep and maintenance wake on AC power) and defers the scheduled launches while the lid is closed on battery, within the limit of \"grace (min)\". Without administrator rights, macOS does not keep a MacBook awake with the lid closed on battery. \"no\" disables the block and the deferral. Example: yes, the proposed value.",

	// registry.Validate: the prompt is required and holds neither three consecutive apostrophes nor \r (registry.Encode writes it as a multi-line literal string). form.Update: enter adds a line to the prompt alone. runner.run and agent.Build: command agents get the prompt file through AUTOMATION_PROMPT_FILE, pi and ante get it inline. model.verdict: the first non-empty line of the report (state.Verdict) is the verdict of the detail pane, coloured by its first sign, and the one the glyph of the run is coloured with everywhere — the end of its row in the list, the detail pane, the history — when the run completed (RunColor); a disabled automation's row is dimmed.
	"form.help.prompt": "The instruction given to the agent, required, on one or several lines (enter adds a line); three consecutive apostrophes and carriage returns are refused. Passed as is to pi or ante; for command, written to the file named by AUTOMATION_PROMPT_FILE. Of that report, the first line is the verdict (🟢, 🟡 or 🔴): it shows in the detail and gives its colour to the row's check mark in the list. Ask the agent to start with that line. Example: Check last night's backup. Start with one line 🟢, 🟡 or 🔴, then give the details.",

	// runner.<what>: the refusals before a run and the outcomes the runner
	// writes to meta.json's error, in the runner's language (SetLanguage).
	"runner.alreadyRunning":     "run of \"%s\" already in progress",
	"runner.warning":            "warning: %s",
	"runner.timeout":            "cap of %d min reached",
	"runner.cancelled":          "cancelled",
	"runner.exitCode":           "exit code %d",
	"runner.emptyReport":        "empty report",
	"runner.precheckTimeout":    "precheck: cap of %d s reached",
	"runner.precheckFailed":     "precheck: %s",
	"runner.precheckExit":       "precheck: exit code %d",
	"runner.executableNotFound": "current executable not found",
	"runner.launch":             "cannot start \"%s\"",

	// io.<what>: the file failures of a run and of the spawner, shared by
	// runner.go and tick.go.
	"io.write": "cannot write \"%s\"",
	"io.read":  "cannot read \"%s\"",
	"io.open":  "cannot open \"%s\"",
	"io.mkdir": "cannot create the directory \"%s\"",

	// tick.<what>: the launchd.log lines of one tick pass.
	"tick.invalidFile":    "invalid file: %v",
	"tick.powerCheck":     "power check failed (%v)",
	"tick.noOccurrence":   "schedule without a next occurrence",
	"tick.missedDetail":   "%s late, window %s",
	"tick.missedReason":   "missed: %s",
	"tick.missed":         "missed (%s)",
	"tick.alreadyRunning": "run already in progress",
	"tick.deferred":       "deferred (lid closed on battery, scheduled %s)",
	"tick.launched":       "launched (scheduled %s, %s late)",
	"tick.notifyFailed":   "notification failed (%v)",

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

	// error.registry.<what>: the user-facing errors of internal/registry,
	// built with i18n.Default() by the package.
	"error.registry.homeDir":              "home directory not found",
	"error.registry.relativePath":         "path \"%s\" is relative: an absolute path is required",
	"error.registry.scheduleInvalid":      "schedule \"%s\" invalid",
	"error.registry.timezoneUnknown":      "unknown timezone \"%s\"",
	"error.registry.slugInvalid":          "slug \"%s\" invalid: lowercase letters, digits and dashes only",
	"error.registry.slugReserved":         "slug \"%s\" is reserved: preferences.toml holds the language preference",
	"error.registry.nameRequired":         "the name is required",
	"error.registry.commandRequired":      "the command is required for the \"command\" agent",
	"error.registry.agentUnknown":         "unknown agent \"%s\": choose among pi, ante, command",
	"error.registry.noOccurrence":         "schedule \"%s\": no future occurrence",
	"error.registry.graceNegative":        "grace_minutes must be zero or positive: %d",
	"error.registry.timeoutMin":           "timeout_minutes must be at least 1: %d",
	"error.registry.precheckTimeoutMin":   "precheck_timeout_seconds must be at least 1: %d",
	"error.registry.promptRequired":       "the prompt is required",
	"error.registry.promptTripleQuote":    "the prompt must not contain three consecutive apostrophes",
	"error.registry.promptCarriageReturn": "the prompt must not contain a carriage return",
	"error.registry.fileRead":             "file \"%s.toml\"",
	"error.registry.fileUnreadable":       "file \"%s\": cannot be read",
	"error.registry.fileError":            "file \"%s\"",
	"error.registry.dirRead":              "cannot read the directory \"%s\"",
	"error.registry.dirCreate":            "cannot create the directory \"%s\"",
	"error.registry.tmpWrite":             "cannot write the temporary file",
	"error.registry.rename":               "cannot put the file in place",
	"error.registry.delete":               "cannot delete \"%s\"",
	"error.registry.tomlUnreadable":       "file \"%s\": unreadable TOML",
	"error.registry.unknownKey":           "file \"%s\": unknown key \"%s\"",

	// error.agent.<what>: the user-facing errors of internal/agent, built
	// with i18n.Default() by the package.
	"error.agent.unknown":       "unknown agent \"%s\": choose among pi, ante, command",
	"error.agent.notFound":      "\"%s\" not found or not executable in the PATH",
	"error.agent.isDir":         "%s is a directory",
	"error.agent.notExecutable": "%s is not executable",

	// error.power.<what>: the user-facing errors of internal/power, built
	// with i18n.Default() by the package; the caffeinate ones wrap their
	// cause.
	"error.power.caffeinate":            "cannot run caffeinate",
	"error.power.caffeinate.invalidPid": "cannot run caffeinate (invalid pid)",
	"error.power.probeTimeout":          "%s: guard delay exceeded",
	"error.power.probeCancelled":        "%s: call cancelled (%s)",
	"error.power.probeFailed":           "%s failed (%s)",

	// error.notify.<what>: the user-facing errors of internal/notify, built
	// with i18n.Default() by the package — the osascript poster and the
	// helper app.
	"error.notify.timeout":               "osascript: guard delay of %s exceeded",
	"error.notify.cancelled":             "osascript: call cancelled (%s)",
	"error.notify.failed":                "osascript failed (%s)",
	"error.notify.helperAppMissing":      "notifier: application missing",
	"error.notify.helperStatusFile":      "notifier: cannot create the status file (%s)",
	"error.notify.helperTimeout":         "notifier: guard delay of %s exceeded",
	"error.notify.helperCancelled":       "notifier: call cancelled (%s)",
	"error.notify.helperFailed":          "notifier failed (%s)",
	"error.notify.helperResponseMissing": "notifier: application response not found (%s)",
	"error.notify.emptyRefusal":          "refusal without a message",

	// notify.<what>: localized text that is not an error — the runner's
	// notification banners (notify.<event>.<subtitle|message> and the agent
	// label) and the usage description of internal/notify's helper app, the
	// sentence macOS shows the user in the consent dialog of its Apple event.
	"notify.start.subtitle":          "run started at %s",
	"notify.start.message":           "%s · at most %d min",
	"notify.missed.subtitle":         "missed slot",
	"notify.missed.message":          "scheduled on %s at %s · %s late",
	"notify.missed.grace":            ", catch-up window %s",
	"notify.agent.command":           "shell command",
	"notify.agent.pi":                "pi agent",
	"notify.agent.other":             "%s agent",
	"notify.helper.usageDescription": "Automation opens a Ghostty window on the interface when a notification is clicked.",
}
