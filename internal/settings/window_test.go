package settings

import (
	"testing"
	"time"
)

func TestWindow(t *testing.T) {
	at := func(h int) time.Time { return time.Date(2026, 12, 6, h, 30, 0, 0, time.Local) }
	for _, tc := range []struct {
		w    string
		hour int
		in   bool
	}{
		{"", 12, true}, {"1-6", 1, true}, {"1-6", 5, true}, {"1-6", 6, false}, {"1-6", 0, false},
		{"22-6", 23, true}, {"22-6", 3, true}, {"22-6", 12, false},
		{"5-5", 12, true}, {"x", 12, true}, {"1-30", 12, true},
	} {
		if got := InWindow(tc.w, at(tc.hour)); got != tc.in {
			t.Errorf("InWindow(%q, %d:30) = %v, want %v", tc.w, tc.hour, got, tc.in)
		}
	}
	if CleanWindow("5-5") != "" || CleanWindow("22-6") != "22-6" || CleanWindow("1-24") != "" {
		t.Error("CleanWindow")
	}
}

func TestCleanNoticeURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://ntfy.sh/mytopic": "https://ntfy.sh/mytopic", " http://nas:8080/hook ": "http://nas:8080/hook",
		"ftp://x/y": "", "javascript:alert(1)": "", "https://": "", "": "", "not a url": "",
	} {
		if got := CleanNoticeURL(in); got != want {
			t.Errorf("CleanNoticeURL(%q) = %q, want %q", in, got, want)
		}
	}
}
