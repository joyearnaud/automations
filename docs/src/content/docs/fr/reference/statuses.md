---
title: Statuts et déclencheurs
description: Chaque statut d'exécution avec son glyphe, ses libellés français et anglais et sa couleur ANSI 256, plus les déclencheurs et les signes de la ligne de verdict.
sidebar:
  order: 4
---

Chaque exécution enregistre un code `status` et un code `trigger` indépendants de la langue dans `meta.json`. L'interface texte, `automation list`, `automation runs` et les notifications macOS les rendent avec des glyphes cohérents, des libellés dans la langue active et des couleurs ANSI 256.

## Statuts d'exécution

`state.Glyph` (`internal/state/state.go`) est l'unique table de correspondance des marques de statut ; les libellés sont les clés `status.<code>` des tables de messages (`internal/i18n/messages/fr.go` et `en.go`). `tui.StatusColor` (`internal/tui/color.go`) est l'unique table des couleurs des statuts, et `tui.RunColor` la couleur des marques d'une exécution — la couleur du statut, ou celle du verdict d'une exécution `completed` (voir ci-dessous). L'interface texte et `automation list` les rendent avec des glyphes, des libellés et des couleurs ANSI 256 cohérents.

| Code | Glyphe | Français | Anglais | ANSI 256 | Quand il est posé |
|---|---|---|---|---|---|
| `completed` | `✓` | `réussie` | completed | `10` (vert) | L'agent ou la commande est sorti `0` avec un `report.md` non vide. |
| `failed` | `✗` | `échec` | failed | `9` (rouge) | Code de sortie non nul, `report.md` vide (`rapport vide`), binaire d'agent introuvable ou erreur d'E/S. |
| `timeout` | `⏱` | `délai dépassé` | timed out | `214` (orange) | `timeout_minutes` dépassé (`plafond de <N> min atteint`, `exit_code = -1`). |
| `interrupted` | `⚠` | `interrompue` | interrupted | `11` (jaune) | Annulée avec `ctrl+c` / `SIGTERM` (`annulée`) ou réconciliée après la mort du processus (`interrompue (pid mort)`). |
| `skipped_precheck` | `–` | `pré-vérification négative` | precheck negative | `8` (gris) | Exécution planifiée dont la `precheck` est sortie non nulle, a atteint `precheck_timeout_seconds` ou n'a pas pu démarrer. Ne poste aucune notification macOS. |
| `missed` | `⊘` | `manquée` | missed | `8` (gris) | Créneau planifié en retard au-delà de `grace_minutes + 1 min`. Aucun agent lancé ; seul `meta.json` est écrit ; poste une notification de créneau manqué. |
| `running` | `…` | `en cours` | running | `12` (bleu) | Exécution revendiquée dans `meta.json` pendant que le PID de son processus est encore vivant. |

### Glyphes hors statut et de repli

| Condition | Glyphe | Libellé français | Anglais | ANSI 256 | Source |
|---|---|---|---|---|---|
| Jamais exécutée *(aucune exécution)* | `∅` | `jamais exécutée` *(détail de l'interface)* | never ran | `241` (atténué) | `internal/cli/list.go`, `internal/tui/views.go`, `internal/tui/color.go` |
| Statut inconnu *(code non reconnu)* | `?` | *(chaîne de statut brute telle quelle)* | *(idem)* | `241` (atténué) | `state.Glyph`, `tui.StatusColor` |

### Marques dérivées des vues agenda et graphe

Ces marques sont calculées au rendu par `internal/tui/activity.go` à partir de la planification de l'automatisation et des exécutions de la plage affichée. **Elles ne sont jamais enregistrées dans `meta.json`** (ni dans aucun autre fichier) : aucun code de statut d'exécution ne les représente, et elles ne portent aucun libellé de statut propre.

| Signification | Glyphe | Libellé français | Anglais | ANSI 256 | Quand elle s'affiche |
|---|---|---|---|---|---|
| Créneau futur en attente | `·` | `en attente` *(détail du graphe)* | waiting | `241` (atténué) | Créneau planifié encore dans le futur (`slot > now`), sur une automatisation active dont la planification se lit. |
| Créneau de rattrapage dans la fenêtre | `…` | `en attente` *(détail du graphe)* | waiting | `12` (bleu, la couleur `running`) | Créneau planifié échu mais pas encore au-delà de `grace_minutes + 2 min` : le passage de l'horloge peut encore le lancer. |
| Créneau manqué calculé | `⊘` | `manquée` *(détail du graphe)* | missed | `8` (gris, la couleur `missed`) | Créneau planifié au-delà de sa fenêtre de rattrapage (`slot + grace_minutes + 2 min`) sans exécution enregistrée qui le remplisse — le passage de l'horloge n'a écrit aucune ligne `missed` pour lui. |
| Jour plafonné | `+` | `créneaux omis` *(détail du graphe)* | slots left out | `241` (atténué) | Jour dont la planification compte plus de 96 créneaux : les 96 premiers sont énumérés, le reste est omis plutôt que de bloquer le rendu. |
| Compte dans une case | `+N` | `+N` | `+N` | `241` (atténué) | L'agenda montre au plus quatre marques par case, le graphe la marque de la dernière entrée ; `+N` compte les entrées omises de cette case. Le panneau de détail les compte sur sa dernière ligne en `… N autres` (depuis `tui.agenda.others`). |

Une exécution planifiée remplit le premier créneau libre dont la fenêtre `[slot, slot + grace_minutes + 2 min]` contient son début ; sa marque garde le glyphe propre à l'exécution (`state.Glyph`) dans la couleur de `tui.RunColor` — la couleur du verdict pour une exécution `completed` — et n'est pas l'une des marques ci-dessus. Une automatisation désactivée n'énumère aucun créneau, si bien qu'aucun `·`, `…`, `⊘` ni `+` n'apparaît sur sa ligne ; ses exécutions enregistrées de la plage sont tout de même montrées.

Dans le panneau liste de l'interface (`internal/tui/views.go`), une ligne finit par le glyphe de la dernière exécution — le signe propre du statut (`state.Glyph`, `∅` si jamais exécutée) — dans la couleur de `tui.RunColor` (`internal/tui/color.go`) : la couleur du **verdict** de l'exécution quand elle est `completed` et que son rapport commence par un signe (vert pour `🟢`, jaune pour `🟡`/`⚠️`, rouge pour `🔴`), sinon `StatusColor` (`241` si jamais exécutée). Une exécution qui n'est pas `completed` garde la couleur de son statut quoi que dise son rapport. Le glyphe de `dernière :` dans le panneau de détail, les glyphes de l'historique et le glyphe `DERNIER` de `automation list` suivent la même règle ; `automation runs` affiche ses glyphes sans couleur. Une automatisation désactivée n'a pas de puce : son nom, son agent et son horaire sont atténués (`241`), son curseur à part, tandis que le glyphe de l'exécution garde sa propre couleur.

## Déclencheurs

`triggerLabel` (`internal/tui/views.go`) traduit les deux constantes `state.Trigger*` enregistrées dans `meta.json` :

| Code | Français | Anglais | Comportement |
|---|---|---|---|
| `schedule` | `planifiée` | scheduled | Lancée par `automation tick` (`execute <slug> --trigger schedule`). Évalue `precheck` lorsqu'elle est posée et poste les notifications macOS (début, fin, manqué). |
| `manual` | `manuelle` | manual | Lancée par `automation run`, `automation execute` (par défaut ou `--trigger manual`) ou `r` dans l'interface. Saute `precheck`, laisse `next_at` intact et ne poste aucune notification macOS. |

## Signes de la ligne de verdict

`state.Verdict` (`internal/state/state.go`) est le verdict d'un rapport : sa première ligne non vide une fois détourée. Le panneau de détail de l'interface (`verdict : ...`), la notification macOS de fin d'exécution (son message) et la couleur des marques d'une exécution `completed` le prennent tous là. `verdictStyle` (`internal/tui/color.go`) rend la ligne de verdict en gras, colorée quand la ligne commence par l'un des trois signes ; `tui.RunColor` donne au glyphe de l'exécution la couleur de ce même signe :

| Signe d'ouverture | ANSI 256 | Couleur | Signification typique |
|---|---|---|---|
| `🟢` | `10` | Vert gras | Réussi / tout va bien |
| `🟡` ou `⚠` *(avec ou sans sélecteur de variation `⚠️`)* | `11` | Jaune gras | Avertissement / achèvement partiel |
| `🔴` | `9` | Rouge gras | Échec / action requise |
| *(autre chose)* | *(couleur de premier plan par défaut)* | Gras | Ligne de résumé simple |

---

*Source de vérité : `internal/state/state.go`, `internal/tui/color.go`, `internal/tui/views.go`, `internal/tui/activity.go`, `internal/cli/list.go`.*
