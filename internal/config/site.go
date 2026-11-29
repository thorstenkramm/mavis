package config

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// DefaultSiteTitle names the interface when no title is configured.
	DefaultSiteTitle = "Mavis"
	// MaxSiteTitleLength is the longest accepted site title in characters.
	MaxSiteTitleLength = 80
)

// Site contains the interface identity. An empty Icon selects the built-in mark.
type Site struct {
	Title string
	// Icon is a slash-separated path relative to the served root.
	Icon string
}

func parseSiteTitle(raw string) (string, error) {
	title := strings.TrimSpace(raw)
	unprintable := strings.IndexFunc(title, func(r rune) bool {
		return unicode.IsControl(r) || r == '\u2028' || r == '\u2029'
	}) >= 0
	if title == "" || unprintable || !utf8.ValidString(title) || utf8.RuneCountInString(title) > MaxSiteTitleLength {
		return "", errors.New("site.title must be a single line of 1 to 80 characters")
	}
	return title, nil
}

// parseSiteIcon checks the path's form only. The file is read when serving starts.
func parseSiteIcon(raw string) (string, error) {
	invalid := errors.New(`site.icon must be a slash-separated path relative to the served root without "." or ".." segments`)
	if raw == "" || strings.ContainsAny(raw, "\\\x00") || strings.HasPrefix(raw, "/") {
		return "", invalid
	}
	if len(raw) >= 2 && raw[1] == ':' && unicode.IsLetter(rune(raw[0])) {
		return "", invalid
	}
	for _, segment := range strings.Split(raw, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return "", invalid
		}
	}
	return raw, nil
}
