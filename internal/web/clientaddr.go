package web

import (
	"net"
	"net/http"
	"strings"
)

// addrOf is who is knocking, for the lockout. It is the connection's own
// address unless isoshelf has been told it sits behind a proxy it trusts
// (ISOSHELF_TRUST_PROXY): otherwise a header saying who the visitor is
// would be somebody's claim rather than a fact, and a guesser could change
// it with every guess.
//
// Behind a tunnel the connection is always the tunnel's, so without that every
// visitor in the world is one address: five wrong guesses from a stranger make
// the owner wait too. Told to trust the proxy, isoshelf takes the visitor's own
// address from what the proxy says it saw (v0.9.3).
func (s *Server) addrOf(r *http.Request) string {
	if s.cfg.TrustProxy {
		if ip := proxiedAddr(r); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// proxiedAddr is the visitor's address as the proxy reports it, or "" when it
// reports nothing usable. Cloudflare sets CF-Connecting-IP itself, replacing
// anything the visitor sent. Failing that, the last entry of X-Forwarded-For
// is the one the nearest proxy added; the ones before it are whatever the
// visitor chose to write.
func proxiedAddr(r *http.Request) string {
	if ip := net.ParseIP(strings.TrimSpace(r.Header.Get("CF-Connecting-IP"))); ip != nil {
		return ip.String()
	}
	parts := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	if ip := net.ParseIP(strings.TrimSpace(parts[len(parts)-1])); ip != nil {
		return ip.String()
	}
	return ""
}
