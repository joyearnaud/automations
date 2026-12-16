---
title: Keybindings
description: Every keyboard shortcut across all five TUI views (list, history, report, form, and delete confirmation) with French footer labels translated.
sidebar:
  order: 3
---

Running `automation` with no arguments opens the terminal interface (`internal/tui`). Every single-letter shortcut matches both lowercase and uppercase. The footer displays French key hints (`entrée` for `enter`, `échap` for `esc`).

## Global

| Key | Scope | Action |
|---|---|---|
| `ctrl+c` | Every view | Quit immediately. If a manual run launched from the TUI (`RunNow`) is in flight, `tui.Run` cancels its context, kills its process group, and waits (`waitRun`) until the runner records the run as `interrupted`. |

## List view (`modeList`)

| Key | French footer hint | Action |
|---|---|---|
| `↑` / `↓` | `↑ monter` · `↓ descendre` | Move the list selection (wraps around) and update the detail pane, or scroll the detail report viewport when the detail pane is focused. |
| `tab` / `shift+tab` | `tab défiler` | Toggle focus between the automation list and the detail report pane (`rapport · ↑↓ défiler · tab liste`). |
| `pgup` / `pgdown` | *(unlisted)* | Scroll the detail report viewport up or down a page directly (no-op when the detail report has no height). |
| `enter` | `entrée rapport` | Open the latest run's report full-width (when the selected automation has at least one run); a run without a report opens the explanation of why: status and recorded error, then the tail of its `journal.log`. |
| `h` | `h historique` | Open the selected automation's run history. |
| `r` | `r lancer` | Launch a manual run now (ignored while another TUI run is already in flight; skips `precheck` and posts no macOS notification). |
| `e` | `e (dés)activer` | Toggle `enabled` for the selected automation and save (`AfterSave` recalculates `next_at` when re-enabling). |
| `n` | `n nouveau` | Open the create form for a new automation. |
| `m` | `m modifier` | Open the edit form for the selected automation. |
| `d` | `d supprimer` | Open the delete confirmation screen for the selected automation. |
| `esc` | `échap retour` | Unfocus the detail report pane so `↑` / `↓` return to moving through the list. |
| `q` | `q quitter` | Quit cleanly. Refused while a run is in flight with status `exécution en cours… — attendez la fin (ctrl-c pour abandonner)` *(run in progress — wait for completion, or `ctrl+c` to abort)*. |

## History view (`modeHistory`)

| Key | French footer hint | Action |
|---|---|---|
| `↑` / `↓` | `↑ monter` · `↓ descendre` | Move through the selected automation's runs, newest first (clamped at the first and last row). |
| `enter` | `entrée rapport` | Open the selected run's report full-width, or the explanation of why it has none (status, error, tail of `journal.log`). |
| `esc` / `h` | `échap retour` | Return to the list view. |

## Report view (`modeReport`)

| Key | French footer hint | Action |
|---|---|---|
| `↑` / `↓` / `pgup` / `pgdown` | `↑ monter` · `↓ descendre` | Scroll the full-width rendered report (handled by Bubble Tea's `viewport`, including its standard half-page/page/line scroll keys). |
| `esc` | `échap retour` | Return to whichever view opened the report (list or history). |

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
| `esc` | `échap retour` | Cancel without saving and return to the list view. |

### While form help is open (`ctrl+h`)

| Key | French footer hint | Action |
|---|---|---|
| `↑` / `↓` / `pgup` / `pgdown` | `↑↓ défiler` | Scroll the help viewport (all other keys are swallowed so nothing leaks into the underlying form fields). |
| `ctrl+h` / `esc` | `ctrl+h ou échap retour au formulaire` | Close the help panel and return to the form at the same focused field. |

## Delete confirmation view (`modeConfirm`)

| Key | French footer hint | Action |
|---|---|---|
| `y` | `y supprimer` | Delete `<slug>.toml` from the registry and remove `<stateRoot>/<slug>/` (state and all runs), then return to the list. |
| `n` / `esc` | `n conserver` | Keep the automation and return to the list without deleting anything. |

---

*Source of truth: `internal/tui/keys.go`, `internal/tui/model.go`, `internal/tui/form.go`, `internal/tui/confirm.go`, `internal/tui/tui.go`.*
