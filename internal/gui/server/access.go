package server

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const (
	codeLifetime = 2 * time.Minute
	secretBytes  = 32
	maxBodyBytes = 4 << 10
)

// access holds the secrets of one run. They live in memory only: nothing is
// written to disk or logged, and a restart invalidates both.
type access struct {
	mu      sync.Mutex
	code    string // empty once exchanged
	expires time.Time
	session string // empty until the code is exchanged
}

func newSecret() (string, error) {
	b := make([]byte, secretBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// matches compares in constant time. An empty secret matches nothing.
func matches(secret, candidate string) bool {
	return secret != "" && subtle.ConstantTimeCompare([]byte(secret), []byte(candidate)) == 1
}

// redeem consumes the code and returns the new session. A wrong attempt leaves
// the code usable, so another process cannot lock the person out.
func (a *access) redeem(code string, now time.Time) (string, bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !matches(a.code, code) || !now.Before(a.expires) {
		return "", false, nil
	}
	session, err := newSecret()
	if err != nil {
		return "", false, err
	}
	a.code, a.session = "", session
	return session, true, nil
}

func (a *access) isSession(candidate string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return matches(a.session, candidate)
}

// The port keeps the cookies of two runs on different ports apart.
func (s *Server) cookieName() string { return "active_stack_gui_" + strconv.Itoa(s.port) }

func (s *Server) hasSession(r *http.Request) bool {
	// Another local server can set a cookie with the same name: check them all.
	for _, cookie := range r.Cookies() {
		if cookie.Name == s.cookieName() && s.access.isSession(cookie.Value) {
			return true
		}
	}
	return false
}

func (s *Server) exchange(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	session, ok, err := s.access.redeem(body.Code, s.now())
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	// No Secure attribute: the panel is served over HTTP on the loopback
	// address and not every browser would keep the cookie.
	http.SetCookie(w, &http.Cookie{
		Name:     s.cookieName(),
		Value:    session,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	w.WriteHeader(http.StatusNoContent)
}
