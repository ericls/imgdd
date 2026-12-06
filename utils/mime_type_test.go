package utils

import "testing"

func TestGetMimeTypeFromFilename(t *testing.T) {
	// Every type DetectMIMEType recognizes as an uploadable image must map
	// from its extension, on any system, or uploads of it fail as a mismatch.
	for name, want := range map[string]string{
		"a.png":  "image/png",
		"a.jpg":  "image/jpeg",
		"a.jpeg": "image/jpeg",
		"a.gif":  "image/gif",
		"a.webp": "image/webp",
		"a.bmp":  "image/bmp",
		"A.BMP":  "image/bmp",
	} {
		if got := GetMimeTypeFromFilename(name); got != want {
			t.Errorf("GetMimeTypeFromFilename(%q) = %q, want %q", name, got, want)
		}
	}
}
