package session

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os/exec"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/consumption"
	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// ServeUsage protects usage and evidence with the normal local GUI auth router.
func (m *Manager) ServeUsage(w http.ResponseWriter, r *http.Request) {
	switch r.Method + " " + r.URL.Path {
	case "GET /api/v1/usage":
		m.mu.Lock()
		providers := make([]Program, 0, len(m.drivers))
		for agent, driver := range m.drivers {
			if _, ok := driver.(drivers.QuotaProvider); ok && driver.Capabilities().Quota {
				if p, ok := m.programs[agent]; ok {
					if _, err := exec.LookPath(p.Bin); err == nil {
						providers = append(providers, p)
					}
				}
			}
		}
		m.mu.Unlock()
		writeReply(w, struct {
			Sessions       []consumption.Snapshot `json:"sessions"`
			QuotaProviders []Program              `json:"quotaProviders"`
		}{m.consumption.List(), providers}, nil)
	case "GET /api/v1/usage/quota":
		agent := r.URL.Query().Get("agent")
		m.mu.Lock()
		provider, ok := m.drivers[agent].(drivers.QuotaProvider)
		closed := m.closed
		m.mu.Unlock()
		if !ok || closed {
			writeReply(w, drivers.Quota{}, nil)
			return
		}
		select {
		case m.quotaRead <- struct{}{}:
			defer func() { <-m.quotaRead }()
		default:
			writeReply(w, nil, ErrBusy)
			return
		}
		quota, err := provider.ReadQuota(r.Context())
		if err != nil {
			quota = drivers.Quota{}
		}
		writeReply(w, quota, nil)
	case "POST /api/v1/usage/evidence":
		var input struct {
			ProjectID string            `json:"projectId"`
			PullURL   string            `json:"pullUrl"`
			Draft     consumption.Draft `json:"draft"`
		}
		body := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10))
		body.DisallowUnknownFields()
		if body.Decode(&input) != nil || body.Decode(new(any)) != io.EOF {
			writeReply(w, nil, ErrInvalid)
			return
		}
		project, err := m.resolver.OpenProject(input.ProjectID)
		if err != nil {
			writeReply(w, nil, ErrNotFound)
			return
		}
		defer project.Close()
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		report, err := consumption.VerifyEvidence(ctx, project.Name(), input.PullURL, input.Draft)
		if err != nil {
			writeReply(w, nil, ErrInvalid)
			return
		}
		writeReply(w, report, nil)
	default:
		http.NotFound(w, r)
	}
}
