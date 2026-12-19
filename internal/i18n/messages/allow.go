package messages

// Allowed holds the string literals the French-literal scan accepts
// outside the catalogue: the legacy artifact names the state reader still
// reads (rapport.md, journal.log, sortie.json), the English word prompt
// that the French word list shares — prompt.txt and the toml:"prompt" tag
// carry it — and the schedule and power words (cron, caffeinate) of the
// tool's own vocabulary, held for the day a French word collides with
// them.
var Allowed = []string{"caffeinate", "cron", "prompt", "rapport.md", "journal.log", "sortie.json"}
