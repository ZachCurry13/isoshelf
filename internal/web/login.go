package web

import (
	"crypto/rand"
	"crypto/subtle"
	"net/http"
	"strconv"
	"time"

	"github.com/ZachCurry13/isoshelf/internal/auth"
)

// A username and password, for isoshelf on a network.
//
// The secret in the link still works and is still how a desktop opens
// itself. This is the thing people expect from something running on their
// NAS: a login box, set once, used from every device, with nothing to find in
// a log afterwards.
//
// Nobody has one until somebody sets one. Until then the only way in is the
// link with its secret on the end, printed in the log, and the setup form is
// for whoever opened that. It used to be shown to whoever reached the address
// first, which is how a NAS app's first run often goes and which is a way to
// lose the whole thing to a stranger on a server that faces the internet:
// after a fresh install, or a config folder that went missing, the first
// visitor would have chosen the password (v0.9.3). Setting ISOSHELF_USERNAME
// and ISOSHELF_PASSWORD means there is never a moment without one.
//
// The link's secret keeps working after a password is set. It is the way back
// in for somebody who has forgotten theirs, and it is no weaker than the
// password: both are in reach of anyone who can read the container's log or
// its config folder.

const (
	sessionCookie = "isoshelf_session"
	// formCookie holds a value the login form echoes back, so a form on
	// somebody else's site can't post here.
	//
	// The usual check - is the Origin header this same server? - cannot work
	// on this one form. isoshelf sends Referrer-Policy: no-referrer, and for
	// a plain form submission browsers then send "Origin: null", by the
	// letter of the spec. Every other change isoshelf makes goes through the
	// page's own code, where the Origin is real; this form has to work with
	// no JavaScript at all, so it carries its own proof instead: a random
	// value set in a cookie and written into the form. A form on another
	// site can produce neither, because the cookie is SameSite=Strict and
	// nobody else can read it to copy it into their own form.
	formCookie = "isoshelf_form"
	formField  = "form_token"
)

// account is the login as it is on disk right now, or nil if nobody has set
// one. It is read each time rather than remembered, so a password changed on
// the command line takes effect without a restart.
func (s *Server) account() *auth.Account {
	a, err := auth.Load(s.cfg.Dirs.Config)
	if err != nil {
		return nil
	}
	return a
}

// loginInstead says the link's secret no longer works, because a username and
// password have taken its place.
//
// The maintainer asked for this outright: "I want to get rid of tokens moving
// forward and only have a login screen." Two ways in is two ways to get in,
// and the weaker one was the one printed in a log that anybody with access to
// the machine can read. So the link is how isoshelf opens on a desktop, and
// how a server is reached until somebody sets a password - and after that it
// is nothing.
//
// Forgetting the password is therefore not a lock-out but it is not the page
// either: ISOSHELF_USERNAME and ISOSHELF_PASSWORD set a new one at the next
// start, and "isoshelf password" sets one from a shell. Both need the machine
// itself, which is the right bar for getting back in.
func (s *Server) loginInstead() bool {
	return s.account() != nil
}

// canLogIn says whether logins are in play at all: once somebody has set one,
// and on a server that hasn't yet, where one is expected. It decides whether
// to warn about a signing key that won't survive a restart; it does not open
// the login form to anyone (see the guard).
//
// A desktop with no login set has none of this. There the browser opens
// itself with the link, nobody outside the machine can reach it, and a form
// asking to invent a password would be a question with no purpose.
func (s *Server) canLogIn() bool {
	return s.account() != nil || s.cfg.AnyHost
}

// formToken sets the value this form and its cookie must agree on, and
// returns it for the page to write into the form.
func (s *Server) formToken(w http.ResponseWriter, r *http.Request) string {
	value := rand.Text()
	http.SetCookie(w, &http.Cookie{
		Name: formCookie, Value: value, Path: loginPath, HttpOnly: true, Secure: isHTTPS(r),
		SameSite: http.SameSiteStrictMode, MaxAge: int(time.Hour / time.Second),
	})
	return value
}

// formIsOurs says whether this POST came from a form isoshelf drew.
func formIsOurs(r *http.Request) bool {
	c, err := r.Cookie(formCookie)
	if err != nil || c.Value == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(c.Value), []byte(r.PostFormValue(formField))) == 1
}

// handleLogin answers the login and setup forms. It runs before the guard,
// because somebody who has to log in is by definition not through it yet.
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	have := s.account()
	if r.Method == http.MethodGet {
		s.writeLoginPage(w, r, have, "", http.StatusOK)
		return
	}
	if err := r.ParseForm(); err != nil {
		s.writeLoginPage(w, r, have, "That didn't arrive properly. Try again.", http.StatusBadRequest)
		return
	}
	// A form on somebody else's site can produce neither half of this.
	if !formIsOurs(r) {
		s.writeLoginPage(w, r, have, "That form had gone stale. Try again.", http.StatusForbidden)
		return
	}
	user, password := r.PostFormValue("user"), r.PostFormValue("password")

	if have == nil {
		// Nobody has a login yet: this is the one time the form sets one.
		if again := r.PostFormValue("again"); again != password {
			s.writeLoginPage(w, r, nil, "The two passwords don't match. Type them again.", http.StatusOK)
			return
		}
		if err := auth.Set(s.cfg.Dirs.Config, user, password); err != nil {
			s.writeLoginPage(w, r, nil, err.Error(), http.StatusOK)
			return
		}
		s.setSession(w, r, user)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	who := s.addrOf(r)
	if wait := s.logins.wait(who, s.cfg.Now()); wait > 0 {
		s.writeLoginPage(w, r, have, "Too many tries. Wait "+plainDuration(wait)+" and try again.", http.StatusTooManyRequests)
		return
	}
	if !have.Matches(user, password) {
		s.logins.failure(who, s.cfg.Now())
		s.writeLoginPage(w, r, have, "That username and password don't match.", http.StatusUnauthorized)
		return
	}
	s.logins.success(who)
	s.setSession(w, r, have.User)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// signOut ends this browser's session. Everyone else stays signed in;
// signing out everywhere is in Settings, and throws the signing key away.
//
// It is an ordinary endpoint behind the guard, which is the whole point. It
// used to be a plain form posted to /login, and that could never work: this
// server sends Referrer-Policy: no-referrer, so browsers send "Origin: null"
// on a form post, and the guard's same-origin check refused every sign-out
// with "request refused". The login form has its own way round that because
// it must work with no JavaScript; nothing inside the page does, so this
// goes through the same door as every other change and the Origin is real.
func (s *Server) signOut(w http.ResponseWriter, r *http.Request) {
	s.setSession(w, r, "")
	writeJSON(w, http.StatusOK, map[string]any{"status": "signed out"})
}

// plainDuration is "20 seconds" or "3 minutes", for somebody to read.
func plainDuration(d time.Duration) string {
	if d < time.Minute {
		return plural(int(d.Round(time.Second)/time.Second), "second")
	}
	return plural(int(d.Round(time.Minute)/time.Minute), "minute")
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return strconv.Itoa(n) + " " + word + "s"
}
