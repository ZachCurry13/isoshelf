package settings

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

// CleanWindow turns a window like "1-6" (hours, start to end) into itself or
// into "" when it isn't one. Start and end are 0 to 23; they may not be
// equal (that would be no time at all), and an end before the start wraps
// past midnight ("22-6").
func CleanWindow(w string) string {
	var from, to int
	if n, err := fmt.Sscanf(strings.TrimSpace(w), "%d-%d", &from, &to); err != nil || n != 2 {
		return ""
	}
	if from < 0 || from > 23 || to < 0 || to > 23 || from == to {
		return ""
	}
	return fmt.Sprintf("%d-%d", from, to)
}

// InWindow says whether t falls inside the window. No window means always.
func InWindow(w string, t time.Time) bool {
	w = CleanWindow(w)
	if w == "" {
		return true
	}
	var from, to int
	fmt.Sscanf(w, "%d-%d", &from, &to)
	h := t.Hour()
	if from < to {
		return h >= from && h < to
	}
	return h >= from || h < to
}

// CleanNoticeURL keeps an address isoshelf may post to: http or https, with
// a host, of a sane length. Anything else becomes "" (off).
func CleanNoticeURL(raw string) string {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 500 || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	return raw
}
