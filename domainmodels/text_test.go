package domainmodels

import (
	"strings"
	"testing"
)

func TestValidText(t *testing.T) {
	for s, want := range map[string]bool{
		"":                      true,
		"step 2: ça marche 界":   true,
		"line one\nline two\t!": true,
		"crlf\r\n":              true,
		"nul\x00":               false,
		"bell\x07":              false,
		"bad \xff utf-8":        false,
		"‮right to left":        true,
	} {
		if got := ValidText(s); got != want {
			t.Errorf("ValidText(%q) = %v, want %v", s, got, want)
		}
	}
}

func TestValidFilename(t *testing.T) {
	for s, want := range map[string]bool{
		"shot.png":                        true,
		"étape 2.png":                     true,
		"":                                false,
		"a\x00b.png":                      false,
		"\xff.png":                        false,
		"two\nlines.png":                  false,
		"tab\t.png":                       false,
		"gnp‮.exe":                        false,
		"isolate⁦.png":                    false,
		strings.Repeat("界", 251) + ".png": true,
		strings.Repeat("界", 252) + ".png": false,
	} {
		if got := ValidFilename(s); got != want {
			t.Errorf("ValidFilename(%q) = %v, want %v", s, got, want)
		}
	}
}
