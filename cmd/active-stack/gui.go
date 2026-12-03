package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/gui/providers"
	"github.com/Group-Active-IA/active-stack/internal/gui/server"
	"github.com/Group-Active-IA/active-stack/internal/gui/session"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
	"github.com/Group-Active-IA/active-stack/web"
)

const guiDefaultPort = 7420

// guiEnv is what `active-stack gui` takes from the outside world.
type guiEnv struct {
	stdin          io.Reader
	stdout, stderr io.Writer
	lang           i18n.Lang // the saved preference
	version        string
	home           string
	open           func(url string) error
	// interrupt returns a context that ends when the person stops the command.
	// It is asked for after the port question, so Ctrl+C still ends the command
	// while it waits for an answer.
	interrupt func() (context.Context, context.CancelFunc)
}

type guiOptions struct {
	port   int
	noOpen bool
	help   bool
	lang   i18n.Lang
}

func runGUICommand(args []string) int { return runGUI(args, guiCommandEnv()) }

// guiCommandEnv is the real outside world of the command.
func guiCommandEnv() guiEnv {
	home, _ := os.UserHomeDir()
	return guiEnv{
		home:    home,
		stdin:   os.Stdin,
		stdout:  os.Stdout,
		stderr:  os.Stderr,
		lang:    preferredLang(),
		version: buildVersion,
		open:    openBrowser,
		interrupt: func() (context.Context, context.CancelFunc) {
			return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		},
	}
}

// parseGUIFlags reads the arguments. On error the returned language is still
// usable to report it.
func parseGUIFlags(args []string, preferred i18n.Lang) (guiOptions, error) {
	o := guiOptions{lang: preferred}
	var lang string
	fs := flag.NewFlagSet("gui", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.IntVar(&o.port, "port", guiDefaultPort, "")
	fs.BoolVar(&o.noOpen, "no-open", false, "")
	fs.StringVar(&lang, "lang", string(preferred), "")
	err := fs.Parse(args)
	if parsed, langErr := i18n.Parse(lang); langErr == nil {
		o.lang = parsed
	} else if err == nil {
		err = langErr
	}
	switch {
	case errors.Is(err, flag.ErrHelp):
		o.help = true
		return o, nil
	case err != nil:
		return o, err
	case fs.NArg() > 0:
		return o, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	case o.port < 1 || o.port > 65535:
		return o, fmt.Errorf("invalid port %d", o.port)
	}
	return o, nil
}

func runGUI(args []string, env guiEnv) int {
	o, err := parseGUIFlags(args, env.lang)
	usage := i18n.Tf(o.lang, "gui.usage", guiDefaultPort)
	if err != nil {
		fmt.Fprintf(env.stderr, "error: %v\n\n%s\n", err, usage)
		return 2
	}
	if o.help {
		fmt.Fprintln(env.stdout, usage)
		return 0
	}

	c, err := catalog.Load()
	if err != nil {
		fmt.Fprintln(env.stderr, i18n.Tf(o.lang, "gui.failed", err))
		return 1
	}
	catalogJSON, err := json.Marshal(providers.ProjectCatalog(c))
	if err != nil {
		fmt.Fprintln(env.stderr, i18n.Tf(o.lang, "gui.failed", err))
		return 1
	}
	frontend, _ := web.Assets()

	listener, code := guiListen(o, env)
	if listener == nil {
		return code
	}
	projects := providers.NewProjectRegistry(env.home)
	programs := providers.TerminalPrograms(c)
	guiPreferences, preferenceHandler := providers.GUIPreferences(env.home, programs)
	terminals := session.NewManager(projects, programs, session.NewContentStore(env.home))
	terminals.ConfigureClaudeQuota(env.home)
	projects.UseDashboardSessions(terminals)
	terminals.ConfigurePreferences(guiPreferences)
	defer terminals.Close()
	terminals.ConfigureClaudeChat()
	terminals.ConfigureCodexChat()
	terminals.ConfigureOpenCodeChat()
	foundation, err := providers.NewFoundation(projects, terminals, c)
	if err != nil {
		_ = listener.Close()
		fmt.Fprintln(env.stderr, i18n.Tf(o.lang, "gui.failed", err))
		return 1
	}
	restart := make(chan string, 1)
	machineActions := providers.MachineActions(c)
	srv, err := server.New(server.Options{
		Listener:       listener,
		Version:        env.version,
		Frontend:       frontend,
		CatalogJSON:    catalogJSON,
		MachineJSON:    providers.MachineJSON(c),
		MachineActions: machineActions,
		MachineMaintenance: providers.MachineMaintenance(machineActions, env.version, func(exe string) {
			restart <- exe
		}),
		Projects:  projects,
		Terminals: terminals.ServeTerminals,
		Chat:      terminals.ServeChat,
		Usage:     terminals.ServeUsage,
		AccessNotice: func(event server.AccessEvent) {
			if event == server.AccessRedeemed {
				fmt.Fprintln(env.stderr, i18n.T(o.lang, "gui.session.redeemed"))
			}
			if event == server.AccessRevoked {
				terminals.Close()
				fmt.Fprintln(env.stderr, i18n.T(o.lang, "gui.session.revoked"))
			}
		},
		Foundation:       foundation,
		ModelAssignments: providers.ModelAssignments(),
		GUIPreferences:   preferenceHandler,
		Page: server.PageText{
			Lang:       string(o.lang),
			Title:      i18n.T(o.lang, "gui.page.title"),
			Connecting: i18n.T(o.lang, "gui.page.connecting"),
			Connected:  i18n.T(o.lang, "gui.page.connected"),
			Failed:     i18n.T(o.lang, "gui.page.failed"),
		},
	})
	if err != nil {
		_ = listener.Close()
		fmt.Fprintln(env.stderr, i18n.Tf(o.lang, "gui.failed", err))
		return 1
	}

	ctx, stop := env.interrupt()
	defer stop()
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ctx) }()

	// The address is the only place the code is ever written.
	fmt.Fprintln(env.stdout, i18n.Tf(o.lang, "gui.listening", srv.URL()))
	fmt.Fprintln(env.stdout, i18n.T(o.lang, "gui.stop"))

	// A nil channel never delivers: nothing to wait for with --no-open.
	var opened chan error
	if !o.noOpen {
		opened = make(chan error, 1)
		go func() { opened <- env.open(srv.URL()) }()
	}
	for {
		select {
		case err := <-opened:
			if err != nil {
				fmt.Fprintln(env.stderr, i18n.Tf(o.lang, "gui.browser.failed", err))
			}
			opened = nil
		case exe := <-restart:
			stop()
			if err := <-served; err != nil {
				fmt.Fprintln(env.stderr, i18n.Tf(o.lang, "gui.failed", err))
			}
			return restartGUI(exe, listener.Addr().(*net.TCPAddr).Port, o, env)
		case err := <-served:
			select {
			case exe := <-restart:
				return restartGUI(exe, listener.Addr().(*net.TCPAddr).Port, o, env)
			default:
			}
			if err != nil {
				fmt.Fprintln(env.stderr, i18n.Tf(o.lang, "gui.failed", err))
				return 1
			}
			fmt.Fprintln(env.stdout, i18n.T(o.lang, "gui.stopped"))
			return 0
		}
	}
}

func restartGUI(exe string, port int, o guiOptions, env guiEnv) int {
	restored, err := providers.RestartPanel(exe, port, string(o.lang), o.noOpen, env.stdout, env.stderr)
	if restored {
		fmt.Fprintln(env.stderr, i18n.T(o.lang, "gui.update.restored"))
	}
	if err != nil {
		fmt.Fprintln(env.stderr, i18n.Tf(o.lang, "gui.failed", err))
		return 1
	}
	return 0
}

// guiListen opens the requested port. If it cannot, it offers a free one and
// uses it only when the person accepts. A nil listener comes with the exit code.
func guiListen(o guiOptions, env guiEnv) (net.Listener, int) {
	listener, err := server.Listen(o.port)
	if err == nil {
		return listener, 0
	}
	fmt.Fprintln(env.stderr, i18n.Tf(o.lang, "gui.port.unavailable", o.port, err))
	// The offered port stays open while asking, so nobody takes it meanwhile.
	offered, err := server.Listen(0)
	if err != nil {
		fmt.Fprintln(env.stderr, i18n.Tf(o.lang, "gui.failed", err))
		return nil, 1
	}
	port := offered.Addr().(*net.TCPAddr).Port
	fmt.Fprint(env.stdout, i18n.Tf(o.lang, "gui.port.offer", port))
	// A closed input reads as an empty line: no.
	answer, _ := bufio.NewReader(env.stdin).ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes", "s", "si", "sí":
		return offered, 0
	}
	_ = offered.Close()
	fmt.Fprintln(env.stderr, i18n.Tf(o.lang, "gui.port.declined", port))
	return nil, 1
}
