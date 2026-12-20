---
title: Ligne de commande et codes de sortie
description: Référence complète de chaque sous-commande d'automation, des colonnes de sortie et du code de sortie du processus.
sidebar:
  order: 1
---

`automation` est un binaire unique dont les sous-commandes inspectent le registre, déclenchent des exécutions, lisent les rapports, activent ou désactivent les planifications et gèrent l'horloge `launchd`. Lancé sans argument, il ouvre l'interface texte interactive.

## Sous-commandes

| Invocation | Texte d'usage (français) | Anglais | Comportement |
|---|---|---|---|
| `automation` *(sans argument)* | `(sans argument) — ouvre l'interface texte` | `(no argument) — opens the text interface` | Ouvre l'interface texte interactive (`tui.Run`) sur le registre et l'arbre d'état. Sort `0` à une sortie propre, `1` si les dossiers ne peuvent pas être résolus ou si l'interface ne s'ouvre pas. |
| `list` | `tableau des automatisations` | `table of the automations` | Affiche toutes les automatisations valides triées par identifiant sous forme de tableau séparé par deux espaces, dont l'en-tête et les cellules suivent la langue active (`SLUG`, `NOM`, `AGENT`, `HORAIRE`, `ACTIVÉE`, `PROCHAINE`, `DERNIER` en français ; `SLUG`, `NAME`, `AGENT`, `SCHEDULE`, `ENABLED`, `NEXT`, `LAST` en anglais). Colore le glyphe de la dernière exécution sur un TTY sauf si `NO_COLOR` est posé. Les fichiers de registre cassés sont signalés sur la sortie d'erreur (`fichier invalide: <erreur>` / `invalid file: <error>`) et provoquent la sortie `1` pendant que les lignes valides s'affichent quand même. |
| `run <slug>` | `lance maintenant et affiche le rapport` | `runs now and prints the report` | Exécute `<slug>` au premier plan avec `trigger = "manual"` (saute `precheck`, laisse `next_at` intact, ne poste aucune notification macOS). Écrit sur la sortie standard le `report.md` existant (même après un échec ; le `rapport.md` d'une exécution héritée est lu quand le nom anglais est absent) et écrit sur la sortie d'erreur tout refus ou erreur d'une exécution non achevée. `ctrl+c` (`SIGINT`) ou `SIGTERM` interrompt l'exécution et sort `130`. |
| `runs <slug>` | `historique des exécutions, la plus récente d'abord` | `run history, the most recent first` | Liste les exécutions de `<slug>` par `started_at` le plus récent d'abord (à égalité, par `id` croissant), une ligne par exécution avec des champs séparés par deux espaces : `id`, `status`, `trigger`, `duration`, `glyph`. N'affiche rien et sort `0` quand `<slug>` n'a aucune exécution. |
| `report <slug> [id]` | `affiche le rapport d'une exécution (la dernière sans id)` | `prints the report of a run (the latest without id)` | Affiche `<runDir>/report.md` tel quel sur la sortie standard pour l'exécution `id`, ou pour la dernière exécution quand `id` est omis (le `rapport.md` d'une exécution héritée est lu quand `report.md` est absent). Sort `1` si `<slug>` n'a aucune exécution (`aucune exécution de « <slug> » à afficher` / `no run of "<slug>" to display`), si `id` n'existe pas, ou si ni `report.md` ni `rapport.md` n'existe (par exemple sur une exécution `missed`). |
| `prune <slug> --keep N \| --older-than JOURS` | `supprime les anciens runs, jamais le plus récent` | `deletes the old runs, never the most recent` | Supprime les anciens dossiers d'exécution de `<slug>` (tous les fichiers de chaque exécution) : `--keep N` (`N >= 1`) garde les `N` exécutions les plus récentes, `--older-than JOURS` (`JOURS >= 1`) supprime les exécutions commencées il y a plus de `JOURS` jours. Un seul drapeau est requis ; la dernière exécution n'est jamais supprimée. Affiche chaque identifiant supprimé sur la sortie standard, n'affiche rien quand rien ne correspond ; un identifiant manquant, les deux drapeaux ou un nombre invalide affichent l'usage et sortent `2` ; un arbre d'état illisible ou une suppression échouée sort `1`. Rien n'est purgé automatiquement. |
| `enable <slug>` | `active l'automatisation` | `enables the automation` | Charge `<slug>.toml` via `Store.Load`, pose `enabled = true`, enregistre atomiquement et appelle `Runner.AfterSave` (qui recalcule `next_at` à partir de maintenant, si bien que réactiver ne provoque ni enregistrement manqué ni rattrapage immédiat). Affiche `<slug> activée` (anglais `<slug> enabled`). |
| `disable <slug>` | `désactive l'automatisation` | `disables the automation` | Charge `<slug>.toml` via `Store.Load`, pose `enabled = false`, enregistre atomiquement et laisse `next_at` inchangé. Affiche `<slug> désactivée` (anglais `<slug> disabled`). |
| `install` | `charge l'horloge dans launchd` | `loads the clock into launchd` | Si `~/Library/LaunchAgents/io.github.joyearnaud.automations.plist` manque, le génère (en capturant le chemin du binaire courant, le chemin du journal d'état et le `PATH` du shell, ou une liste statique de repli s'il est vide) et affiche `plist généré : <chemin> — ajustable à la main` *(anglais : plist generated: `<path>` — editable by hand)* ; laisse un plist existant intact (sort `1` avec `écriture du plist « ... » impossible` en cas d'échec d'écriture). Crée la racine de l'état (`0o755`), écrit `open-automation.command` (lance le binaire installé ; ouvert par un clic sur une bannière dans le terminal par défaut) et compile l'aide Swift `AutomationNotifier.app` avec `swiftc`, la signe ad hoc avec `codesign` et l'enregistre avec `lsregister` (nom de paquet **Automation**) : affiche `notificateur installé : <path>`, ou un avertissement `notificateur indisponible (...)` sur la sortie d'erreur et garde `osascript` comme notificateur quand la construction échoue. Charge l'agent via `launchctl bootstrap gui/<uid> <plist>` (avec `launchctl kickstart -k gui/<uid>/io.github.joyearnaud.automations` en repli s'il est déjà chargé). Affiche `horloge installée` *(anglais : clock installed)*. |
| `uninstall` | `décharge l'horloge de launchd` | `unloads the clock from launchd` | Exécute `launchctl bootout gui/<uid>/io.github.joyearnaud.automations`. Affiche `horloge désinstallée` *(anglais : clock uninstalled)*, ou `horloge déjà absente` *(anglais : clock already absent)* quand `launchctl` rapporte `could not find service` — en sortant `0` dans les deux cas sans supprimer le registre ni les fichiers d'état. |
| `version` | `affiche la version installée` | `prints the installed version` | Affiche `automation <version>` sur la sortie standard et sort `0` : le tag injecté à la construction (`v0.1.3` pour un binaire publié, y compris les installations Homebrew), la version que `go install` a inscrite dans le binaire (`v0.1.3`), la pseudo-version d'une construction depuis un dépôt (`v0.1.3-0.20261212222225-bc54610dd518`, suivie de `+dirty` quand l'arbre avait des modifications non validées), ou `développement (<commit>[ modifié])` *(anglais : development)* quand Go n'a inscrit aucune version. |
| `notify` | `envoie une notification de test et dit quoi vérifier si rien n'apparaît` | `sends a test notification and says what to check if nothing appears` | Poste une notification de test par le notificateur de production — l'aide `AutomationNotifier.app` quand elle est installée, `/usr/bin/osascript` sinon — titre `automation`, sous-titre `notification de test`, un message disant que les exécutions planifiées notifieront de la même façon — exactement comme une exécution planifiée poste ses bannières. Affiche `notification de test envoyée` *(anglais : test notification sent)*, puis quoi vérifier quand aucune bannière n'est apparue : `osascript` sort `0` que macOS affiche la bannière ou la réduise au silence, la commande ne peut donc pas savoir. Une notification listée dans le Centre de notifications sans bannière ni son est mise en sourdine par un mode Concentration — autorisez **Automation** (ou **Éditeur de script** *(Script Editor)* dans le repli osascript) dans **Réglages Système → Concentration → `<mode>`** ; une notification qui n'atteint jamais le Centre de notifications signifie que cette application n'est pas autorisée à notifier (**Automation** s'autorise dans **Réglages Système → Notifications** ; pour **Éditeur de script**, que macOS ne demande jamais pour `osascript` depuis macOS 15, exécutez une fois `display notification "Bonjour"` dans **Éditeur de script**, puis autorisez-le). Il dit aussi ce qu'ouvre un clic : le terminal par défaut (l'application associée aux fichiers `.command`) lançant `automation` avec l'aide, le panneau d'ouverture de fichiers d'**Éditeur de script** dans le repli osascript. Ne lit ni le registre ni l'arbre d'état. |
| `execute <slug> [--trigger schedule\|manual]` | `exécute une automatisation sans interface` | `runs an automation without the interface` | Exécute `<slug>` sans interface au premier plan sans afficher `report.md` sur la sortie standard (les erreurs vont sur la sortie d'erreur). Par défaut `--trigger manual` ; `tick` le lance avec `--trigger schedule`. Un `<slug>` manquant affiche l'usage et sort `2` ; une valeur inconnue de `--trigger` (`déclencheur « <v> » inconnu: choisir schedule ou manual`) ou des arguments supplémentaires inattendus (`arguments inattendus: ...`) sortent `1`. |
| `tick` | `un passage de l'horloge (utilisé par launchd)` | `one pass of the clock (used by launchd)` | Exécute un passage de l'horloge (`Runner.Tick`) : n'écrit rien sur la sortie standard, journalise des lignes horodatées sur la sortie d'erreur (`launchd.log`), enregistre `tick.state`, réconcilie les PID morts, enregistre les créneaux échus comme `missed` et lance en arrière-plan les exécutions dues. Sort `0` même quand des fichiers de registre sont cassés ou que des automatisations sont sautées ; ne sort `1` que si le dossier du registre lui-même ne peut pas être lu. |
| `help` | `cette aide` | `this help` | Affiche le résumé de l'usage (dans la langue active) sur la sortie d'erreur et sort `2` (traité par le même chemin que les commandes inconnues et les mauvais nombres d'arguments). |

## Colonnes de sortie

### `automation list`

Ligne d'en-tête (libellés de la langue active, séparés par deux espaces) ; français d'abord, anglais ensuite :

```text
SLUG  NOM  AGENT  HORAIRE  ACTIVÉE  PROCHAINE  DERNIER
SLUG  NAME  AGENT  SCHEDULE  ENABLED  NEXT  LAST
```

| Colonne | Contenu |
|---|---|
| `SLUG` | Racine du nom de fichier du registre (`<slug>`) |
| `NOM` *(anglais `NAME`)* | Le `name` de l'automatisation |
| `AGENT` | `pi`, `ante` ou `command` |
| `HORAIRE` *(anglais `SCHEDULE`)* | Chaîne canonique de la planification (`hourly`, `daily HH:MM`, `weekdays HH:MM`, `weekly ddd HH:MM` ou `cron <5 champs>`) |
| `ACTIVÉE` *(anglais `ENABLED`)* | `oui` / `yes` ou `non` / `no` |
| `PROCHAINE` *(anglais `NEXT`)* | `next_at` dans le fuseau de l'automatisation (`mar. 08/12 09:00` / `Tue 12/08 09:00`), ou `—` quand aucun état n'existe encore ou que `next_at` est nul |
| `DERNIER` *(anglais `LAST`)* | Le glyphe du statut de la dernière exécution et son horodatage de début (`✓ 03/12 09:00` dans le fuseau de l'automatisation), ou `∅` quand elle n'a jamais tourné. Le glyphe (y compris `∅`) est coloré avec `tui.RunColor` sur un terminal (`os.ModeCharDevice`) sauf si `NO_COLOR` est posé (même vide) : la couleur du statut, ou celle du signe du verdict pour une exécution `completed` dont le rapport commence par `🟢`, `🟡` ou `🔴` — comme l'interface colore le glyphe de la même exécution à la fin de sa ligne. |

Chaque ligne est construite avant qu'aucune ne soit affichée, si bien qu'un fichier d'état illisible ne laisse jamais un tableau à moitié affiché.

### `automation runs <slug>`

Aucune ligne d'en-tête ; chaque exécution affiche une ligne à cinq champs séparés par deux espaces :

| Position | Champ | Format |
|---|---|---|
| 1 | `id` | L'identifiant du dossier d'exécution (`YYYYMMDDTHHMMSS`, plus `-2`, `-3`… en cas de collision dans la même seconde) |
| 2 | `status` | Code de statut (`completed`, `failed`, `timeout`, `interrupted`, `skipped_precheck`, `missed`, `running`), affiché comme code brut dans toutes les langues — jamais le libellé traduit |
| 3 | `trigger` | `schedule` ou `manual`, affiché comme code brut dans toutes les langues |
| 4 | `duration` | Durée courte de `i18n.Delay` dans la langue active (par exemple `30 s`, `2 min`, `1 h 5 min`, `4 j 3 h` en français ; l'unité de jour est `d`, par exemple `4 d 3 h` en anglais) |
| 5 | `glyph` | Marque de statut de `state.Glyph` (`✓`, `✗`, `⏱`, `⚠`, `–`, `⊘`, `…`, `?`) |

## Codes de sortie

| Code de sortie | Signification |
|---|---|
| `0` | Succès : sortie propre de l'interface, `list` sans fichier de registre cassé, `runs`, `report`, `prune`, `enable`/`disable`, `install`/`uninstall`, `version`, `notify` (la notification de test a été postée), `tick`, ou un `run`/`execute` dont l'exécution s'est achevée `completed`. |
| `1` | Échec ou refus : registre ou état illisible, fichier(s) de registre cassé(s) dans `list`, refus avant de lancer une exécution (identifiant inconnu, exécution déjà en cours), rapport vide (`rapport vide`, même quand l'agent lui-même est sorti `0`), délai dépassé (`exit_code = -1`), binaire d'agent manquant, rapport illisible ou manquant dans `report`, `--trigger` invalide ou arguments supplémentaires inattendus dans `execute`, échec d'écriture du plist, refus de `launchctl`, notification que `notify` n'a pas pu poster (`notification impossible (...)`). |
| `2` | Erreur d'usage : `help`, une sous-commande inconnue ou un mauvais nombre d'arguments. Le texte d'usage est écrit sur la sortie d'erreur. |
| `130` | Exécution interrompue : `SIGINT` (`ctrl+c`) ou `SIGTERM` reçu pendant `run` ou `execute` (`StatusInterrupted`). |
| Code de sortie positif de l'enfant (`> 0`) | Transmis tel quel par `run` et `execute` quand l'agent ou la commande sous-jacents sont sortis avec un code positif non nul (`exitCode` renvoie `m.ExitCode`). |

---

*Source de vérité : `internal/cli/cli.go`, `internal/cli/lang.go`, `internal/i18n/messages/en.go`, `internal/i18n/messages/fr.go`, `internal/cli/list.go`, `internal/cli/report.go`, `internal/cli/prune.go`, `internal/cli/install.go`, `internal/cli/version.go`, `internal/cli/notify.go`, `internal/cli/toggle.go`, `internal/cli/terminal.go`.*
