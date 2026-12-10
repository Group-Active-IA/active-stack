package server

import (
	"net/http"
	"strconv"
	"strings"
)

// The checks wrap the whole router, so a route added later is protected without
// doing anything: it is public only if the route table says so.

// xterm positions and colors its terminal cells with inline styles.
const contentSecurityPolicy = "default-src 'self'; img-src 'self' data: blob:; script-src 'self'; style-src 'self' 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'; object-src 'none'"

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

// allowedHosts are the only Host values that name this server. Browsers leave
// the default HTTP port out.
func allowedHosts(port int) []string {
	hosts := []string{loopback + ":" + strconv.Itoa(port)}
	if port == 80 {
		hosts = append(hosts, loopback)
	}
	return hosts
}

// checkHost stops DNS rebinding: a foreign name that resolves to the loopback
// address still arrives with its own name in Host.
func (s *Server) checkHost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A request line with a whole address (the form sent to proxies) replaces
		// r.Host and hides the Host header, so it is rejected outright.
		if r.URL.Host != "" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		for _, host := range allowedHosts(s.port) {
			if r.Host == host {
				next.ServeHTTP(w, r)
				return
			}
		}
		http.Error(w, "forbidden", http.StatusForbidden)
	})
}

// checkProvenance rejects requests made by other pages. Cookies ignore the port
// and SameSite treats two loopback ports as the same site, so the session cookie
// alone does not tell our page apart from one served on another local port.
func (s *Server) checkProvenance(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origins := r.Header.Values("Origin")
		reads := r.Method == http.MethodGet || r.Method == http.MethodHead
		switch {
		case len(origins) > 1,
			len(origins) == 1 && !s.isOwnOrigin(origins[0]),
			len(origins) == 0 && !reads:
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		// Sent by browsers only. "none" is a navigation the person started.
		for _, site := range r.Header.Values("Sec-Fetch-Site") {
			if site != "same-origin" && site != "none" {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) isOwnOrigin(origin string) bool {
	for _, host := range allowedHosts(s.port) {
		if origin == "http://"+host {
			return true
		}
	}
	return false
}

func (s *Server) requireSession(routes []route, next http.Handler) http.Handler {
	public := map[string]bool{}
	for _, route := range routes {
		if !route.public {
			continue
		}
		public[route.method+" "+route.path] = true
		if route.method == http.MethodGet {
			public[http.MethodHead+" "+route.path] = true
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Exact match on the path as it was sent, which is what the router splits
		// on: anything unusual, escaped slashes included, needs a session.
		if public[r.Method+" "+r.URL.EscapedPath()] || s.hasSession(r, strings.HasPrefix(r.URL.Path, "/api/")) {
			next.ServeHTTP(w, r)
			return
		}
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	})
}
