package claude

import (
	"regexp"
	"strconv"
	"strings"
)

// Effort levels and default level per Claude model, from the official docs
// (checked 2026-12-11):
//   - https://code.claude.com/docs/en/model-config
//   - https://platform.claude.com/docs/en/build-with-claude/effort
//
// Levels (Claude Code docs): "Fable models: low, medium, high, xhigh, max";
// "Opus 5.5, Sonnet 5.5, Haiku 5.5, Opus 5, Sonnet 5, Opus 4.8, and Opus 4.7:
// low, medium, high, xhigh, max"; "Opus 4.6 and Sonnet 4.6: low, medium, high,
// max". "Models not listed here do not support effort" (Haiku 4.5 among them).
//
// Defaults (Claude Code docs): "Fable 5.2, Opus 5.5, Sonnet 5.5, and Haiku 5.5
// default to medium, and Opus 4.7 defaults to xhigh. Other models in the effort
// levels table default to high."
//
// A level the model does not support falls back, in Claude Code, to "the
// highest supported level at or below the one you set".
//
// What initialize reports for a model always wins; this table only fills the
// gap for models it does not report. A model that is not here is unknown (the
// panel keeps claiming nothing about it), which is different from "no effort".

// effortSpec is what the table knows about one model.
type effortSpec struct {
	supports bool
	levels   []string
	def      string
}

var (
	fiveLevels = []string{"low", "medium", "high", "xhigh", "max"}
	fourLevels = []string{"low", "medium", "high", "max"}
)

var modelID = regexp.MustCompile(`^claude-(fable|opus|sonnet|haiku)-(\d+)(?:-(\d{1,2}))?(?:-\d{8})?$`)

// effortFor looks a resolved model id up ("claude-opus-4-8", with or without a
// "[1m]" suffix or a date suffix such as "-20251001"). known is false when the
// table says nothing about the model.
func effortFor(id string) (spec effortSpec, known bool) {
	match := modelID.FindStringSubmatch(strings.ToLower(strings.TrimSuffix(id, "[1m]")))
	if match == nil {
		return effortSpec{}, false
	}
	family := match[1]
	major, _ := strconv.Atoi(match[2])
	minor := 0
	if match[3] != "" {
		minor, _ = strconv.Atoi(match[3])
	}
	version := [2]int{major, minor}
	with := func(levels []string, def string) (effortSpec, bool) {
		return effortSpec{supports: true, levels: levels, def: def}, true
	}
	switch family {
	case "fable":
		if major >= 5 {
			if version == [2]int{5, 2} {
				return with(fiveLevels, "medium")
			}
			return with(fiveLevels, "high")
		}
	case "opus":
		switch version {
		case [2]int{5, 5}:
			return with(fiveLevels, "medium")
		case [2]int{5, 0}, [2]int{4, 8}:
			return with(fiveLevels, "high")
		case [2]int{4, 7}:
			return with(fiveLevels, "xhigh")
		case [2]int{4, 6}:
			return with(fourLevels, "high")
		}
	case "sonnet":
		switch version {
		case [2]int{5, 5}:
			return with(fiveLevels, "medium")
		case [2]int{5, 0}:
			return with(fiveLevels, "high")
		case [2]int{4, 6}:
			return with(fourLevels, "high")
		}
	case "haiku":
		switch version {
		case [2]int{5, 5}:
			return with(fiveLevels, "medium")
		case [2]int{4, 5}:
			// Listed nowhere in the docs: it takes no effort.
			return effortSpec{}, true
		}
	}
	return effortSpec{}, false
}

// declaredByTable completes a model initialize said nothing about (neither
// supportsEffort nor levels) with what the table knows about it. A model the CLI
// does report is left exactly as reported.
func declaredByTable(m wireModel) wireModel {
	if m.SupportsEffort != nil || len(m.EffortLevels) != 0 {
		return m
	}
	spec, known := effortForAny(m.Resolved, m.Value)
	if !known {
		return m
	}
	supports := spec.supports
	m.SupportsEffort = &supports
	if supports {
		m.EffortLevels = append([]string(nil), spec.levels...)
	}
	return m
}

// effortForAny tries each id in order and answers with the first the table knows.
func effortForAny(ids ...string) (effortSpec, bool) {
	for _, id := range ids {
		if id == "" {
			continue
		}
		if spec, known := effortFor(id); known {
			return spec, true
		}
	}
	return effortSpec{}, false
}
