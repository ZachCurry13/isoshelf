package web

import (
	"context"
	"fmt"
	"strings"

	"github.com/ZachCurry13/isoshelf/internal/check"
	"github.com/ZachCurry13/isoshelf/internal/notice"
	"github.com/ZachCurry13/isoshelf/internal/settings"
)

// noticeTextLocked is the message for what the last scan found, or "" when
// there is nothing to say: a notice that arrives every day to say "nothing" is
// one that gets muted. It names images, never the folder or its path. s.mu
// must be held.
func (s *Server) noticeTextLocked() string {
	if s.report == nil {
		return ""
	}
	var names []string
	for _, it := range s.report.Items {
		if it.Status == check.UpdateAvailable && !it.Older {
			names = append(names, it.Name())
		}
	}
	switch len(names) {
	case 0:
		return ""
	case 1:
		return "1 update is available: " + names[0] + "."
	}
	shown := names
	if len(shown) > 5 {
		shown = shown[:5]
	}
	more := ""
	if len(names) > len(shown) {
		more = fmt.Sprintf(" and %d more", len(names)-len(shown))
	}
	return fmt.Sprintf("%d updates are available: %s%s.", len(names), strings.Join(shown, ", "), more)
}

// sendNotice posts text to the notice address in the background. A failure is
// not retried until the next scheduled run; it is kept for Settings to say.
func (s *Server) sendNotice(text string) {
	address := settings.CleanNoticeURL(s.loadSettings().NoticeURL)
	if address == "" || text == "" {
		return
	}
	s.inBackground(func() {
		err := notice.Send(context.Background(), nil, address, text)
		s.mu.Lock()
		defer s.mu.Unlock()
		s.noticeErr = ""
		if err != nil {
			s.noticeErr = err.Error()
		}
	})
}
