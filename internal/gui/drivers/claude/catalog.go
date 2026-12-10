package claude

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const maxCatalogNames = 400

// maxDescription bounds a command description shown in the "/" menu, in bytes.
const maxDescription = 200

// cleanDescription keeps one short line of valid UTF-8, with no control characters.
func cleanDescription(text string) string {
	text = strings.ToValidUTF8(text, "")
	text = strings.Join(strings.FieldsFunc(text, func(r rune) bool { return unicode.IsControl(r) }), " ")
	text = strings.TrimSpace(text)
	if len(text) <= maxDescription {
		return text
	}
	cut := maxDescription - len("…")
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return strings.TrimSpace(text[:cut]) + "…"
}

var commandName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9:_.-]{0,63}$`)

// learnCatalog keeps the commands and skills the CLI reported at the start of
// the session. Only well-formed names are kept.
func (s *conversation) learnCatalog(e wireEvent) *drivers.Catalog {
	return s.learnNames(e.SlashCommands, e.Skills)
}

// catalogRequestID names the "initialize" request sent when the chat starts.
// The CLI reports its commands on "init" only after the first message, so
// without this request a first message that is itself a command ("/…") would
// be refused as unknown.
const catalogRequestID = "catalog-initialize"

// learnNames builds and keeps the catalog from plain lists of names.
func (s *conversation) learnNames(commands, skills []string) *drivers.Catalog {
	clean := func(names []string) []string {
		out := []string{}
		for _, name := range names {
			if commandName.MatchString(name) && len(out) < maxCatalogNames {
				out = append(out, name)
			}
		}
		return out
	}
	catalog := &drivers.Catalog{Commands: clean(commands), Skills: clean(skills)}
	known := make(map[string]bool, len(catalog.Commands)+len(catalog.Skills))
	for _, name := range append(append([]string{}, catalog.Commands...), catalog.Skills...) {
		known[name] = true
	}
	s.configMu.Lock()
	s.known = known
	s.configMu.Unlock()
	s.catalogOnce.Do(func() {
		if s.catalogReady != nil {
			close(s.catalogReady)
		}
	})
	return catalog
}

// catalogWait bounds how long a first "/" message waits for the CLI's list.
const catalogWait = 15 * time.Second

// awaitCatalog holds a message that starts with "/" until the CLI has reported
// its commands, so a command sent right after the chat opens is not refused
// only because the list has not arrived yet. It gives up after catalogWait.
func (s *conversation) awaitCatalog(ctx context.Context, text string) {
	if s.catalogReady == nil || !strings.HasPrefix(strings.TrimSpace(text), "/") {
		return
	}
	timer := time.NewTimer(catalogWait)
	defer timer.Stop()
	select {
	case <-s.catalogReady:
	case <-ctx.Done():
	case <-s.ctx.Done():
	case <-timer.C:
	}
}

// allowedSlash accepts a message that starts with "/" only when the first word
// is a command or skill this very session reported. Anything else is refused,
// so a made-up or mistyped command never reaches the agent.
func (s *conversation) allowedSlash(text string) bool {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "/") {
		return true
	}
	fields := strings.Fields(text[1:])
	if len(fields) == 0 {
		return false
	}
	name := fields[0]
	s.configMu.Lock()
	defer s.configMu.Unlock()
	return s.known[name]
}
