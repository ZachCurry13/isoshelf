package settings

import (
	"slices"
	"strings"
	"unicode"
)

const (
	// MaxSets and MaxSetImages keep the settings file small and the page's
	// list readable; nobody's rescue kit is five hundred images.
	MaxSets      = 50
	MaxSetImages = 500
	maxSetName   = 60
)

// CleanSetName is a name a person can read in a list: trimmed, one line, no
// control characters, and at most 60 characters. "" means unusable.
func CleanSetName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > maxSetName || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return ""
	}
	return name
}

// SetNames lists the sets, in alphabetical order.
func (s Settings) SetNames() []string {
	names := make([]string, 0, len(s.Sets))
	for n := range s.Sets {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}
