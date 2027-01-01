package permissions

import (
	"encoding/json"

	"github.com/Group-Active-IA/active-stack/internal/filemerge"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

const (
	wildcard = "*"
	allowed  = `"allow"`
	denied   = `"deny"`
)

// legacyOpencodeBash are the bash rules that earlier versions wrote, always
// together.
var legacyOpencodeBash = []string{
	"git commit *", "git push *", "git push --force *", "git push", "git rebase *", "git reset --hard *",
}

var allTiers = []model.PermissionTier{model.TierEstricto, model.TierBalanceado, model.TierBypass}

// opencodeOverlayFor is composeOpencodeOverlay plus the rules that the user
// already has in base. A rule belongs to the stack when it is identical to one
// that a tier writes; the others are the user's and stay, in their order. A
// "deny" needs more evidence, see stackTiers: in doubt it is the user's.
//
// OpenCode applies the last rule that matches, so bash goes: default of the
// tier, its allowed commands, the user's rules, and the deny floor at the end.
// What the user denies is never opened.
func opencodeOverlayFor(base []byte, tier model.PermissionTier) []byte {
	overlay := composeOpencodeOverlay(tier)
	object, err := filemerge.ParseJSONObject(base)
	if err != nil || object["permission"] == nil {
		return overlay // a base that cannot be read stops the merge that follows
	}
	baseMembers, err := filemerge.JSONMembers(base)
	if err != nil {
		return overlay
	}
	user := newRules(member(baseMembers, "permission"))
	bashFrom, toolsFrom := stackTiers(user)
	stack := newRules(rawObject(opencodeRules(tier)))

	// The user's entries for other tools, wildcards included, go first and keep
	// their order. Each tool of the tier then gets the rules that apply to it.
	var out []filemerge.JSONMember
	stale := map[string]bool{}
	for _, tool := range user.members {
		from := allTiers
		if string(tool.Value) == denied {
			from = toolsFrom
		}
		stale[tool.Key] = tool.Key != "bash" && writes(from, tool.Key, tool.Value)
		if stack.get(tool.Key) == nil && !stale[tool.Key] {
			out = append(out, tool)
		}
	}
	for _, tool := range stack.members {
		applied := rulesFor(tool.Key, user.members, stale)
		if tool.Key == "bash" {
			others := rulesFor("bash", user.without("bash"), stale)
			applied = withoutStackBash(applied, others, bashFrom)
		}
		out = append(out, filemerge.JSONMember{Key: tool.Key, Value: mergeTool(tool.Key, tool.Value, applied)})
	}

	encoded, err := json.Marshal(map[string]any{"permission": map[string]any{"__replace__": rawObject(out)}})
	if err != nil {
		return overlay
	}
	return encoded
}

// mergeTool joins the value of the tier for one tool with the user's rules.
func mergeTool(key string, tier json.RawMessage, mine rules) json.RawMessage {
	var first, open, floor []filemerge.JSONMember
	for _, rule := range newRules(tier).members {
		switch {
		case rule.Key == wildcard:
			first = append(first, rule)
		case string(rule.Value) == denied:
			floor = append(floor, rule)
		default:
			open = append(open, rule)
		}
	}
	if string(mine.get(wildcard)) == denied {
		first = []filemerge.JSONMember{{Key: wildcard, Value: json.RawMessage(denied)}}
		open = nil // they would open part of what the user closed
	}

	last := rules{floor}
	var kept []filemerge.JSONMember
	for _, rule := range mine.members {
		if rule.Key != wildcard && last.get(rule.Key) == nil {
			kept = append(kept, rule)
		}
	}
	out := first
	for _, rule := range open {
		if (rules{kept}).get(rule.Key) == nil {
			out = append(out, rule)
		}
	}
	out = append(append(out, kept...), floor...)
	if len(out) == 1 && key != "bash" {
		return out[0].Value
	}
	return rawObject(out)
}

// rulesFor lists the rules that apply to a tool: the ones of every entry whose
// name matches it, in order. A repeated pattern counts where it is last. What a
// later catch-all overrides is dropped: the stack writes its defaults first, so
// an overridden "allow" would work again. A stale entry is one that the stack
// wrote: it still overrides, but does not count as a rule of the user.
func rulesFor(tool string, entries []filemerge.JSONMember, stale map[string]bool) rules {
	var applied rules
	for _, entry := range entries {
		if !matchesTool(entry.Key, tool) {
			continue
		}
		for _, rule := range newRules(entry.Value).members {
			if rule.Key == wildcard {
				applied = applied.upTo(string(rule.Value))
			}
			if stale[entry.Key] {
				continue
			}
			applied = rules{append(applied.without(rule.Key), rule)}
		}
	}
	return applied
}

// stackTiers returns the tiers that an earlier install may have written. For
// bash, the ones whose default and "deny" rules are all there. For the other
// tools, the one of those that the file resembles most: the user may have
// changed some values since. Without a clear winner there is none.
func stackTiers(user rules) (bash, tools []model.PermissionTier) {
	mine := newRules(user.get("bash"))
	best := -1
	for _, tier := range allTiers {
		complete, same := true, 0
		for _, tool := range opencodeRules(tier) {
			if tool.Key != "bash" {
				if string(user.get(tool.Key)) == string(tool.Value) {
					same++
				}
				continue
			}
			for _, rule := range newRules(tool.Value).members {
				equal := string(mine.get(rule.Key)) == string(rule.Value)
				if equal {
					same++
				} else if rule.Key == wildcard || string(rule.Value) == denied {
					complete = false
				}
			}
		}
		if !complete {
			continue
		}
		bash = append(bash, tier)
		if same > best {
			best, tools = same, []model.PermissionTier{tier}
		} else if same == best {
			tools = nil
		}
	}
	return bash, tools
}

// withoutStackBash drops the bash rules that the stack wrote. from are the
// tiers that may have written the "deny" ones. A rule that changes one of the
// user's wildcard entries, others, is the user's too.
func withoutStackBash(mine, others rules, from []model.PermissionTier) rules {
	legacy := map[string]bool{}
	for _, key := range legacyOpencodeBash {
		if string(mine.get(key)) != `"ask"` {
			legacy = nil
			break
		}
		legacy[key] = true
	}
	var out []filemerge.JSONMember
	for _, rule := range mine.members {
		tiers := allTiers
		if string(rule.Value) == denied {
			tiers = from
		}
		stale := legacy[rule.Key]
		for _, tier := range tiers {
			bash := newRules(rules{opencodeRules(tier)}.get("bash"))
			stale = stale || rule.Key != wildcard && string(bash.get(rule.Key)) == string(rule.Value)
		}
		if !stale || others.get(rule.Key) != nil {
			out = append(out, rule)
		}
	}
	return rules{out}
}

// writes reports whether one of the tiers gives this value to the tool.
func writes(tiers []model.PermissionTier, tool string, value json.RawMessage) bool {
	for _, tier := range tiers {
		if value != nil && string(rules{opencodeRules(tier)}.get(tool)) == string(value) {
			return true
		}
	}
	return false
}

// opencodeRules is the permission object of a tier.
func opencodeRules(tier model.PermissionTier) []filemerge.JSONMember {
	overlay := newRules(composeOpencodeOverlay(tier))
	return newRules(newRules(overlay.get("permission")).get("__replace__")).members
}
