package session

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"regexp"
	"strings"
)

// Delivery reports how the work of a session is being delivered. The GUI only
// observes it: the mode is decided by active-delivery during the work.
type Delivery struct {
	Mode        string `json:"mode,omitempty"`
	Source      string `json:"source,omitempty"`
	HandoffPath string `json:"handoffPath,omitempty"`
}

var deliveryID = regexp.MustCompile(`^[A-Z][A-Z0-9]*-[0-9]+$`)

// handoffMode returns the value of the "- **Modo:**" line of a handoff record.
func handoffMode(data []byte) string {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if value, ok := strings.CutPrefix(line, "- **Modo:**"); ok {
			switch strings.ToUpper(strings.TrimSpace(value)) {
			case "ODD":
				return "ODD"
			case "SDD":
				return "SDD"
			}
			return ""
		}
	}
	return ""
}

func (m *Manager) workItemOf(projectID, id string) (WorkItem, string, error) {
	if !historyID(projectID) || !historyID(id) {
		return WorkItem{}, "", ErrInvalid
	}
	if s := m.get(id); s != nil && s.info.ProjectID == projectID {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.info.WorkItem, s.info.Mode, nil
	}
	if c, err := m.getChat(projectID, id); err == nil {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.workItem, "", nil
	}
	if m.store != nil {
		for _, info := range m.store.List(projectID) {
			if info.ID == id {
				return info.WorkItem, info.Mode, nil
			}
		}
	}
	return WorkItem{}, "", ErrNotFound
}

// delivery derives the mode: handoff record first, then the mode recorded on the
// ficha when the session was linked, then the session's own mode.
func (m *Manager) delivery(projectID, id string) (Delivery, error) {
	item, sessionMode, err := m.workItemOf(projectID, id)
	if err != nil {
		return Delivery{}, err
	}
	if deliveryID.MatchString(item.ID) {
		root, err := m.resolver.OpenProject(projectID)
		if err != nil {
			return Delivery{}, ErrUnavailable
		}
		defer root.Close()
		path := "knowledge-base/entrega/" + item.ID + ".md"
		if data, err := readOwned(root, path, 64<<10); err == nil {
			if mode := handoffMode(data); mode != "" {
				return Delivery{Mode: mode, Source: "handoff", HandoffPath: path}, nil
			}
		}
	}
	if item.Mode == "ODD" || item.Mode == "SDD" {
		return Delivery{Mode: item.Mode, Source: "ficha"}, nil
	}
	if sessionMode == "ODD" || sessionMode == "SDD" {
		return Delivery{Mode: sessionMode, Source: "sesion"}, nil
	}
	return Delivery{}, nil
}

// link attaches a ficha to a live session that has none. Only the label changes:
// it never alters how the agent runs. The link is not persisted across restarts.
func (m *Manager) link(projectID, id string, item *WorkItem) error {
	if !historyID(projectID) || !historyID(id) {
		return ErrInvalid
	}
	validated, err := item.validated()
	if err != nil || validated.ID == "" {
		return ErrInvalid
	}
	if s := m.get(id); s != nil && s.info.ProjectID == projectID {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.info.WorkItem = validated
		return nil
	}
	c, err := m.getChat(projectID, id)
	if err != nil {
		return ErrNotFound
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.workItem = validated
	return nil
}

// installedTiers reads the permission level each agent was installed with from
// the machine's installation receipt (the profile configured for the quota
// capture). It shows what Active Stack configured: manual edits to an agent's
// own settings are not visible here.
func (m *Manager) installedTiers() map[string]string {
	if m.claudeQuotaHome == "" {
		return nil
	}
	root, err := os.OpenRoot(m.claudeQuotaHome)
	if err != nil {
		return nil
	}
	defer root.Close()
	data, err := readOwned(root, ".active-stack/installation.json", 1<<20)
	if err != nil {
		return nil
	}
	var receipt struct {
		Agents map[string]struct {
			Tier string `json:"tier"`
		} `json:"agents"`
	}
	if json.Unmarshal(data, &receipt) != nil {
		return nil
	}
	out := make(map[string]string)
	for agent, selection := range receipt.Agents {
		switch selection.Tier {
		case "estricto", "balanceado", "bypass":
			out[agent] = selection.Tier
		}
	}
	return out
}
