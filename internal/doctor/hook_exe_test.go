package doctor

import (
	"path/filepath"
	"testing"
)

func TestHookExeMatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Application Support", "deja")
	binary := filepath.ToSlash(path)
	for _, tc := range []struct{ text, want string }{
		{`\"` + binary + `\" hook-prompt`, path},
		{`"` + binary + `" recall`, path},
		{"'" + binary + "' mcp", path},
		{binary + " is a checkout", ""},
		{`\"` + binary + `\" warmup-status`, ""},
		{`"/opt/bin/deja" warmup-status`, ""},
	} {
		if got := FirstHookExeMatch(tc.text, func(string) bool { return true }); got != tc.want {
			t.Errorf("%q matched %q, want %q", tc.text, got, tc.want)
		}
	}
}
