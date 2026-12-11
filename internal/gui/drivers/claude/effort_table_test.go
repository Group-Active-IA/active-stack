package claude

import (
	"slices"
	"testing"
)

func TestEffortTableFollowsTheOfficialDocs(t *testing.T) {
	five := []string{"low", "medium", "high", "xhigh", "max"}
	four := []string{"low", "medium", "high", "max"}
	cases := []struct {
		id       string
		supports bool
		levels   []string
		def      string
	}{
		{"claude-haiku-4-5", false, nil, ""},
		{"claude-haiku-4-5-20251001", false, nil, ""},
		{"claude-haiku-4-5[1m]", false, nil, ""},
		{"claude-haiku-5-5", true, five, "medium"},
		{"claude-opus-4-6", true, four, "high"},
		{"claude-opus-4-6[1m]", true, four, "high"},
		{"claude-opus-4-7", true, five, "xhigh"},
		{"claude-opus-4-8", true, five, "high"},
		{"claude-opus-5", true, five, "high"},
		{"claude-opus-5-5", true, five, "medium"},
		{"claude-opus-5-5-20261001[1m]", true, five, "medium"},
		{"claude-sonnet-4-6", true, four, "high"},
		{"claude-sonnet-5-5", true, five, "medium"},
		{"claude-fable-5-1", true, five, "high"},
		{"claude-fable-5-2", true, five, "medium"},
	}
	for _, c := range cases {
		spec, known := effortFor(c.id)
		if !known || spec.supports != c.supports || !slices.Equal(spec.levels, c.levels) || spec.def != c.def {
			t.Errorf("%s = %+v known=%v", c.id, spec, known)
		}
	}
}

func TestEffortTableLeavesUnknownModelsUnknown(t *testing.T) {
	for _, id := range []string{"", "opus", "default", "claude-opus-4-1", "claude-3-5-haiku", "claude-sonnet-4-5", "gpt-5"} {
		if _, known := effortFor(id); known {
			t.Errorf("%q should be unknown", id)
		}
	}
}

func TestInitializeWinsOverTheTable(t *testing.T) {
	yes := true
	reported := declaredByTable(wireModel{Value: "haiku", Resolved: "claude-haiku-4-5", SupportsEffort: &yes, EffortLevels: []string{"low"}})
	if reported.SupportsEffort == nil || !*reported.SupportsEffort || len(reported.EffortLevels) != 1 {
		t.Fatalf("reported = %+v", reported)
	}
	silent := declaredByTable(wireModel{Value: "haiku", Resolved: "claude-haiku-4-5"})
	if silent.SupportsEffort == nil || *silent.SupportsEffort || len(silent.EffortLevels) != 0 {
		t.Fatalf("silent = %+v", silent)
	}
	options := modelOptions([]wireModel{{Value: "opus46", Name: "Opus", Resolved: "claude-opus-4-6"}})
	if len(options) != 1 || options[0].SupportsEffort == nil || !*options[0].SupportsEffort || len(options[0].Efforts) != 4 {
		t.Fatalf("options = %+v", options)
	}
}

func TestChangingModelUsesTheTableForTheEffortInUse(t *testing.T) {
	s := configurable(t)
	s.effort = "xhigh"
	if s.keepsEffort("claude-opus-4-6") || !s.keepsEffort("claude-opus-4-7") || s.keepsEffort("claude-haiku-4-5") || !s.keepsEffort("claude-unknown-9") {
		t.Fatal("keepsEffort does not follow the table")
	}
}
