package drivers

import (
	"io/fs"
	"strings"
	"unicode"
)

// forbiddenNames are folders and files the panel never lets an agent change, not
// even with the person's approval: credentials and the configuration of Git and
// of the agents themselves.
var forbiddenNames = []string{".git", ".ssh", ".gnupg", ".claude", ".codex", ".opencode", ".env", ".netrc", ".npmrc", ".pypirc"}

// reviewedNames configure tools or run code on their own (editor tasks, CI,
// Git hooks, containers, MCP servers, agent skills, direnv). They may change, but only after the
// person reviews the change: no permission mode approves them automatically.
var reviewedNames = []string{".mcp.json", ".vscode", ".github", ".husky", ".githooks", ".devcontainer", ".agents", ".envrc"}

// pathNames splits a relative path into its names as Windows compares them:
// without case and without trailing dots or spaces.
func pathNames(rel string) []string {
	parts := strings.FieldsFunc(rel, func(r rune) bool { return r == '/' || r == '\\' })
	for i, part := range parts {
		parts[i] = strings.ToLower(strings.TrimRight(part, ". "))
	}
	return parts
}

// ForbiddenPath reports whether a path relative to the project touches a name
// the panel never lets an agent change.
func ForbiddenPath(rel string) bool {
	for _, name := range pathNames(rel) {
		if containsName(forbiddenNames, name) || strings.HasPrefix(name, ".env.") {
			return true
		}
	}
	return false
}

// ShownPath returns a path relative to the project when it is safe to show in a
// notice, and "" when it leaves the project or hides characters.
func ShownPath(rel string) string {
	if !fs.ValidPath(rel) || rel == "." || len(rel) > 256 || strings.ContainsAny(rel, "\\:") ||
		strings.ContainsFunc(rel, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return ""
	}
	return rel
}

// NeedsReview reports whether a change to this path must be shown to the person
// whatever the permission mode. Forbidden paths need review too: the review then
// refuses them.
func NeedsReview(rel string) bool {
	if ForbiddenPath(rel) {
		return true
	}
	for _, name := range pathNames(rel) {
		if containsName(reviewedNames, name) {
			return true
		}
	}
	return false
}

func containsName(list []string, name string) bool {
	for _, item := range list {
		if item == name {
			return true
		}
	}
	return false
}
