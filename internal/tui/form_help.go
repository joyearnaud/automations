package tui

import (
	"strings"

	"github.com/joyearnaud/automations/internal/registry"
)

// helpParagraph is one field's entry of the help: its title, the field's
// label, and the text under it — what the field takes, what it does, an
// example — in French, written from the code's rules.
type helpParagraph struct{ Title, Text string }

// What the « modèle » paragraph says of the models: pi's list is asked for
// when the help opens and answers later; ante's catalogue is not read here.
const (
	modelsHeading  = "Modèles de pi sur cette machine (pi --list-models) :"
	modelsLoading  = "liste des modèles…"
	modelsFallback = "liste indisponible : pi --list-models"
	anteCatalogue  = "voir le catalogue d'ante (ante catalog)"
)

// helpTexts is the help of every field, by label. Each entry is preceded by
// the code it is written from: keep the two in step.
func helpTexts() map[string]helpParagraph {
	return map[string]helpParagraph{
		// registry.Validate: the name is required. form.value: at a creation
		// the slug is registry.Slugify(name) and must be free; an edition
		// keeps the original slug. registry.Slugify: lowercase, accents
		// stripped, letters and digits kept, runs of other signs to a dash.
		labelNom: {labelNom, "Le nom montré dans la liste et en titre du détail ; obligatoire. À la création, il donne l'identifiant de l'automatisation, le nom de son fichier : minuscules, accents retirés, lettres et chiffres gardés, le reste remplacé par des tirets. Un nom sans lettre ni chiffre, ou dont l'identifiant est déjà pris, est refusé. À la modification, l'identifiant ne change pas. Exemple : Sauvegarde de documents, d'où « sauvegarde-de-documents »."},

		// agent.Build: pi runs `pi -p --no-session`, ante `ante -p … --output-format json` whose last assistant message becomes the report, command `sh -c` over the command field. registry.Validate: only these three agents.
		labelAgent: {labelAgent, "Le programme qui exécute le prompt : pi (en mode non interactif, sans session enregistrée), ante (en mode non interactif, sa sortie en JSON dont le dernier message de l'assistant devient le rapport) ou command (une commande shell, voir « commande »). Le choix décide des champs qui comptent : « modèle » pour pi et ante, « commande » pour command. Exemple : pi."},

		// agent.Build: --model carries the model to pi and ante as written, only when it is set. form.value: command drops the model. registry.Validate: the model is not checked.
		labelModele: {labelModele, "L'identifiant « fournisseur/modèle » de l'agent, transmis tel quel par --model ; vide, l'agent prend son modèle par défaut. Compte pour pi et ante seulement : pour command, le formulaire l'efface. Rien n'est vérifié à l'enregistrement. Il est montré dans le détail de l'automatisation. Exemple : google/gemini-2.5-flash."},

		// agent.Build: command runs `sh -c <command>` with AUTOMATION_PROMPT_FILE and AUTOMATION_SLUG, its standard output captured as the report. registry.Validate: the command is required for command. runner.run: an empty report or a non-zero exit code fails the run.
		labelCommande: {labelCommande, "La commande shell exécutée par sh -c dans le dossier, avec AUTOMATION_PROMPT_FILE (le fichier du prompt) et AUTOMATION_SLUG dans l'environnement. Obligatoire pour command, ignorée pour pi et ante (le formulaire l'efface). Sa sortie standard est le rapport : vide, ou d'un code de sortie non nul, l'exécution échoue. Exemple : uptime."},

		// schedule.Parse: the five forms — daily and weekdays take HH:MM, weekly ddd HH:MM, hourly takes no time, cron an expression; Next: hourly is the next full hour. form.applies: the clock, the weekday and the cron spec count for their forms only.
		labelFrequence: {labelFrequence, "La forme de la planification : quotidien (chaque jour à l'heure), jours ouvrés (du lundi au vendredi à l'heure), hebdomadaire (le jour choisi, à l'heure), horaire (à chaque heure pleine) ou cron (une expression cron). Les champs « heure », « jour » et « cron » ne comptent que pour les formes qui les utilisent. Exemple : quotidien, avec 09:00 en heure."},

		// schedule.parseClock: a strict two-digit HH:MM (time.Parse "15:04"). schedule.Next: evaluated in the schedule's location. form.applies: not for horaire and cron.
		labelHeure: {labelHeure, "L'heure du passage, HH:MM sur deux chiffres, de 00:00 à 23:59 ; 9:00 est refusé. Pour quotidien, jours ouvrés et hebdomadaire ; ignorée pour horaire et cron. Évaluée dans le fuseau de l'automatisation. Exemple : 09:00."},

		// form.dayOptions: the seven weekdays, Monday first, shown abbreviated, the spec's keyword as value. schedule.Parse: weekly expects ddd HH:MM, ddd among mon, tue, wed, thu, fri, sat, sun.
		labelJour: {labelJour, "Le jour de la semaine, de lundi à dimanche, choisi avec ← → ; la valeur écrite est mon, tue, wed, thu, fri, sat ou sun. Pour hebdomadaire seulement. Exemple : lun."},

		// schedule.Parse: cron expects exactly 5 fields, parsed by cron.ParseStandard in the automation's location. form.schedule: the spec is written "cron" then the expression.
		labelCron: {labelCron, "Une expression cron à cinq champs (minute heure jour-du-mois mois jour-de-la-semaine), sans secondes ni descripteur, écrite telle quelle après « cron » dans le fichier. Pour la forme cron seulement ; évaluée dans le fuseau de l'automatisation. Exemple : 0 9 * * 1-5, du lundi au vendredi à 9 h."},

		// registry.Location: time.LoadLocation of the name, empty meaning time.Local. registry.Decode and form.newForm: Europe/Paris by default. runner.AfterSave: a new timezone resets the next slot.
		labelFuseau: {labelFuseau, "Le fuseau horaire, un nom de la base IANA ; un nom inconnu est refusé. L'horaire y est évalué et le détail y affiche les dates ; le changer recalcule la prochaine exécution. Vide : l'heure de la machine. Exemple : Europe/Paris, la valeur proposée."},

		// registry.ExpandPath: a leading ~ is expanded, the path must be absolute. runner.run: the folder is created if missing and is where the precheck, the agent and the command run.
		labelDossier: {labelDossier, "Le dossier d'exécution de l'agent, de la commande et de la pré-vérification : un chemin absolu, où ~ désigne le dossier personnel ; un chemin relatif est refusé. Le dossier est créé s'il manque. Exemple : ~/projects/notes."},

		// registry.Validate: grace_minutes is positive or zero; registry.Decode: 720 by default. runner.tickAutomation: a due slot is caught up while the delay since it is at most grace + one minute (the clock's interval), else recorded missed; one launch covers every slot missed.
		labelRattrapage: {labelRattrapage, "Le délai, en minutes, pendant lequel une exécution manquée est rattrapée : passée l'heure prévue de plus de rattrapage + 1 minute (Mac éteint ou endormi), l'exécution est marquée manquée et la suivante est attendue ; sinon elle est lancée en retard, une seule fois pour les occurrences manquées. Un entier positif ou nul ; 0 ne rattrape que la minute prévue. Exemple : 720, soit 12 h, la valeur proposée."},

		// registry.Validate: timeout_minutes is at least 1; registry.Decode: 60 by default. runner.run: the agent or the command runs under context.WithTimeout of that many minutes; its deadline stops the process and marks the run timeout. runner.precheck: the precheck has its own cap, precheck_timeout_seconds, 60 by default (registry.Decode) and not on the form.
		labelPlafond: {labelPlafond, "La durée maximale, en minutes, d'une exécution planifiée ou manuelle : au-delà, le processus est arrêté et l'exécution marquée « délai dépassé ». Un entier d'au moins 1 ; la pré-vérification a son propre délai, 60 s par défaut, réglable dans le fichier (precheck_timeout_seconds). Exemple : 60, la valeur proposée."},

		// runner.run: the precheck runs before a scheduled run only, never before a manual one. runner.precheck: `sh -c` in the folder, under precheck_timeout_seconds (60 by default, not on the form); any outcome but exit 0 skips the run as skipped_precheck. views.detailLines: "aucune" when empty.
		labelPrecheck: {labelPrecheck, "Une commande shell exécutée par sh -c dans le dossier avant chaque exécution planifiée (jamais avant un lancement manuel) : code 0, l'exécution suit ; code non nul, erreur ou délai de 60 s par défaut dépassé (precheck_timeout_seconds, réglable dans le fichier), elle est sautée et marquée « pré-vérification négative ». Sa sortie va dans le journal de l'exécution. Vide : aucune. Exemple : test -d /Volumes/Backup."},

		// runner.run: holds /usr/bin/caffeinate -i -s -w <pid> across precheck and agent when caffeinate is true (registry.Decode: true by default). runner.tickAutomation: defers due scheduled slots when the MacBook lid is closed on battery within grace_minutes. views.detailLines: "oui" or "non".
		labelCaffeinate: {labelCaffeinate, "Empêche la mise en veille pendant l'exécution via caffeinate -i -s (veille d'inactivité et réveil de maintenance sur secteur) et reporte les lancements planifiés tant que le capot est fermé sur batterie, dans la limite de « rattrapage (min) ». Sans droits administrateur, macOS ne maintient pas un MacBook éveillé capot fermé sur batterie. « non » désactive le blocage et le report. Exemple : oui, la valeur proposée."},

		// registry.Validate: the prompt is required and holds neither three consecutive apostrophes nor \r (registry.Encode writes it as a multi-line literal string). form.Update: enter adds a line to the prompt alone. runner.run and agent.Build: command agents get the prompt file through AUTOMATION_PROMPT_FILE, pi and ante get it inline. model.verdict: the first non-empty line of the report (state.Verdict) is the verdict of the detail pane, coloured by its first sign, and the one the mark of the list row (RunMark: the sign itself) and the glyphs of the detail and of the history are coloured with when the run completed (RunColor); the bullet of a row says only whether the automation is enabled.
		labelPrompt: {labelPrompt, "La consigne donnée à l'agent, obligatoire, sur une ou plusieurs lignes (entrée ajoute une ligne) ; trois apostrophes consécutives et les retours chariot sont refusés. Transmis tel quel à pi ou ante ; pour command, écrit dans le fichier désigné par AUTOMATION_PROMPT_FILE. De ce rapport, la première ligne est le verdict (🟢, 🟡 ou 🔴) : elle s'affiche dans le détail et sa marque se retrouve au bout de la ligne dans la liste. Demandez à l'agent de commencer par cette ligne. Exemple : Vérifie la sauvegarde de la nuit. Commence par une ligne 🟢, 🟡 ou 🔴, puis détaille."},
	}
}

// modelSection is what follows the « modèle » paragraph given the agent
// chosen: for pi, its models once the lister answered, or the line saying
// they are coming or unavailable; for ante, a pointer to its catalogue;
// nothing for command, which ignores the model. models is what the lister
// answered, nil until then.
func (f *form) modelSection(models []string) string {
	switch f.text(labelAgent) {
	case registry.AgentPi:
		switch {
		case models == nil && (f.helpModelsErr || f.lister == nil):
			return modelsFallback
		case models == nil:
			return modelsLoading
		case len(models) == 0:
			return ""
		}
		return modelsHeading + "\n" + modelLines(models)
	case registry.AgentAnte:
		return anteCatalogue
	}
	return ""
}

// modelIDs are the models in the lines of `pi --list-models`, "provider
// model …" a line: provider and model joined by a slash, the header and the
// blank lines left out. Never nil: an answer without a model is an empty
// list, which tells an unanswered one.
func modelIDs(lines []string) []string {
	ids := make([]string, 0, len(lines))
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 2 || (fields[0] == "provider" && fields[1] == "model") {
			continue
		}
		ids = append(ids, fields[0]+"/"+fields[1])
	}
	return ids
}

// modelLines lists the ids one provider a line, two spaces between them, in
// the order of the list: the help wraps each line at its width.
func modelLines(ids []string) string {
	var lines []string
	provider := ""
	for _, id := range ids {
		p, _, _ := strings.Cut(id, "/")
		if p != provider {
			lines, provider = append(lines, id), p
		} else {
			lines[len(lines)-1] += "  " + id
		}
	}
	return strings.Join(lines, "\n")
}
