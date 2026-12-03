package web

import (
	"net/http"
	"path/filepath"
	"time"

	"github.com/ZachCurry13/isoshelf/internal/auth"
)

// signedIn says whether this request carries a session isoshelf signed.
func (s *Server) signedIn(r *http.Request) bool {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return false
	}
	// The key can be replaced while isoshelf runs - that is what signing out
	// everywhere does - so it is read under the lock like anything else.
	s.mu.Lock()
	key := s.sessions
	s.mu.Unlock()
	return key != nil && key.Valid(c.Value, s.cfg.Now())
}

// mintSession signs a cookie value for user, under the key as it is now.
func (s *Server) mintSession(user string) string {
	s.mu.Lock()
	key := s.sessions
	s.mu.Unlock()
	if key == nil {
		return ""
	}
	return key.Mint(user, s.cfg.Now())
}

// setSession puts the cookie on, or takes it off when user is empty.
func (s *Server) setSession(w http.ResponseWriter, r *http.Request, user string) {
	c := &http.Cookie{
		Name: sessionCookie, Path: "/", HttpOnly: true, Secure: isHTTPS(r),
		SameSite: http.SameSiteStrictMode,
	}
	if user == "" {
		c.MaxAge = -1
	} else {
		c.Value = s.mintSession(user)
		c.MaxAge = int(auth.SessionLife / time.Second)
	}
	http.SetCookie(w, c)
}

// sessionKeyNote warns that logins won't survive a restart, and says how to
// fix it.
//
// Sessions are signed with a key kept in isoshelf's own folder. When that
// folder can't be written the key lives only in memory, so every restart
// throws away every session - on a NAS that is every app update and every
// reboot. Reported by the maintainer as "it would be awesome if I didn't have
// to log in every time", which is the right complaint about a thing isoshelf
// knew and never said: the write error was discarded, the caller discarded it
// again, and the only hint was a line on stderr that nobody reads on a NAS.
//
// Empty when the key is safely on disk, which is the ordinary case.
func (s *Server) sessionKeyNote() string {
	if s.keyIsSaved || !s.canLogIn() {
		// Nowhere a login is in play means nobody is being signed out of
		// anything, and the warning would be noise on a desktop that opens
		// itself with a link.
		return ""
	}
	// Name the file, not the folder. Both shapes end up here - a folder
	// isoshelf can't write, and a key file left behind by a run under another
	// user that it can't read - and only the second is common on a NAS, where
	// the app's user changes between versions. The file is what to look at
	// either way.
	note := "isoshelf can't use the key it signs logins with"
	if dir := s.cfg.Dirs.Config; dir != "" {
		note += " (" + filepath.Join(dir, auth.KeyFileName) + ")"
	}
	return note + ", so everyone is signed out whenever isoshelf restarts - " +
		"on a NAS that means every update and every reboot. Make sure that file " +
		"and the folder holding it belong to the user isoshelf runs as."
}
