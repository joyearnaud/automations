// Strings of the landing page, keyed alike for every locale. Values may carry
// inline HTML (<em>, <b>, <code>), rendered with set:html in Landing.astro.
const en = {
  'hero.eyebrow': 'A clock for agent prompts, on macOS',
  'hero.title':
    "The nine o'clock run, <em>every morning,</em> whether or not you are there.",
  'hero.lead':
    '<b>automation</b> keeps a TOML registry of the prompts and commands you want run on a schedule. launchd ticks once a minute; what is due runs unattended, catches up after sleep, and <b>leaves a report you can read later</b>.',
  'hero.getStarted': 'Get started →',
  'hero.browseWiki': 'Browse the wiki',

  'timetable.aria': 'A week of scheduled runs',
  'timetable.week': 'Week 50',
  'timetable.mon': 'Mon 7',
  'timetable.tue': 'Tue 8',
  'timetable.wed': 'Wed 9',
  'timetable.thu': 'Thu 10',
  'timetable.fri': 'Fri 11',
  'timetable.sat': 'Sat 12',
  'timetable.sun': 'Sun 13',
  'timetable.summary': '3 automations · 9 slots due · 7 run · 1 missed · 1 failed',
  'timetable.grace': 'grace 12 h',

  'features.title': 'What it takes care of',
  'features.lead':
    'Six things a scheduled run needs so it never depends on a terminal being open.',
  'features.schedules.title': 'Schedules that forgive',
  'features.schedules.tag': '✓ ⊘',
  'features.schedules.body':
    '<code>hourly</code>, <code>daily 09:00</code>, <code>weekdays</code>, <code>weekly mon</code>, or any cron. A slot missed while the Mac slept is run within its grace window; past it, it is recorded as missed, never dropped in silence.',
  'features.agents.title': 'Any agent',
  'features.agents.tag': 'pi · ante · sh',
  'features.agents.body':
    'A prompt for <code>pi</code> or <code>ante</code>, or any shell command. The prompt is written to disk before the run; the report is what the agent prints. Nothing waits on a keyboard.',
  'features.files.title': 'One file per automation',
  'features.files.tag': '.toml',
  'features.files.body':
    'A registry under <code>~/.config/automations/</code>, read again at every tick. Add a file, get a schedule — no reload, no daemon configuration to touch.',
  'features.reports.title': 'Every run leaves a report',
  'features.reports.tag': 'report.md',
  'features.reports.body':
    'Status, prompt, report and journal under <code>~/.local/state/automations/&lt;slug&gt;/runs/</code>. <code>automation report &lt;slug&gt;</code> prints the latest one.',
  'features.interface.title': 'A terminal interface',
  'features.interface.tag': 'two panes',
  'features.interface.body':
    'List, detail, report, history, run now, enable or disable, create and edit — without leaving the keyboard. Status has a colour: green, red, orange, grey.',
  'features.notifications.title': 'macOS notifications',
  'features.notifications.tag': '🟢 🟡 🔴',
  'features.notifications.body':
    'A banner when a scheduled run starts, one when it ends with its verdict line, one for a slot missed while the Mac was away. Manual runs stay quiet.',

  'quick.title': 'Up in a minute',
  'quick.lead':
    'Install, load the clock, then create the first automation from the interface — or by dropping a file in the registry.',
  'quick.shell.title': 'Shell',
  'quick.shell.commentInstall':
    '# install the binary (Homebrew, or go install …/cmd/automation@latest)',
  'quick.shell.commentLoad': '# load the clock (launchd, one tick a minute)',
  'quick.shell.commentOpen': '# open the interface, press n to create',
  'quick.example.name': 'Morning status report',
  'quick.example.prompt':
    'Runs `uptime` and `df -h /`: the report is their output, kept as is.',
};

// French carries exactly the keys of English, one string each.
const fr = {
  'hero.eyebrow': "Une horloge pour les prompts d'agents, sur macOS",
  'hero.title':
    "L'exécution de neuf heures, <em>chaque matin,</em> que vous soyez là ou non.",
  'hero.lead':
    "<b>automation</b> tient un registre TOML des prompts et des commandes que vous voulez exécuter à une heure planifiée. launchd bat une fois par minute ; ce qui est dû s'exécute sans surveillance, rattrape le sommeil, et <b>laisse un rapport que vous pouvez relire plus tard</b>.",
  'hero.getStarted': 'Commencer →',
  'hero.browseWiki': 'Parcourir le wiki',

  'timetable.aria': "Une semaine d'exécutions planifiées",
  'timetable.week': 'Semaine 50',
  'timetable.mon': 'Lun 7',
  'timetable.tue': 'Mar 8',
  'timetable.wed': 'Mer 9',
  'timetable.thu': 'Jeu 10',
  'timetable.fri': 'Ven 11',
  'timetable.sat': 'Sam 12',
  'timetable.sun': 'Dim 13',
  'timetable.summary': '3 automatisations · 9 créneaux dus · 7 exécutés · 1 manqué · 1 échec',
  'timetable.grace': 'rattrapage 12 h',

  'features.title': "Ce dont il s'occupe",
  'features.lead':
    "Six choses dont une exécution planifiée a besoin pour ne jamais dépendre d'un terminal ouvert.",
  'features.schedules.title': 'Des horaires qui pardonnent',
  'features.schedules.tag': '✓ ⊘',
  'features.schedules.body':
    "<code>hourly</code>, <code>daily 09:00</code>, <code>weekdays</code>, <code>weekly mon</code>, ou n'importe quel cron. Un créneau manqué pendant que le Mac dormait est exécuté dans sa fenêtre de rattrapage ; au-delà, il est noté manqué, jamais abandonné en silence.",
  'features.agents.title': "N'importe quel agent",
  'features.agents.tag': 'pi · ante · sh',
  'features.agents.body':
    "Un prompt pour <code>pi</code> ou <code>ante</code>, ou n'importe quelle commande shell. Le prompt est écrit sur disque avant l'exécution ; le rapport est ce que l'agent imprime. Rien n'attend de clavier.",
  'features.files.title': 'Un fichier par automatisation',
  'features.files.tag': '.toml',
  'features.files.body':
    "Un registre sous <code>~/.config/automations/</code>, relu à chaque passage de l'horloge. Ajoutez un fichier, obtenez un horaire — aucun rechargement, aucune configuration de démon à toucher.",
  'features.reports.title': 'Chaque exécution laisse un rapport',
  'features.reports.tag': 'report.md',
  'features.reports.body':
    'Statut, prompt, rapport et journal sous <code>~/.local/state/automations/&lt;slug&gt;/runs/</code>. <code>automation report &lt;slug&gt;</code> affiche le plus récent.',
  'features.interface.title': 'Une interface texte',
  'features.interface.tag': 'deux panneaux',
  'features.interface.body':
    'Liste, détail, rapport, historique, exécuter maintenant, activer ou désactiver, créer et modifier — sans quitter le clavier. Le statut a une couleur : vert, rouge, orange, gris.',
  'features.notifications.title': 'Notifications macOS',
  'features.notifications.tag': '🟢 🟡 🔴',
  'features.notifications.body':
    "Une bannière au démarrage d'une exécution planifiée, une à sa fin avec sa ligne de verdict, une pour un créneau manqué pendant l'absence du Mac. Les exécutions manuelles restent discrètes.",

  'quick.title': 'Prêt en une minute',
  'quick.lead':
    "Installez, chargez l'horloge, puis créez la première automatisation depuis l'interface — ou en déposant un fichier dans le registre.",
  'quick.shell.title': 'Shell',
  'quick.shell.commentInstall':
    '# installe le binaire (Homebrew, ou go install …/cmd/automation@latest)',
  'quick.shell.commentLoad': "# charge l'horloge (launchd, un passage par minute)",
  'quick.shell.commentOpen': "# ouvre l'interface, appuyez sur n pour créer",
  'quick.example.name': 'Morning status report',
  'quick.example.prompt':
    'Exécute `uptime` et `df -h /` : le rapport est leur sortie, conservée telle quelle.',
} satisfies Record<keyof typeof en, string>;

// A locale absent from the dictionary is allowed: Landing.astro falls back to
// English when landing[locale] is undefined.
export const landing: Partial<Record<string, typeof en>> & { en: typeof en } = { en, fr };
