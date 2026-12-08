package providers

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"
)

// DeliveryChange is one active OpenSpec change as the openspec CLI reports it.
type DeliveryChange struct {
	Name             string `json:"name"`
	CompletedTasks   int    `json:"completedTasks"`
	TotalTasks       int    `json:"totalTasks"`
	Status           string `json:"status"`
	PlanningComplete bool   `json:"planningComplete"`
}

// DeliveryHandoff is one ODD hand-off file in knowledge-base/entrega.
type DeliveryHandoff struct {
	ID       string `json:"id"`
	Modified string `json:"modified"`
}

// ProjectDelivery is the real state of how the work is being delivered.
type ProjectDelivery struct {
	// OpenSpec is "missing" (no openspec/ folder), "unavailable" (CLI absent or failed) or "available".
	OpenSpec string            `json:"openspec"`
	Changes  []DeliveryChange  `json:"changes"`
	Handoffs []DeliveryHandoff `json:"handoffs"`
}

var changeName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,80}$`)

const (
	maxDeliveryChanges  = 30
	maxDeliveryStatuses = 8
)

// openspecJSON runs one fixed, read-only openspec command in the project folder.
func openspecJSON(ctx context.Context, binary, dir string, out any, args ...string) bool {
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "OPENSPEC_TELEMETRY=0", "NO_COLOR=1", "CI=1")
	cmd.WaitDelay = time.Second
	data, err := cmd.Output()
	return err == nil && json.Unmarshal(data, out) == nil
}

func projectDelivery(ctx context.Context, root *os.Root) ProjectDelivery {
	out := ProjectDelivery{OpenSpec: "missing", Changes: []DeliveryChange{}, Handoffs: []DeliveryHandoff{}}
	if dir, err := root.Open("knowledge-base/entrega"); err == nil {
		entries, _ := dir.ReadDir(-1)
		_ = dir.Close()
		for _, entry := range entries {
			if !entry.Type().IsRegular() || !workItemFile.MatchString(entry.Name()) || len(out.Handoffs) >= 200 {
				continue
			}
			info, err := entry.Info()
			if err != nil {
				continue
			}
			out.Handoffs = append(out.Handoffs, DeliveryHandoff{ID: strings.TrimSuffix(entry.Name(), ".md"), Modified: info.ModTime().UTC().Format(time.RFC3339)})
		}
		slices.SortFunc(out.Handoffs, func(a, b DeliveryHandoff) int { return strings.Compare(b.Modified, a.Modified) })
	}
	if info, err := root.Stat("openspec"); err != nil || !info.IsDir() {
		return out
	}
	out.OpenSpec = "unavailable"
	binary, err := exec.LookPath("openspec")
	if err != nil {
		return out
	}
	var listed struct {
		Changes []DeliveryChange `json:"changes"`
	}
	if !openspecJSON(ctx, binary, root.Name(), &listed, "list", "--json") {
		return out
	}
	out.OpenSpec = "available"
	statuses := 0
	for _, change := range listed.Changes {
		if len(out.Changes) >= maxDeliveryChanges || !changeName.MatchString(change.Name) {
			continue
		}
		change.PlanningComplete = change.Status == "complete"
		if !change.PlanningComplete && statuses < maxDeliveryStatuses {
			statuses++
			var detail struct {
				PlanningComplete bool `json:"isPlanningComplete"`
			}
			if openspecJSON(ctx, binary, root.Name(), &detail, "status", "--change", change.Name, "--json") {
				change.PlanningComplete = detail.PlanningComplete
			}
		}
		out.Changes = append(out.Changes, change)
	}
	return out
}

// ServeProjectDelivery reports hand-offs and OpenSpec changes. Read only.
func (r *ProjectRegistry) ServeProjectDelivery(w http.ResponseWriter, req *http.Request) {
	root, err := r.OpenProject(req.URL.Query().Get("id"))
	if err != nil {
		writeProjectReply(w, http.StatusOK, nil, err)
		return
	}
	defer root.Close()
	ctx, cancel := context.WithTimeout(req.Context(), 10*time.Second)
	defer cancel()
	writeProjectReply(w, http.StatusOK, projectDelivery(ctx, root), nil)
}
