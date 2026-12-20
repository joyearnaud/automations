---
title: Installer
description: Installer le binaire automation avec Homebrew, charger l'horloge à la minute de launchd, ouvrir l'interface — et le reste à la demande.
sidebar:
  order: 2
---

Trois étapes, et `automation` bat chaque minute.

## 1. Installer

```bash
brew tap joyearnaud/tap
brew install joyearnaud/tap/automation
```

## 2. Charger l'horloge

```bash
automation install
```

## 3. Ouvrir l'interface

```bash
automation
```

Appuyez sur `n` pour créer la première automatisation.

Suite : [Créer sa première automatisation](/automations/fr/get-started/first-automation/).

---

## Tout le reste

<details>
<summary>Installer avec Go plutôt qu'avec Homebrew</summary>

```bash
go install github.com/joyearnaud/automations/cmd/automation@latest
```

`go install` place le binaire dans `$(go env GOPATH)/bin` (`~/go/bin` par défaut), que macOS n'inclut pas dans `PATH` : ajoutez-le à votre shell courant et à `~/.zshrc` pour que chaque nouveau terminal trouve `automation`.

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

Homebrew n'a pas besoin de cette étape, puisqu'il lie `automation` dans son dossier `bin`, déjà dans `PATH`.

Vérifiez que cela a marché : `automation help` affiche le résumé des commandes dans la langue active (`Usage : automation <commande> [arguments]` en français, `Usage: automation <command> [arguments]` en anglais) sur la sortie d'erreur et sort avec le code `2`.

</details>

<details>
<summary>Installer par nom court avec Homebrew</summary>

Homebrew 6 et suivants exigent la confiance du dépôt ; `brew install joyearnaud/tap/automation` ne fait confiance qu'à cette formule. Pour installer par nom court, faites-lui d'abord confiance :

```bash
brew tap joyearnaud/tap
brew trust --formula joyearnaud/tap/automation
brew install automation
```

</details>

<details>
<summary>Ce que fait <code>automation install</code></summary>

1. Vérifie `~/Library/LaunchAgents/io.github.joyearnaud.automations.plist`. Si le fichier n'existe pas encore, il crée `~/Library/LaunchAgents/` au besoin, écrit le plist avec le chemin absolu du binaire en cours d'exécution, `~/.local/state/automations/launchd.log` (ou `$AUTOMATIONS_STATE_DIR/launchd.log`) et le `PATH` de votre shell courant (avec une liste statique de dossiers standard en repli si `PATH` est vide), puis affiche :

   ```text
   plist généré : /Users/your-name/Library/LaunchAgents/io.github.joyearnaud.automations.plist — ajustable à la main
   ```

   *(Anglais : « plist generated: `<path>` — editable by hand ».)* Un plist existant n'est jamais écrasé, si bien que les retouches manuelles de `PATH` ou d'autres clés survivent aux mises à jour. Si le plist ne peut pas être écrit, la commande affiche `écriture du plist « <path> » impossible (...)` *(anglais : « cannot write the plist "<path>" (...) »)* et sort `1`.

2. Crée le dossier racine de l'état (`~/.local/state/automations`, ou `AUTOMATIONS_STATE_DIR`) s'il n'existe pas encore, pour que `tick.state` et `launchd.log` puissent être écrits.

3. Construit le notificateur : écrit `open-automation.command` (lance le binaire installé avec le terminal par défaut au clic sur une bannière) et compile l'aide Swift `AutomationNotifier.app` avec `swiftc`, la signe ad hoc avec `codesign`, l'enregistre avec `lsregister`, puis affiche `notificateur installé : <path>`. macOS attribue ses bannières à **Automation**, et un clic ouvre le terminal sur `automation`. Si `swiftc` manque ou si la construction échoue, un avertissement `notificateur indisponible (...)` est affiché sur la sortie d'erreur et l'horloge s'installe quand même ; les notifications continuent alors d'utiliser `osascript` (un clic sur celles-ci ouvre Éditeur de script).

4. Charge l'agent avec `launchctl bootstrap gui/<uid> ~/Library/LaunchAgents/io.github.joyearnaud.automations.plist`.

5. Si l'agent est déjà chargé (`launchctl` rapporte `already` ou `: 5: `), le redémarre avec `launchctl kickstart -k gui/<uid>/io.github.joyearnaud.automations` pour que le binaire courant tourne tout de suite.

En cas de succès, il affiche `horloge installée` *(anglais : « clock installed »)* et sort `0`. Si `launchctl` refuse `bootstrap` (ou le `kickstart` de repli), il affiche l'erreur de `launchctl` précédée de `chargement de l'horloge refusé par launchctl (...)` et sort `1`.

> **Ne lancez pas `go run ./cmd/automation install` :** le plist généré enregistrerait le binaire de compilation éphémère de Go dans `ProgramArguments[0]`, et comme `automation install` n'écrase jamais un plist existant, lancer `automation install` plus tard depuis le binaire installé ne le réparera pas.

Voir [Gérer launchd](/automations/guides/launchd/) pour les clés du plist généré et pour savoir comment ajuster `EnvironmentVariables.PATH` ou recharger après l'avoir modifié.

</details>

<details>
<summary>Vérifier que les notifications s'afficheront</summary>

Les exécutions planifiées s'annoncent avec des notifications macOS, et macOS peut les réduire au silence sans rien dire. Vérifiez une fois :

```bash
automation notify
```

Il poste une bannière de test comme le fait une exécution planifiée et affiche quoi vérifier si aucune n'apparaît — un mode Concentration *(Focus)* qui la met en sourdine, ou **Automation** non autorisée à notifier (ou **Éditeur de script** dans le repli osascript). Voir [Notifications](/automations/concepts/notifications/).

</details>

<details>
<summary>Décharger l'horloge</summary>

Pour arrêter l'horloge à la minute :

```bash
automation uninstall
```

Cela exécute `launchctl bootout gui/<uid>/io.github.joyearnaud.automations` :

- Affiche `horloge désinstallée` *(anglais : « clock uninstalled »)* et sort `0` quand l'agent était chargé.
- Affiche `horloge déjà absente` *(anglais : « clock already absent »)* et sort `0` quand le service n'était pas chargé (`could not find service`), si bien que la commande peut être répétée sans risque.
- Sort `1` avec `déchargement de l'horloge refusé par launchctl (...)` si `launchctl` refuse pour une autre raison.

`automation uninstall` ne décharge que la tâche `launchd`. Il conserve le fichier plist, votre registre TOML (`~/.config/automations/`) et tout l'état et les rapports des exécutions (`~/.local/state/automations/`).

</details>

<details>
<summary>Mettre à jour</summary>

Une installation Homebrew se met à jour avec le `brew upgrade` habituel. Le plist pointe sur le lien Homebrew (`/opt/homebrew/bin/automation`, ou `/usr/local/bin/automation` sur Intel), que la mise à jour déplace vers la nouvelle version : le passage suivant, dans la minute, l'exécute. Pour relancer l'horloge tout de suite, lancez `automation install`, qui démarre l'agent déjà chargé.

Avec une construction `go install` :

```bash
go install github.com/joyearnaud/automations/cmd/automation@latest
automation install
```

`go install` remplace le binaire au même chemin, si bien que `ProgramArguments[0]` continue de pointer dessus, et `automation install` affiche `horloge installée` *(anglais : « clock installed »)* après avoir démarqué l'agent chargé pour que la nouvelle version batte tout de suite, ou l'avoir chargé quand il ne l'était pas. `automation upgrade`, qui lançait `go install` sur la dernière version jusqu'à v0.1.9, a été retiré en v0.2.0.

```bash
automation version
```

`automation version` affiche la version qui tourne — `v0.1.3` pour une version publiée, la pseudo-version d'une construction depuis un dépôt (`v0.1.3-0.2026…`, `+dirty` quand l'arbre avait des modifications non validées), ou `développement (<commit>)` pour une construction dans laquelle Go n'a inscrit aucune version. C'est la première chose à vérifier quand un journal des modifications annonce une fonctionnalité que le binaire ne semble pas avoir.

</details>

---

*Source de vérité : `internal/cli/install.go`, `internal/cli/version.go`, `internal/cli/notify.go`, `examples/launchd/io.github.joyearnaud.automations.plist`, `README.md`.*
