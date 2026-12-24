package doctor

import (
	"path/filepath"
	"regexp"
	"strings"
)

// hookExePath matches an absolute path to deja's own binary. Both forms are
// written by deja itself: the unix one, and the windows one a windows build
// reads back. The case fold covers the drive letter and the suffix only — on a
// case-sensitive filesystem /opt/Deja is a different file, and calling it the
// binary reports a healthy install broken.
var hookExePath = regexp.MustCompile("(/[^\\s\"'`\\\\]*/deja(?:-hook|\\.[eE][xX][eE])?|[A-Za-z]:[\\\\/][^\\s\"'`]*[\\\\/]deja(?:-hook|\\.[eE][xX][eE])?)")

// hookExeRuns matches what follows the path when the path is being run: one of
// deja's own subcommands, past whatever quoting the file uses.
var hookExeRuns = regexp.MustCompile(`^["'\\\s]*(hook-[a-z-]+|recall|statusline|mcp)\b`)

// hookExeAssigned matches what precedes the path when a generated plugin binds
// it to a name of its own — `const DEJA = "…"`, `DEJA = "…"`, `const HOOK = "…"`.
// The `=` is what keeps a config *key* that ends in deja out: `"DEJA_INDEX_DIR": "…/deja"`
// is a directory this check has no business reporting on.
var hookExeAssigned = regexp.MustCompile(`(?i)(?:deja[a-z_]*|hook)["']?\s*=\s*["'\\]*$`)

var quotedPathUnescape = strings.NewReplacer(`\\`, `\`, `\"`, `"`)

// quotedDejaCommandQuoted matches a hook line whose binary is quoted, in
// either quote and with the escaped double quote a JSON file spells it with:
// `'<path>' hook-prompt`, `"<path>" hook-prompt`, `\"<path>\" hook-prompt`.
// The subcommand beside it is what says the line is deja's; the path itself
// need not look like anything.
var quotedDejaCommandQuoted = regexp.MustCompile(`(?:\\?["']|')([^"'\n]*?[^"'\n\\])(?:\\?["']|')\s+(hook-[a-z-]+|recall|statusline|mcp)\b`)

// FirstHookExeMatch returns the first absolute hook executable accepted by match.
func FirstHookExeMatch(text string, match func(string) bool) string {
	for _, m := range quotedDejaCommandQuoted.FindAllStringSubmatch(text, -1) {
		cand := quotedPathUnescape.Replace(m[1])
		if filepath.IsAbs(cand) && match(cand) {
			return filepath.FromSlash(cand)
		}
	}
	for _, loc := range hookExePath.FindAllStringIndex(text, -1) {
		if !hookExeBoundary(text, loc[0]-1) || !hookExeBoundary(text, loc[1]) {
			continue
		}
		if !hookExeRuns.MatchString(text[loc[1]:]) && !hookExeAssigned.MatchString(text[:loc[0]]) {
			continue
		}
		// The windows form is written escaped, and the escapes are not part of
		// the path: stat would miss and the note would print them back.
		cand := quotedPathUnescape.Replace(text[loc[0]:loc[1]])
		if filepath.IsAbs(cand) && match(cand) {
			// Hook commands name a Windows path with forward slashes (#4116);
			// the note names it the way the reader's own tools print it.
			return filepath.FromSlash(cand)
		}
	}
	return ""
}

// hookExeBoundary reports whether the byte at i ends a path rather than
// continuing one. Either end of the file counts: a file holding the path and
// nothing else is one deja writes too. `:` is deliberately not a boundary — a
// permission rule reads `Bash(/home/me/bin/deja:*)`, and that is not a hook.
func hookExeBoundary(text string, i int) bool {
	if i < 0 || i >= len(text) {
		return true
	}
	switch text[i] {
	case '"', '\'', '`', '\\', ' ', '\t', '\r', '\n', ',', ';', '=', '(', ')', '[', ']', '{', '}', '|', '&', '<', '>':
		return true
	}
	return false
}
