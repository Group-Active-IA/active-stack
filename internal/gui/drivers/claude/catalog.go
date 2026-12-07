package claude

import (
	"regexp"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const maxCatalogNames = 400

var commandName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9:_.-]{0,63}$`)

// learnCatalog keeps the commands and skills the CLI reported at the start of
// the session. Only well-formed names are kept.
func (s *conversation) learnCatalog(e wireEvent) *drivers.Catalog {
	clean := func(names []string) []string {
		out := []string{}
		for _, name := range names {
			if commandName.MatchString(name) && len(out) < maxCatalogNames {
				out = append(out, name)
			}
		}
		return out
	}
	catalog := &drivers.Catalog{Commands: clean(e.SlashCommands), Skills: clean(e.Skills)}
	known := make(map[string]bool, len(catalog.Commands)+len(catalog.Skills))
	for _, name := range append(append([]string{}, catalog.Commands...), catalog.Skills...) {
		known[name] = true
	}
	s.configMu.Lock()
	s.known = known
	s.configMu.Unlock()
	return catalog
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
