package palette

import (
	"strings"
	"testing"
)

func TestParsePalette(t *testing.T) {
	for name, want := range map[string]string{
		"hi-green": "\x1b[92m",
		"42":       "\x1b[38;5;42m",
		"#fA0":     "\x1b[38;2;255;170;0m",
		"#0102f0":  "\x1b[38;2;1;2;240m",
		"none":     "sample",
	} {
		c, err := Parse(name, true)
		if err != nil || !strings.HasPrefix(c.Sprint("sample"), want) {
			t.Fatalf("style %q did not produce %q: %v", name, want, err)
		}
	}
	for _, name := range []string{"tealish", "256", "#z00", "#ffff"} {
		if _, err := Parse(name, true); err == nil {
			t.Errorf("expected error for %q", name)
		}
	}
}
