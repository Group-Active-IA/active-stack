package providers

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"

	"gopkg.in/yaml.v3"
)

type installedHarnessVersions map[string]map[string]bool

func (versions installedHarnessVersions) observe(id, version string) {
	if versions[id] == nil {
		versions[id] = make(map[string]bool)
	}
	versions[id][version] = true
}

func (versions installedHarnessVersions) onlyVersion(id string) string {
	if len(versions[id]) == 1 {
		for version := range versions[id] {
			return version
		}
	}
	return ""
}

func installedSkillPath(root *os.Root, skills, id string) string {
	relative, err := filepath.Rel(root.Name(), skills)
	if err != nil || !filepath.IsLocal(relative) || relative == "." {
		return ""
	}
	return filepath.Join(relative, id, "SKILL.md")
}

var installedSkillVersion = regexp.MustCompile(`^[vV]?[0-9][0-9A-Za-z._+-]{0,62}$`)

// A catalog pin is a desired version and the installation receipt records
// choices. The installed file is the source for a skill's declared version.
func readInstalledSkillVersion(root *os.Root, name string) string {
	data, err := readSummaryFile(root, name, 128<<10)
	if err != nil {
		return ""
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	first, remaining, found := bytes.Cut(data, []byte("\n"))
	if !found || !bytes.Equal(bytes.TrimSuffix(first, []byte("\r")), []byte("---")) {
		return ""
	}
	lines := bytes.Split(remaining, []byte("\n"))
	for i, line := range lines {
		if !bytes.Equal(bytes.TrimSuffix(line, []byte("\r")), []byte("---")) {
			continue
		}
		var frontmatter struct {
			Version  string `yaml:"version"`
			Metadata struct {
				Version string `yaml:"version"`
			} `yaml:"metadata"`
		}
		if err := yaml.Unmarshal(bytes.Join(lines[:i], []byte("\n")), &frontmatter); err != nil {
			return ""
		}
		version := frontmatter.Metadata.Version
		if version == "" {
			version = frontmatter.Version
		}
		if installedSkillVersion.MatchString(version) {
			return version
		}
		return ""
	}
	return ""
}
