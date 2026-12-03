package server

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The visual interface never reads agent credentials. These tests keep its code
// without the means to read files, run programs or send data elsewhere, so that
// guarantee does not depend on reviewing every change. Whoever needs to widen a
// list does it here, in plain sight of the reviewer.

const internalPackages = "github.com/Group-Active-IA/active-stack/internal/"

// rules say what one Go source may use.
type rules struct {
	imports []string
	// selectors closes, for each package listed, what may be used from it. The
	// other allowed packages have nothing that reaches outside the process.
	selectors map[string][]string
	// external lists the names a source may take from other files of its own
	// package. It is ignored when wholePackage is set.
	external []string
	// wholePackage means every file of the package follows these rules.
	wholePackage bool
}

// serverRules apply to every source of this package.
var serverRules = rules{
	wholePackage: true,
	imports: []string{
		"context",
		"crypto/rand",
		"crypto/subtle",
		"embed",
		"encoding/base64",
		"encoding/json",
		"errors",
		"html",
		"io",
		"io/fs",
		"log",
		"net",
		"net/http",
		"strconv",
		"strings",
		"sync",
		"time",
	},
	selectors: map[string][]string{
		// A logger of its own only, so nothing reaches the process output.
		"log": {"New"},
		// Listening only: no connection ever starts here.
		"net": {"Listen", "Listener", "ParseIP", "TCPAddr"},
		// The only filesystem access is to the caller-provided embedded frontend.
		"io/fs": {"FS", "ReadFile", "ValidPath"},
		// Serving only: no client or on-disk file serving.
		"net/http": {
			"Cookie", "ErrServerClosed", "Error", "Handler", "HandlerFunc",
			"MaxBytesReader", "MethodGet", "MethodHead", "MethodPost",
			"NewServeMux", "Request", "ResponseWriter", "SameSiteStrictMode",
			"Server", "SetCookie", "StatusBadRequest", "StatusForbidden",
			"StatusInternalServerError", "StatusNoContent", "StatusUnauthorized", "StatusNotFound",
		},
	},
}

// commandRules cover each source of `active-stack gui` in cmd/active-stack.
var commandRules = map[string]rules{
	// The terminal and the interrupt signal are all it takes from the system.
	// From the rest of package main: the saved language, the version and the
	// browser launcher.
	"gui.go": {
		imports: []string{
			"bufio", "context", "encoding/json", "errors", "flag", "fmt", "io", "io/fs", "net", "os",
			"os/signal", "strings", "syscall",
			internalPackages + "catalog",
			internalPackages + "gui/providers",
			internalPackages + "gui/server",
			internalPackages + "gui/session",
			internalPackages + "i18n",
			"github.com/Group-Active-IA/active-stack/web",
		},
		selectors: map[string][]string{
			internalPackages + "gui/session":              {"NewManager", "NewContentStore"},
			"encoding/json":                               {"Marshal", "NewEncoder"},
			internalPackages + "catalog":                  {"Load"},
			internalPackages + "gui/providers":            {"ProjectCatalog", "MachineJSON", "MachineActions", "MachineMaintenance", "RestartPanel", "NewProjectRegistry", "ModelAssignments", "TerminalPrograms", "NewFoundation", "GUIPreferences"},
			"github.com/Group-Active-IA/active-stack/web": {"Assets"},
			"fmt":                           {"Errorf", "Fprint", "Fprintf", "Fprintln"},
			"net":                           {"Listener", "TCPAddr"},
			"os":                            {"Interrupt", "Stderr", "Stdin", "Stdout", "UserHomeDir"},
			"os/signal":                     {"NotifyContext"},
			"syscall":                       {"SIGTERM"},
			internalPackages + "gui/server": {"Listen", "New", "Options", "PageText", "AccessEvent", "AccessRedeemed", "AccessRevoked"},
			internalPackages + "i18n":       {"Lang", "Parse", "T", "Tf"},
		},
		external: []string{"buildVersion", "openBrowser", "preferredLang", "guiManagedStartup", "guiWorkerFlag", "runGUIWorker", "runManagedGUI"},
	},
	"gui_managed.go": {
		imports: []string{
			"context", "encoding/json", "errors", "fmt", "os", "strconv", "time",
			internalPackages + "gui/launchcontrol", internalPackages + "gui/launchproc",
			internalPackages + "gui/providers", internalPackages + "i18n",
		},
		selectors: map[string][]string{
			"os":                                   {"Executable", "Getpid"},
			"encoding/json":                        {"NewEncoder", "Unmarshal"},
			internalPackages + "gui/launchcontrol": {"Acquire", "ErrRunning", "ErrNotRunning", "Inspect", "Stop", "Info"},
			internalPackages + "gui/launchproc":    {"Start", "ErrWorkerUnreaped"},
			internalPackages + "gui/providers":     {"RestartPanelUsing", "ErrPanelAlreadyRunning", "ErrUnreapedPanel"},
			internalPackages + "i18n":              {"T", "Tf"},
		},
		external: []string{"guiEnv", "guiOptions", "guiResult", "writeGUIResult", "parseGUIFlags", "serveGUI"},
	},
	// Only the browser program runs directly from the GUI command.
	"gui_browser.go": {
		imports: []string{"os/exec", "runtime", "time"},
		selectors: map[string][]string{
			"os/exec": {"Command"},
			"runtime": {"GOOS"},
		},
	},
}

// bannedMethods reach the disk, open other addresses or collect what a program
// prints, whatever they are called on.
var bannedMethods = []string{
	"CombinedOutput", "ListenAndServe", "ListenAndServeTLS", "Output", "ServeTLS", "StderrPipe", "StdoutPipe",
}

func parseSource(t *testing.T, name string, source any) *ast.File {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), name, source, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	return file
}

// violations returns what in a Go source goes beyond its rules.
func violations(t *testing.T, name string, source any, r rules) []string {
	t.Helper()
	file := parseSource(t, name, source)
	var found []string
	packages := map[string]string{} // local name -> import path
	for _, spec := range file.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		if !slices.Contains(r.imports, path) {
			found = append(found, "import "+path)
		}
		local := path[strings.LastIndex(path, "/")+1:]
		if spec.Name != nil && spec.Name.Name != "_" {
			local = spec.Name.Name
			if local == "." {
				found = append(found, "dot import "+path)
			}
		}
		packages[local] = path
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			// These builtins write straight to the process error output.
			if f, ok := ast.Unparen(n.Fun).(*ast.Ident); ok && f.Obj == nil && (f.Name == "print" || f.Name == "println") {
				found = append(found, "use "+f.Name)
			}
		case *ast.SelectorExpr:
			if slices.Contains(bannedMethods, n.Sel.Name) {
				found = append(found, "call "+n.Sel.Name)
			}
			pkg, ok := ast.Unparen(n.X).(*ast.Ident)
			if !ok {
				return true
			}
			path := packages[pkg.Name]
			if allowed, closed := r.selectors[path]; closed && !slices.Contains(allowed, n.Sel.Name) {
				found = append(found, "use "+path+"."+n.Sel.Name)
			}
		}
		return true
	})
	if !r.wholePackage {
		for _, ident := range file.Unresolved {
			_, imported := packages[ident.Name]
			if !imported && types.Universe.Lookup(ident.Name) == nil && !slices.Contains(r.external, ident.Name) {
				found = append(found, "external name "+ident.Name)
			}
		}
	}
	// Only the page assets may be built into the binary.
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if pattern, ok := strings.CutPrefix(comment.Text, "//go:embed "); ok {
				for _, p := range strings.Fields(pattern) {
					if !strings.HasPrefix(p, "assets/") || strings.Contains(p, "..") {
						found = append(found, "embed "+p)
					}
				}
			}
		}
	}
	return found
}

// sourcesMatching returns the non-test Go files that match pattern.
func sourcesMatching(t *testing.T, pattern string) []string {
	t.Helper()
	matches, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatal(err)
	}
	sources := slices.DeleteFunc(matches, func(name string) bool { return strings.HasSuffix(name, "_test.go") })
	if len(sources) == 0 {
		t.Fatalf("no sources match %s", pattern)
	}
	return sources
}

func commandSource(name string) string {
	return filepath.Join("..", "..", "..", "cmd", "active-stack", name)
}

func TestServerCannotReadFiles(t *testing.T) {
	for _, name := range sourcesMatching(t, "*.go") {
		for _, found := range violations(t, name, nil, serverRules) {
			t.Errorf("%s: %s goes beyond what the server may use", name, found)
		}
	}
}

func TestCommandCannotReadFiles(t *testing.T) {
	var checked []string
	for _, path := range sourcesMatching(t, commandSource("gui*.go")) {
		name := filepath.Base(path)
		r, ok := commandRules[name]
		if !ok {
			t.Errorf("%s has no rules: add them to commandRules", name)
			continue
		}
		checked = append(checked, name)
		for _, found := range violations(t, path, nil, r) {
			t.Errorf("%s: %s goes beyond what the command may use", name, found)
		}
	}
	want := slices.Sorted(maps.Keys(commandRules))
	slices.Sort(checked)
	if !slices.Equal(checked, want) {
		t.Errorf("checked %v, want %v", checked, want)
	}
}

// launcherViolations returns how a source differs from running the one program
// browserCommand names.
func launcherViolations(t *testing.T, name string, source any) []string {
	t.Helper()
	var found []string
	runs, uses, assignments := 0, 0, 0
	isIdent := func(e ast.Expr, name string) bool {
		ident, ok := ast.Unparen(e).(*ast.Ident)
		return ok && ident.Name == name
	}
	isExec := func(e ast.Expr) bool {
		sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
		return ok && isIdent(sel.X, "exec")
	}
	ast.Inspect(parseSource(t, name, source), func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if isExec(n) {
				uses++
			}
		case *ast.CallExpr:
			if isExec(n.Fun) && len(n.Args) == 2 && n.Ellipsis.IsValid() &&
				isIdent(n.Args[0], "name") && isIdent(n.Args[1], "args") {
				runs++
			}
		case *ast.AssignStmt:
			for _, target := range n.Lhs {
				if index, ok := target.(*ast.IndexExpr); ok {
					target = index.X
				}
				if !isIdent(target, "name") && !isIdent(target, "args") {
					continue
				}
				assignments++
				call, ok := n.Rhs[0].(*ast.CallExpr)
				if !ok || !isIdent(call.Fun, "browserCommand") {
					found = append(found, "name or args set by something else than browserCommand")
				}
			}
		}
		return true
	})
	if runs != 1 || uses != 1 {
		found = append(found, "os/exec must be used once, as exec.Command(name, args...)")
	}
	if assignments != 2 {
		found = append(found, "name and args must be set once, from browserCommand")
	}
	return found
}

func TestBrowserLauncherRunsOneProgram(t *testing.T) {
	for _, found := range launcherViolations(t, commandSource("gui_browser.go"), nil) {
		t.Error(found)
	}
}

// The checkers themselves must notice each way in.
func TestFileAccessIsDetected(t *testing.T) {
	for source, want := range map[string]string{
		`import "os"
		 var _, _ = os.ReadFile("x")`: "import os",
		`import "io/ioutil"
		 var _ = ioutil.Discard`: "import io/ioutil",
		`import "path/filepath"
		 var _ = filepath.Base`: "import path/filepath",
		`import "github.com/Group-Active-IA/active-stack/internal/agents"
		 var _ = agents.NewDefaultRegistry`: "import github.com/Group-Active-IA/active-stack/internal/agents",
		`import "net/http"
		 var _ = http.Dir("/")`: "use net/http.Dir",
		`import h "net/http"
		 var _ = h.ServeFile`: "use net/http.ServeFile",
		`import . "net/http"
		 var _ = Dir("/")`: "dot import net/http",
		`import "net/http"
		 var _ = (http).Get`: "use net/http.Get",
		`import "net/http"
		 var _ = http.DefaultClient`: "use net/http.DefaultClient",
		`import "net"
		 var _, _ = net.Dial("udp4", "198.51.100.1:9")`: "use net.Dial",
		`import "log"
		 func f() { log.Println("x") }`: "use log.Println",
		`func f() { println("x") }`: "use println",
		`import "net/http"
		 func f(s *http.Server) { _ = s.ListenAndServeTLS("a", "b") }`: "call ListenAndServeTLS",
		`import _ "embed"
		 //go:embed ../secret
		 var b []byte`: "embed ../secret",
	} {
		found := violations(t, "sample.go", "package sample\n"+source, serverRules)
		if !slices.Contains(found, want) {
			t.Errorf("not detected: %s (found %v)", want, found)
		}
	}

	for source, want := range map[string]string{
		`import "os"
		 var _, _ = os.Open("x")`: "use os.Open",
		`import "syscall"
		 var _, _ = syscall.Open("x", 0, 0)`: "use syscall.Open",
		`import "os/exec"
		 var _ = exec.Command("cat", "x")`: "import os/exec",
		`import "fmt"
		 func f() { fmt.Println("x") }`: "use fmt.Println",
		`var _ = readFromAnotherFile()`: "external name readFromAnotherFile",
		`import "github.com/Group-Active-IA/active-stack/internal/i18n"
		 var _ = i18n.Load`: "use github.com/Group-Active-IA/active-stack/internal/i18n.Load",
	} {
		found := violations(t, "sample.go", "package main\n"+source, commandRules["gui.go"])
		if !slices.Contains(found, want) {
			t.Errorf("not detected in the command: %s (found %v)", want, found)
		}
	}

	const launcher = `package main
		import "os/exec"
		func f(url string) { name, args := browserCommand("linux", url); %s }`
	if found := launcherViolations(t, "sample.go", strings.Replace(launcher, "%s", `_ = exec.Command(name, args...)`, 1)); len(found) != 0 {
		t.Errorf("the expected launcher is rejected: %v", found)
	}
	for _, body := range []string{
		`_, _, _ = name, args, exec.Command("cat", url)`,
		`_ = exec.Command(name, args...); _ = exec.Command("cat", url)`,
		`name = "cat"; _ = exec.Command(name, args...)`,
		`args[0] = "x"; _ = exec.Command(name, args...)`,
		`run := exec.Command; _ = run(name, args...)`,
	} {
		if found := launcherViolations(t, "sample.go", strings.Replace(launcher, "%s", body, 1)); len(found) == 0 {
			t.Errorf("launcher not detected: %s", body)
		}
	}
}
