---
title: Keybindings
description: Every keyboard shortcut across all seven TUI views (list, agenda, graph, history, report, form, and delete confirmation) with French footer labels translated.
sidebar:
  order: 3
---

Running `automation` with no arguments opens the terminal interface (`internal/tui`). Every single-letter shortcut matches both lowercase and uppercase. The footer displays French key hints (`entrée` for `enter`, `échap` for `esc`), split on as many lines as it takes for every hint to stay visible at 80 columns: three lines for the list, the agenda and the graph, two for the form, one for the history, the report and the delete confirmation.

## Global

| Key | Scope | Action |
|---|---|---|
| `ctrl+c` | Every view | Quit immediately. If a manual run launched from the TUI (`RunNow`) is in flight, `tui.Run` cancels its context, kills its process group, and waits (`waitRun`) until the runner records the run as `interrupted`. |

## List view (`modeList`)

The footer lists its hints on three lines at 80 columns: what is consulted (`↑` `↓` `tab` `entrée` `h`), the two activity views and the two quick actions (`a` `g` `r` `e`), then what is done (`n` `m` `d` `q`).

| Key | French footer hint | Action |
|---|---|---|
| `↑` / `↓` | `↑ monter` · `↓ descendre` | Move the list selection (wraps around) and update the detail pane, or scroll the detail report viewport when the detail pane is focused. |
| `tab` / `shift+tab` | `tab défiler` | Toggle focus between the automation list and the detail report pane (`rapport · ↑↓ défiler · tab liste`). |
| `pgup` / `pgdown` | *(unlisted)* | Scroll the detail report viewport up or down a page directly (no-op when the detail report has no height). |
| `enter` | `entrée rapport` | Open the latest run's report full-width (when the selected automation has at least one run); a run without a report opens the explanation of why: status and recorded error, then the tail of its `journal.log`. |
| `h` | `h historique` | Open the selected automation's run history. |
| `a` | `a agenda` | Open the weekly agenda view (see [Agenda view](#agenda-view-modeagenda)). |
| `g` | `g graphe` | Open the fourteen-day success/failure graph view (see [Graph view](#graph-view-modegraph)). |
| `r` | `r lancer` | Launch a manual run now (ignored while another TUI run is already in flight; skips `precheck` and posts no macOS notification). |
| `e` | `e (dés)activer` | Toggle `enabled` for the selected automation and save (`AfterSave` recalculates `next_at` when re-enabling). |
| `n` | `n nouveau` | Open the create form for a new automation. |
| `m` | `m modifier` | Open the edit form for the selected automation. |
| `d` | `d supprimer` | Open the delete confirmation screen for the selected automation. |
| `esc` | `échap retour` *(not on the list footer)* | Unfocus the detail report pane so `↑` / `↓` return to moving through the list. The focused detail header shows `rapport · ↑↓ défiler · tab liste` instead of a footer hint. |
| `q` | `q quitter` | Quit cleanly. Refused while a run is in flight with status `exécution en cours… — attendez la fin (ctrl-c pour abandonner)` *(run in progress — wait for completion, or `ctrl+c` to abort)*. |

## Agenda view (`modeAgenda`)

The agenda shows one ISO week — one row per automation, one column per day — derived from the registry, the schedules and the recorded runs (`internal/tui/activity.go`). Its header reads `Agenda — semaine <ISO week> · <weekday date> · <timezone>`, its columns are the seven days (`lun. 07` … `dim. 13`) with today's in the accent colour, and each row is labelled with the automation's compact schedule and slug (`23:00 backup`, `09:00 (j) status`), dimmed for a disabled automation. Under the grid, a detail panel describes the selected cell: its title names the weekday, the day number and the automation's slug (`mer 16 · nasj`), then one line per entry of that cell's timeline in the graph's format (`HH:MM <glyph> <label>`), or `aucune exécution ce jour` for an empty cell; when the day has more entries than the panel's lines, the focused panel scrolls its window to keep the selected entry visible and ends with a line counting every entry left out (`… N autres`). The footer lists its hints on three lines at 80 columns: the arrows, today and quit, the week shift and the report/history keys, then the actions, the back key and `tab détail`. While the detail panel has focus, the hints are replaced by the single line `↑↓ entrée · entrée rapport · tab grille · échap grille · q quitter`.

| Key | French footer hint | Action |
|---|---|---|
| `↑` / `↓` | `↑ monter` · `↓ descendre` | On the grid: move the automation selection (wraps around) and update the selected cell, resetting the panel's entry selection to the first entry. In the detail panel: move the selected entry, clamped at the first and last entry, scrolling the panel's window to keep it visible. |
| `tab` / `shift+tab` | `tab détail` | On the grid: focus the detail panel when the selected cell has at least one entry (an empty cell sets the status line to `aucune exécution ce jour`). In the panel: return focus to the grid. |
| `←` / `→` (Bubble Tea `left` / `right`) | `← jour préc.` · `→ jour suiv.` | Move the day cursor within the displayed week, clamped at Monday and Sunday (ignored while the panel has focus). |
| `pgup` / `pgdown` | `pgup semaine préc.` · `pgdown semaine suiv.` | Shift the displayed week by seven days and reload its runs; the day cursor keeps its weekday (ignored while the panel has focus). |
| `t` | `t aujourd'hui` | Go back to the week containing today, with today's column selected, and reload its runs (ignored while the panel has focus). |
| `enter` | `entrée rapport` | On the grid: open the full-width report of the latest real run of the selected automation on the selected day — the newest run of that day's timeline, skipped-precheck and missed records included, computed marks excluded; a day without a run sets the status line to `aucune exécution ce jour` *(no run that day)*. In the panel: open the report of the selected entry when it is a real run (`kind == entryRun`), so an earlier `✓` or the `⏱` of the day opens its own run, not only the latest; a derived mark without a run record (computed miss `⊘`, pending `·`, catch-up `…`, cap `+`) sets the status line to `cette entrée n'a pas de rapport` *(this entry has no report)*. `esc` on the report returns to the agenda, keeping the panel focus and entry selection. |
| `h` | `h historique` | Open the selected automation's run history; `esc` or `h` there returns to the agenda; available in the grid and in the panel. |
| `r` | `r lancer` | Launch a manual run now (same in-flight guard as the list view); available in the grid and in the panel. |
| `e` | `e (dés)activer` | Toggle `enabled` for the selected automation and save; available in the grid and in the panel. |
| `m` | `m modifier` | Open the edit form for the selected automation; cancelling or saving returns to the agenda; available in the grid and in the panel. |
| `d` | `d supprimer` | Open the delete confirmation for the selected automation; answering returns to the agenda; available in the grid and in the panel. |
| `esc` / `a` | `échap retour` *(hint not on the agenda footer for `a`)* | On the grid: return to the list view; `a` also closes the agenda, as the back key of its own view. In the panel: `esc` or `tab` returns focus to the grid, and `a` still closes the agenda; a second `esc` on the grid returns to the list. |
| `g` | `g graphe` | Switch to the fourteen-day graph view (see [Graph view](#graph-view-modegraph)); available in the grid and in the panel, where it opens the graph. |
| `q` | `q quitter` | Quit cleanly, from the grid or the panel. Refused while a run is in flight with the same `exécution en cours… — attendez la fin (ctrl-c pour abandonner)` status as the list view. |

A cell shows the day's derived marks in order: a scheduled run's glyph in `tui.RunColor` (the verdict colour for a `completed` run), `·` for a slot still in the future, `…` for a slot past due but still within its grace window, `⊘` for a computed missed slot (past its grace window with no recorded run), and `+` when the day enumerates more than 96 slots and the rest were left out. At most four glyphs fit a cell; the rest are counted by `+N`. The detail panel repeats the selected day's entries with the same content as the graph's detail panel: a run's French status with its duration when non-zero and its verdict when present, `manquée` for a computed miss, `en attente` for a pending or catch-up slot, and `créneaux omis` for the cap marker; the selected entry is marked with `▌` and highlighted while the panel has focus. The summary line under the grid counts the week's due slots — pending slots excluded — then each non-zero category: `réussis`, `échecs` (failed, timed out or interrupted), `manqués` (recorded or computed), `ignorés` (skipped by precheck) and `en cours`.

## Graph view (`modeGraph`)

The graph shows the fourteen days ending today with the same derived timelines as the agenda: the selected automation in two stacked-bar chart boxes — daily executions by outcome and daily durations, side by side from 100 columns and stacked under it — then a compact list of every automation with its aligned percentage and counted days, and the selected day's detail panel. Its header reads `Graphe — <from> → <to> · <timezone>` (`Graphe — 27/11 → 10/12 · Europe/Paris`), the chart baseline shows the day numbers with the selected day's label in the accent colour, and the compact list is labelled with the slug. The footer lists its hints on three lines at 80 columns, the same arrangement as the agenda.

| Key | French footer hint | Action |
|---|---|---|
| `↑` / `↓` | `↑ monter` · `↓ descendre` | Move the automation selection (wraps around); the two charts, the highlighted compact-list row and the detail panel follow. |
| `←` / `→` (Bubble Tea `left` / `right`) | `← jour préc.` · `→ jour suiv.` | Move the day cursor across the fourteen displayed days, clamped at the first and last column; the accent day label and the detail panel follow. |
| `pgup` / `pgdown` | `pgup fenêtre préc.` · `pgdown fenêtre suiv.` | Shift the displayed window by fourteen days and reload its runs; the day cursor keeps its column index. |
| `t` | `t aujourd'hui` | Go back to the fourteen days ending today, with today's column (the last) selected, and reload its runs. |
| `enter` | `entrée rapport` | Open the full-width report of the latest real run of the selected automation on the selected day. A day without a run sets the status line to `aucune exécution ce jour` *(no run that day)*. `esc` on the report returns to the graph. |
| `h` | `h historique` | Open the selected automation's run history; `esc` or `h` there returns to the graph. |
| `r` | `r lancer` | Launch a manual run now (same in-flight guard as the list view). |
| `e` | `e (dés)activer` | Toggle `enabled` for the selected automation and save. |
| `m` | `m modifier` | Open the edit form for the selected automation; cancelling or saving returns to the graph. |
| `d` | `d supprimer` | Open the delete confirmation for the selected automation; answering returns to the graph. |
| `esc` / `g` | `échap retour` *(hint not on the graph footer for `g`)* | Return to the list view; `g` also closes the graph, as the back key of its own view. |
| `a` | `a agenda` | Switch to the weekly agenda view (see [Agenda view](#agenda-view-modeagenda)). |
| `q` | `q quitter` | Quit cleanly. Refused while a run is in flight with the same `exécution en cours… — attendez la fin (ctrl-c pour abandonner)` status as the list view. |

The success-rate box draws one stacked bar per day with its height scaled to the busiest day's due-entry count over a real-count y-axis (busiest count at the top, its rounded half in the middle, `0` at the bottom), each due entry one unit stacked with failures at the bottom and successes on top (failed red, timeout orange, interrupted yellow, missed grey, skipped very dim, catch-up or running blue, completed green; a day with no due entry stays blank). A due entry is every recorded run — scheduled or manual, matched to a slot or not — plus each scheduled slot past due (catch-up undecided, computed missed as missed); pending slots and the cap marker stay out, while the agenda's summary line remains slot-based and leaves unmatched runs out. Its stats line reads `réussite <pct> % · <n> j · <c> ✓ · <f> ✗ · <t> ⏱ · <m> manqués` (non-zero categories only, plus `–` for skipped runs and `en cours` for runs in flight; `réussite — · 0 j` when nothing was due). The duration box labels its y-axis in compact real durations (`30s`, `12min`, `5h24`), scales each day's total run duration against the busiest day and stacks one segment per execution in chronological order coloured by status, with `durée max <delay> · moyenne <delay> · <n> exécutions` — or `aucune durée`. The compact list shows one line per automation: the cursor's mark, the slug (dimmed when disabled), its percentage right-aligned in a fixed column and its days counted over the same due entries (`—` right-aligned in that column without a due entry). The detail panel lists the selected day's entries (`HH:MM <glyph> <label>`), `manquée` for a computed miss, `en attente` for a pending or catch-up slot, `créneaux omis` for the cap marker, `… N autres` for the entries left out, or `aucune exécution ce jour` for an empty day.

## History view (`modeHistory`)

| Key | French footer hint | Action |
|---|---|---|
| `↑` / `↓` | `↑ monter` · `↓ descendre` | Move through the selected automation's runs, newest first (clamped at the first and last row). |
| `enter` | `entrée rapport` | Open the selected run's report full-width, or the explanation of why it has none (status, error, tail of `journal.log`). |
| `esc` / `h` | `échap retour` | Return to the view that opened the history (list, agenda, or graph). |

## Report view (`modeReport`)

| Key | French footer hint | Action |
|---|---|---|
| `↑` / `↓` / `pgup` / `pgdown` | `↑ monter` · `↓ descendre` | Scroll the full-width rendered report (handled by Bubble Tea's `viewport`, including its standard half-page/page/line scroll keys). |
| `esc` | `échap retour` | Return to whichever view opened the report (list, history, agenda, or graph). |

## Form view (`modeForm`)

Fields that do not apply to the current `agent` or `fréquence` choice are dimmed and skipped automatically.

| Key | French footer hint | Action |
|---|---|---|
| `tab` / `shift+tab` | `tab champ suivant` | Move focus to the next / previous applicable field (wraps around). |
| `↑` / `↓` | *(field navigation)* | Move between lines inside `prompt`; move to the previous / next applicable field on single-line fields (and past the top or bottom line of `prompt`). |
| `←` / `→` / `space` / letter | *(choice & text editing)* | On choice fields (`agent`, `fréquence`, `jour`): `←` selects the previous option, `→` or `space` selects the next option, and typing a letter jumps to the next option whose displayed label starts with that letter. On text, number, and prompt fields: `←` / `→` move the cursor within the current line. |
| `enter` | *(field edit / advance)* | Inserts a newline inside `prompt`; advances to the next applicable field everywhere else. |
| `ctrl+a` / `home` | *(line editing)* | Move cursor to the start of the current line. |
| `ctrl+e` / `end` | *(line editing)* | Move cursor to the end of the current line. |
| `backspace` / `delete` | *(line editing)* | Delete the rune before / at the cursor (number fields accept digits only). |
| `ctrl+h` | `ctrl+h aide` | Open the contextual field help panel (starts with the focused field; for `agent = "pi"`, asynchronously runs `pi --list-models` once per session on success). |
| `ctrl+s` | `ctrl+s enregistrer` | Validate and save the automation. Validation errors keep the form open and display prefixed with the offending field's French label. |
| `esc` | `échap retour` | Cancel without saving and return to the view the form was opened from (list, agenda, or graph). |

### While form help is open (`ctrl+h`)

| Key | French footer hint | Action |
|---|---|---|
| `↑` / `↓` / `pgup` / `pgdown` | `↑↓ défiler` | Scroll the help viewport (all other keys are swallowed so nothing leaks into the underlying form fields). |
| `ctrl+h` / `esc` | `ctrl+h ou échap retour au formulaire` | Close the help panel and return to the form at the same focused field. |

## Delete confirmation view (`modeConfirm`)

| Key | French footer hint | Action |
|---|---|---|
| `y` | `y supprimer` | Delete `<slug>.toml` from the registry and remove `<stateRoot>/<slug>/` (state and all runs), then return to the view the confirmation was opened from (list, agenda, or graph). |
| `n` / `esc` | `n conserver` | Keep the automation and return to that same view without deleting anything. |

---

*Source of truth: `internal/tui/keys.go`, `internal/tui/model.go`, `internal/tui/activity.go`, `internal/tui/form.go`, `internal/tui/confirm.go`, `internal/tui/tui.go`.*
