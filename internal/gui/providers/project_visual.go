package providers

import (
	"net/http"
	"os"
	"regexp"
	"strings"
)

// VisualMockup is the mockup decision recorded in one change's design.md.
type VisualMockup struct {
	Change   string `json:"change"`
	Decision string `json:"decision,omitempty"`
	Approval string `json:"approval,omitempty"`
	Verify   string `json:"verify,omitempty"`
}

// ProjectVisual is the visual policy the project recorded. Read only.
type ProjectVisual struct {
	Present  bool           `json:"present"`
	Mode     string         `json:"mode,omitempty"`
	Revision string         `json:"revision,omitempty"`
	Approval string         `json:"approval,omitempty"`
	Mockups  []VisualMockup `json:"mockups"`
}

const maxVisualChanges = 60

var visualField = regexp.MustCompile(`(?mi)^[\s>*_-]*(Mode|Revision|Approval|Decision|Visual verify):\*{0,2}\s*(.+?)\s*$`)

func visualFields(data []byte) map[string]string {
	out := map[string]string{}
	for _, m := range visualField.FindAllStringSubmatch(string(data), -1) {
		key := strings.ToLower(m[1])
		if _, seen := out[key]; seen {
			continue // the first one wins; later mentions are prose
		}
		value := strings.TrimSpace(strings.Trim(m[2], "*_`"))
		if len(value) > 120 {
			value = value[:120]
		}
		out[key] = strings.ToValidUTF8(value, "")
	}
	return out
}

func projectVisual(root *os.Root) ProjectVisual {
	out := ProjectVisual{Mockups: []VisualMockup{}}
	if data, err := readSummaryFile(root, "design-system/README.md", 256<<10); err == nil {
		f := visualFields(data)
		out.Present, out.Mode, out.Revision, out.Approval = true, f["mode"], f["revision"], f["approval"]
	}
	dir, err := root.Open("openspec/changes")
	if err != nil {
		return out
	}
	entries, _ := dir.ReadDir(-1)
	_ = dir.Close()
	for _, entry := range entries {
		if !entry.IsDir() || !changeName.MatchString(entry.Name()) || entry.Name() == "archive" || len(out.Mockups) >= maxVisualChanges {
			continue
		}
		data, err := readSummaryFile(root, "openspec/changes/"+entry.Name()+"/design.md", 512<<10)
		if err != nil {
			continue
		}
		f := visualFields(data)
		if f["decision"] == "" {
			continue
		}
		out.Mockups = append(out.Mockups, VisualMockup{Change: entry.Name(), Decision: f["decision"], Approval: f["approval"], Verify: f["visual verify"]})
	}
	return out
}

// ServeProjectVisual reports the recorded visual policy and mockup approvals.
func (r *ProjectRegistry) ServeProjectVisual(w http.ResponseWriter, req *http.Request) {
	root, err := r.OpenProject(req.URL.Query().Get("id"))
	if err != nil {
		writeProjectReply(w, http.StatusOK, nil, err)
		return
	}
	defer root.Close()
	writeProjectReply(w, http.StatusOK, projectVisual(root), nil)
}
