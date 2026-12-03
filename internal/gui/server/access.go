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
	codeLifetime  = 2 * time.Minute
	secretBytes   = 32
	maxBodyBytes  = 4 << 10
	SessionHeader = "X-Active-Stack-Session"
)

// AccessEvent reports a session state change without disclosing credentials.
type AccessEvent int

const (
	accessUnchanged AccessEvent = iota
	AccessRedeemed
	AccessRevoked
)

// access keeps both factors and the spent-code marker in memory for this run.
type access struct {
	mu        sync.Mutex
	code      string
	spentCode string
	expires   time.Time
	cookie    string
	token     string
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

// redeem consumes the code and creates two independent secrets. An attempt
// with the spent code revokes both factors. Other failed attempts leave the
// current access state unchanged.
func (a *access) redeem(code string, now time.Time) (string, string, AccessEvent, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if matches(a.spentCode, code) && a.cookie != "" {
		a.cookie, a.token = "", ""
		return "", "", AccessRevoked, nil
	}
	if !matches(a.code, code) || !now.Before(a.expires) {
		return "", "", accessUnchanged, nil
	}
	cookie, err := newSecret()
	if err != nil {
		return "", "", accessUnchanged, err
	}
	token, err := newSecret()
	if err != nil {
		return "", "", accessUnchanged, err
	}
	a.spentCode, a.code = a.code, ""
	a.cookie, a.token = cookie, token
	return cookie, token, AccessRedeemed, nil
}

func (a *access) isSession(cookie, token string, requireToken bool) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return matches(a.cookie, cookie) && (!requireToken || matches(a.token, token))
}

// The port keeps the cookies of two runs on different ports apart.
func (s *Server) cookieName() string { return "active_stack_gui_" + strconv.Itoa(s.port) }

func (s *Server) hasSession(r *http.Request, requireToken bool) bool {
	var token string
	if requireToken {
		values := r.Header.Values(SessionHeader)
		if len(values) != 1 {
			return false
		}
		token = values[0]
	}
	// Another local server can set a cookie with the same name: check them all.
	for _, cookie := range r.Cookies() {
		if cookie.Name == s.cookieName() && s.access.isSession(cookie.Value, token, requireToken) {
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
	session, token, event, err := s.access.redeem(body.Code, s.now())
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if event == AccessRevoked {
		s.clearNativeDirectoryGrants()
	}
	if event != accessUnchanged && s.accessNotice != nil {
		s.accessNotice(event)
	}
	if event != AccessRedeemed {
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
	w.Header().Set(SessionHeader, token)
	w.WriteHeader(http.StatusNoContent)
}
