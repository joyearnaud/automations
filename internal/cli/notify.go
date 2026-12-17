package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/joyearnaud/automations/internal/notify"
)

// notifyHelpText follows the confirmation of notifyTest: what to look at
// when no banner appeared. osascript exits 0 whether macOS shows the banner
// or silences it, so the command cannot tell, and macOS leaves both
// silencings — a Focus mode, an app never allowed to notify — out of every
// log automation writes. The first one is told apart in Notification Center:
// a muted notification sits in its history, an unauthorized one never
// reaches it. The closing paragraph says what a click opens: the banner is
// attributed to Script Editor, so the click launches that app on its
// opening panel.
const notifyScriptEditorHelpText = `Si la bannière n'apparaît pas, ouvrez le Centre de notifications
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
poste alors les bannières.`

// notifyAppletHelpText is notifyScriptEditorHelpText for the applet
// notifier: the banner is attributed to « Automation », and a click opens
// the default terminal on the interface.
const notifyAppletHelpText = `Si la bannière n'apparaît pas, ouvrez le Centre de notifications
(cliquez sur l'heure dans la barre des menus) :
  • elle y est, sans bannière ni son : un mode de concentration la met en
    sourdine. Dans Réglages Système → Concentration, ajoutez « Automation »
    aux applications autorisées du mode actif, ou désactivez ce mode.
  • elle n'y est pas : « Automation » n'est pas autorisé à envoyer des
    notifications. Autorisez-le dans Réglages Système → Notifications.
Pour que la bannière reste à l'écran, choisissez « Alertes » pour
« Automation » dans Réglages Système → Notifications.
Un clic sur la bannière ou sur « Afficher » ouvre le terminal par défaut,
celui que macOS associe aux fichiers .command, sur l'interface d'automation.`

// testNotification is the banner notify posts: the shape of the end
// notification of a scheduled run, so what the user sees is what the runs
// will show.
func testNotification() notify.Notification {
	return notify.Notification{
		Title:    "automation",
		Subtitle: "notification de test",
		Message:  "Les notifications des exécutions planifiées arriveront comme celle-ci.",
	}
}

// notifyTest posts one notification the way a scheduled run does, through
// the production notifier, then prints what to check when no banner
// appeared. It exits 0 once osascript took the notification — whether macOS
// shows it is not something the command can know — and 1 when the post
// failed, the cause on stderr.
func notifyTest(stdout, stderr io.Writer) int {
	n := NewNotifier()
	if err := n.Notify(context.Background(), testNotification()); err != nil {
		fmt.Fprintf(stderr, "notification impossible (%v)\n", err)
		return 1
	}
	help := notifyScriptEditorHelpText
	if _, ok := n.(notify.Helper); ok {
		help = notifyAppletHelpText
	}
	fmt.Fprintf(stdout, "notification de test envoyée\n\n%s\n", help)
	return 0
}
