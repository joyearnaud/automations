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

	// cli.runs.<what>: the trigger column of runs; the status column reads
	// status.<code>.
	"cli.runs.trigger.manual":   "manual",
	"cli.runs.trigger.schedule": "scheduled",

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

	// tui.<view>.<what>: the agenda summary, a plural pair chosen with
	// i18n.Count.
	"tui.agenda.slots.one":   "%d slot due",
	"tui.agenda.slots.other": "%d slots due",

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
