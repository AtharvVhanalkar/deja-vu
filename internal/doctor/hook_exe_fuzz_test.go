package doctor

import (
	"path/filepath"
	"testing"
)

func FuzzHookExeMatch(f *testing.F) {
	f.Add(`\"/Users/alex/Application Support/bin/deja\" hook-prompt`)
	f.Add("/opt/bin/deja warmup-status")
	f.Fuzz(func(t *testing.T, text string) {
		var first string
		got := FirstHookExeMatch(text, func(path string) bool {
			if !filepath.IsAbs(path) {
				t.Fatalf("relative candidate %q", path)
			}
			if first == "" {
				first = filepath.FromSlash(path)
			}
			return false
		})
		if got != "" {
			t.Fatalf("returned rejected path %q", got)
		}
		if got := FirstHookExeMatch(text, func(string) bool { return true }); got != first {
			t.Fatalf("got %q, expected first candidate %q", got, first)
		}
	})
}
