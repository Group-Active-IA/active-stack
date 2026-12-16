// Package server is the local HTTP server of the Active Stack visual interface.
//
// It listens on the loopback address only and rejects every request that does
// not come from its own page with a valid session. It receives everything it
// shows from its caller and has no means to read files: imports_test.go keeps
// the list of packages it may use.
package server

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"
)

const (
	loopback = "127.0.0.1"
	// Cookies ignore the port, so a browser sends along those of every other
	// local server: leave room for all it keeps for one host (about 720 KB).
	maxHeaderBytes  = 1 << 20
	shutdownTimeout = 3 * time.Second
)

// ProjectEndpoints supplies project registry handlers behind the server's
// normal API authentication and provenance checks.
type ProjectEndpoints interface {
	ServeProjects(http.ResponseWriter, *http.Request)
	ServeRegisteredProject(http.ResponseWriter, *http.Request)
	ServeProjectDirectories(http.ResponseWriter, *http.Request)
	ServeProjectInspection(http.ResponseWriter, *http.Request)
}

// Options configures a Server.
type Options struct {
	// Foundation handles confined project reports and explicit phase requests.
	Foundation http.Handler
	// Listener must be bound to the loopback address; see Listen.
	Listener net.Listener
	// Version is the Active Stack version the panel reports.
	Version string
	// Frontend is the optional filesystem of compiled frontend assets. Production passes only the embedded assets.
	Frontend fs.FS
	// CatalogJSON is the validated display projection of the embedded catalog.
	CatalogJSON []byte
	// ModelAssignments serves the durable preferences behind the API gate.
	ModelAssignments http.Handler
	GUIPreferences   http.Handler
	// MachineJSON is the display-only machine snapshot supplied by the caller.
	MachineJSON func() ([]byte, error)
	// Projects is the project provider supplied by the command.
	Projects ProjectEndpoints
	// Terminals handles console IO behind the same session checks.
	Terminals http.HandlerFunc
	// Chat handles structured agent sessions behind both local access factors.
	Chat http.HandlerFunc
	// Usage handles normalized agent usage and validated usage evidence.
	Usage http.HandlerFunc
	// MachineActions exposes only the guarded operation routes.
	MachineActions http.Handler
	// MachineMaintenance exposes verification and self-update.
	MachineMaintenance http.Handler
	// Page holds the texts of the access page.
	Page PageText
	// Now is the clock; nil means time.Now.
	Now func() time.Time
	// AccessNotice receives successful exchanges and revocations, without secrets.
	AccessNotice func(AccessEvent)
}

// Server serves the panel for one run of the command.
type Server struct {
	foundation       http.Handler
	listener         net.Listener
	port             int
	version          string
	page             []byte
	frontend         fs.FS
	catalogJSON      []byte
	machineJSON      func() ([]byte, error)
	machineActions   http.Handler
	projects         ProjectEndpoints
	terminals        http.HandlerFunc
	chat             http.HandlerFunc
	now              func() time.Time
	modelAssignments http.Handler
	guiPreferences   http.Handler
	maintenance      http.Handler
	usage            http.HandlerFunc
	// firstCode is kept for URL only; access decides whether it still works.
	firstCode    string
	accessNotice func(AccessEvent)
	access       access
}

type route struct {
	method, path string
	public       bool
	handler      http.HandlerFunc
}

// Listen opens the only kind of address the panel is served on. Port 0 picks a
// free one.
func Listen(port int) (net.Listener, error) {
	return net.Listen("tcp4", loopback+":"+strconv.Itoa(port))
}

// New builds a server on an open loopback listener. The access code starts to
// expire here.
func New(o Options) (*Server, error) {
	if o.Listener == nil {
		return nil, errors.New("gui server: no listener")
	}
	addr, ok := o.Listener.Addr().(*net.TCPAddr)
	if !ok || !addr.IP.Equal(net.ParseIP(loopback)) {
		return nil, errors.New("gui server: the listener must be bound to " + loopback)
	}
	code, err := newSecret()
	if err != nil {
		return nil, err
	}
	s := &Server{
		foundation:       o.Foundation,
		listener:         o.Listener,
		port:             addr.Port,
		version:          o.Version,
		page:             renderPage(o.Page, o.Frontend != nil),
		frontend:         o.Frontend,
		catalogJSON:      append([]byte(nil), o.CatalogJSON...),
		machineJSON:      o.MachineJSON,
		machineActions:   o.MachineActions,
		projects:         o.Projects,
		terminals:        o.Terminals,
		chat:             o.Chat,
		now:              o.Now,
		firstCode:        code,
		accessNotice:     o.AccessNotice,
		modelAssignments: o.ModelAssignments,
		guiPreferences:   o.GUIPreferences,
		maintenance:      o.MachineMaintenance,
		usage:            o.Usage,
	}
	if s.now == nil {
		s.now = time.Now
	}
	s.access.code = code
	s.access.expires = s.now().Add(codeLifetime)
	return s, nil
}

// URL is the address that grants access. The code travels in the fragment,
// which browsers do not send to servers.
func (s *Server) URL() string {
	return "http://" + loopback + ":" + strconv.Itoa(s.port) + "/#code=" + s.firstCode
}

// routes is the single list of what the server answers.
func (s *Server) routes() []route {
	routes := []route{
		{http.MethodGet, "/", true, s.servePage},
		{http.MethodGet, "/access.js", true, serveScript},
		{http.MethodGet, "/favicon.ico", true, serveFavicon},
		{http.MethodPost, "/api/v1/auth/exchange", true, s.exchange},
		{http.MethodGet, "/api/v1/meta", false, s.serveMeta},
	}
	if documents, ok := s.projects.(interface {
		ServeProjectDocuments(http.ResponseWriter, *http.Request)
	}); ok {
		routes = append(routes, route{http.MethodGet, "/api/v1/projects/{id}/documents", false, documents.ServeProjectDocuments})
	}
	if s.frontend != nil {
		routes = append(routes, route{http.MethodGet, "/app/", false, s.serveFrontend})
	}
	if len(s.catalogJSON) != 0 {
		routes = append(routes, route{http.MethodGet, "/api/v1/catalog", false, s.serveCatalog})
	}
	if s.guiPreferences != nil {
		routes = append(routes,
			route{http.MethodGet, "/api/v1/machine/gui-preferences", false, s.guiPreferences.ServeHTTP},
			route{http.MethodPost, "/api/v1/machine/gui-preferences", false, s.guiPreferences.ServeHTTP},
		)
	}
	if s.foundation != nil {
		routes = append(routes,
			route{http.MethodGet, "/api/v1/projects/{id}/foundation", false, s.foundation.ServeHTTP},
			route{http.MethodPost, "/api/v1/projects/{id}/foundation", false, s.foundation.ServeHTTP},
		)
	}
	if s.modelAssignments != nil {
		routes = append(routes,
			route{http.MethodGet, "/api/v1/machine/model-assignments", false, s.modelAssignments.ServeHTTP},
			route{http.MethodPost, "/api/v1/machine/model-assignments", false, s.modelAssignments.ServeHTTP},
		)
	}
	if s.machineJSON != nil {
		routes = append(routes, route{http.MethodGet, "/api/v1/machine", false, s.serveMachine})
	}
	if s.projects != nil {
		routes = append(routes,
			route{http.MethodGet, "/api/v1/projects", false, s.projects.ServeProjects},
			route{http.MethodGet, "/api/v1/projects/{id}", false, s.projects.ServeRegisteredProject},
			route{http.MethodPost, "/api/v1/projects", false, s.projects.ServeProjects},
			route{http.MethodGet, "/api/v1/projects/directories", false, s.projects.ServeProjectDirectories},
			route{http.MethodGet, "/api/v1/projects/inspect", false, s.projects.ServeProjectInspection},
		)
	}
	if remover, ok := s.projects.(interface {
		ServeProjectRemove(http.ResponseWriter, *http.Request)
	}); ok {
		routes = append(routes, route{http.MethodPost, "/api/v1/projects/{id}/remove", false, remover.ServeProjectRemove})
	}
	if native, ok := s.projects.(interface {
		ServeNativeDirectory(http.ResponseWriter, *http.Request)
		ServeNativeDirectoryRevoke(http.ResponseWriter, *http.Request)
	}); ok {
		routes = append(routes,
			route{http.MethodPost, "/api/v1/projects/inspect", false, s.projects.ServeProjectInspection},
			route{http.MethodPost, "/api/v1/projects/native-directory", false, native.ServeNativeDirectory},
			route{http.MethodPost, "/api/v1/projects/native-directory/revoke", false, native.ServeNativeDirectoryRevoke},
		)
	}
	if work, ok := s.projects.(interface {
		ServeProjectWork(http.ResponseWriter, *http.Request)
	}); ok {
		routes = append(routes, route{http.MethodGet, "/api/v1/projects/work", false, work.ServeProjectWork})
	}
	if visual, ok := s.projects.(interface {
		ServeProjectVisual(http.ResponseWriter, *http.Request)
	}); ok {
		routes = append(routes, route{http.MethodGet, "/api/v1/projects/visual", false, visual.ServeProjectVisual})
	}
	if delivery, ok := s.projects.(interface {
		ServeProjectDelivery(http.ResponseWriter, *http.Request)
	}); ok {
		routes = append(routes, route{http.MethodGet, "/api/v1/projects/delivery", false, delivery.ServeProjectDelivery})
	}
	if dashboard, ok := s.projects.(interface {
		ServeProjectDashboard(http.ResponseWriter, *http.Request)
	}); ok {
		routes = append(routes, route{http.MethodGet, "/api/v1/projects/dashboard", false, dashboard.ServeProjectDashboard})
	}

	if summary, ok := s.projects.(interface {
		ServeProjectSummary(http.ResponseWriter, *http.Request)
	}); ok {
		routes = append(routes, route{http.MethodGet, "/api/v1/projects/summary", false, summary.ServeProjectSummary})
	}
	if s.machineActions != nil {
		root := "/api/v1/machine/operations"
		routes = append(routes,
			route{http.MethodGet, root, false, s.machineActions.ServeHTTP},
			route{http.MethodGet, root + "/result", false, s.machineActions.ServeHTTP},
			route{http.MethodPost, root + "/preview", false, s.machineActions.ServeHTTP},
			route{http.MethodPost, root + "/apply", false, s.machineActions.ServeHTTP},
			route{http.MethodPost, root + "/cancel", false, s.machineActions.ServeHTTP},
		)
	}
	if s.terminals != nil {
		routes = append(routes,
			route{http.MethodGet, "/api/v1/sessions", false, s.terminals},
			route{http.MethodPost, "/api/v1/sessions", false, s.terminals},
			route{http.MethodGet, "/api/v1/sessions/output", false, s.terminals},
			route{http.MethodGet, "/api/v1/sessions/catalog", false, s.terminals},
			route{http.MethodGet, "/api/v1/sessions/conversations", false, s.terminals},
			route{http.MethodPost, "/api/v1/sessions/input", false, s.terminals},
			route{http.MethodPost, "/api/v1/sessions/size", false, s.terminals},
			route{http.MethodPost, "/api/v1/sessions/close", false, s.terminals},
			route{http.MethodPost, "/api/v1/sessions/stop", false, s.terminals},
			route{http.MethodGet, "/api/v1/sessions/delivery", false, s.terminals},
			route{http.MethodPost, "/api/v1/sessions/link", false, s.terminals},
			route{http.MethodPost, "/api/v1/sessions/resume", false, s.terminals},
			route{http.MethodPost, "/api/v1/sessions/forget", false, s.terminals},
			route{http.MethodPost, "/api/v1/sessions/content", false, s.terminals},
			route{http.MethodPost, "/api/v1/sessions/erase", false, s.terminals},
		)
	}
	if s.chat != nil {
		routes = append(routes,
			route{http.MethodGet, "/api/v1/chat/drivers", false, s.chat},
			route{http.MethodGet, "/api/v1/chat/events", false, s.chat},
			route{http.MethodGet, "/api/v1/chat/catalog", false, s.chat},
			route{http.MethodGet, "/api/v1/chat/handoff", false, s.chat},
			route{http.MethodGet, "/api/v1/chat/calendar-preview", false, s.chat},
			route{http.MethodGet, "/api/v1/chat/scheduled-tasks", false, s.chat},
			route{http.MethodPost, "/api/v1/chat/scheduled-tasks", false, s.chat},
			route{http.MethodPost, "/api/v1/chat/handoff", false, s.chat},
			route{http.MethodPost, "/api/v1/chat/start", false, s.chat},
			route{http.MethodPost, "/api/v1/chat/send", false, s.chat},
			route{http.MethodPost, "/api/v1/chat/upload", false, s.chat},
			route{http.MethodGet, "/api/v1/chat/pdf-support", false, s.chat},
			route{http.MethodPost, "/api/v1/chat/pdf-support", false, s.chat},
			route{http.MethodPost, "/api/v1/chat/decision", false, s.chat},
			route{http.MethodPost, "/api/v1/chat/config", false, s.chat},
			route{http.MethodPost, "/api/v1/chat/permissions", false, s.chat},
			route{http.MethodPost, "/api/v1/chat/goal", false, s.chat},
			route{http.MethodGet, "/api/v1/chat/git-diagnostic", false, s.chat},
			route{http.MethodPost, "/api/v1/chat/git-diagnostic", false, s.chat},
			route{http.MethodPost, "/api/v1/chat/collaboration", false, s.chat},
			route{http.MethodGet, "/api/v1/chat/changes", false, s.chat},
			route{http.MethodGet, "/api/v1/chat/files", false, s.chat},
			route{http.MethodGet, "/api/v1/chat/review", false, s.chat},
			route{http.MethodGet, "/api/v1/chat/install", false, s.chat},
			route{http.MethodGet, "/api/v1/chat/transcripts", false, s.chat},
			route{http.MethodGet, "/api/v1/chat/project", false, s.chat},
			route{http.MethodGet, "/api/v1/chat/media", false, s.chat},
			route{http.MethodPost, "/api/v1/chat/interrupt", false, s.chat},
			route{http.MethodPost, "/api/v1/chat/close", false, s.chat},
			route{http.MethodPost, "/api/v1/chat/stop", false, s.chat},
			route{http.MethodPost, "/api/v1/chat/forget", false, s.chat},
		)
	}

	if s.usage != nil {
		routes = append(routes,
			route{http.MethodGet, "/api/v1/usage", false, s.usage},
			route{http.MethodGet, "/api/v1/usage/quota", false, s.usage},
			route{http.MethodPost, "/api/v1/usage/evidence", false, s.usage},
		)
	}

	if s.maintenance != nil {
		root := "/api/v1/machine/maintenance"
		routes = append(routes,
			route{http.MethodGet, root, false, s.maintenance.ServeHTTP},
			route{http.MethodGet, root + "/verify", false, s.maintenance.ServeHTTP},
			route{http.MethodPost, root + "/check", false, s.maintenance.ServeHTTP},
			route{http.MethodPost, root + "/apply", false, s.maintenance.ServeHTTP},
		)
	}
	return routes
}

// Handler returns the router behind every check.
func (s *Server) Handler() http.Handler { return s.handler(s.routes()) }

func (s *Server) handler(routes []route) http.Handler {
	mux := http.NewServeMux()
	for _, r := range routes {
		pattern := r.path
		if pattern == "/" {
			pattern = "/{$}"
		}
		mux.HandleFunc(r.method+" "+pattern, r.handler)
	}
	return securityHeaders(s.checkHost(s.checkProvenance(s.requireSession(routes, mux))))
}

func (s *Server) httpServer() *http.Server {
	return &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    maxHeaderBytes,
		// Nothing about requests is written anywhere.
		ErrorLog: log.New(io.Discard, "", 0),
		// Otherwise net/http answers "OPTIONS *" itself, skipping every check.
		DisableGeneralOptionsHandler: true,
	}
}

// Serve answers requests until ctx ends, then closes the listener. Ending
// through ctx is not an error.
func (s *Server) Serve(ctx context.Context) error {
	defer s.clearNativeDirectoryGrants()
	srv := s.httpServer()
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(s.listener) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	s.clearNativeDirectoryGrants()
	deadline, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(deadline); err != nil {
		_ = srv.Close()
	}
	if err := <-failed; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (s *Server) clearNativeDirectoryGrants() {
	if native, ok := s.projects.(interface{ ClearNativeDirectoryGrants() }); ok {
		native.ClearNativeDirectoryGrants()
	}
}
