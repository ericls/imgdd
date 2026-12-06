package domainmodels

import (
	"unicode"
	"unicode/utf8"
)

// ValidText reports whether s can be stored and shown as user text, such as
// a caption or title: valid UTF-8 with no control characters other than
// tabs and line breaks. Postgres rejects NUL and invalid UTF-8, so without
// this check such text fails only after an upload has stored its file.
func ValidText(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) && r != '\t' && r != '\n' && r != '\r' {
			return false
		}
	}
	return true
}

// ImageMaxFilenameLength is the longest name an image can have, in
// characters.
const ImageMaxFilenameLength = 255

// ValidFilename reports whether name can be an image's name: non-empty,
// valid UTF-8, at most ImageMaxFilenameLength characters, with no control
// characters at all, and no bidirectional formatting characters, which can
// make a name display with a misleading extension ("gnp.exe" shown as
// "exe.png").
func ValidFilename(name string) bool {
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > ImageMaxFilenameLength {
		return false
	}
	for _, r := range name {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return false
		}
	}
	return true
}
