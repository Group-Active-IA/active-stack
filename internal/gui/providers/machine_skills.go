package providers

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"

	"github.com/Group-Active-IA/active-stack/assets"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
	"github.com/Group-Active-IA/active-stack/internal/update"
)

// skillsAction is the machine-level operation that refreshes installed skills,
// the same work as `active-stack update --skills-only` for the user's home.
const skillsAction = "skills"

// commandRunner runs the external commands a skill install may need, such as
// git for skills pinned to a revision.
type commandRunner struct{}

func (commandRunner) Run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New("empty command")
	}
	output, err := exec.CommandContext(ctx, args[0], args[1:]...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, output)
	}
	return nil
}

// prepareSkills lists the skills this tool owns in the user's home and
// refreshes them only after the person confirms the plan. Skills without an
// ownership record are left alone, as the CLI does without --adopt-legacy-skills.
// Projects are out of scope here: they keep using the CLI.
func (m *machineActions) prepareSkills() (pendingAction, error) {
	targets, err := m.managedSkills()
	if err != nil {
		return pendingAction{}, err
	}
	if len(targets) == 0 {
		return pendingAction{}, errors.New("no managed skills")
	}
	paths := make([]string, 0, len(targets))
	for _, target := range targets {
		paths = append(paths, target.Path)
	}
	// A directory's own state does not change when a file inside it is edited,
	// so each skill document is watched as well.
	watched := make([]string, 0, 2*len(paths))
	for _, path := range paths {
		watched = append(watched, path, filepath.Join(path, "SKILL.md"))
	}
	guard, err := pipeline.ReviewTargets(watched)
	if err != nil {
		return pendingAction{}, err
	}
	return pendingAction{
		plan: actionPlan{Steps: backupStep("skills:refresh"), Targets: paths},
		apply: func(ctx context.Context) actionResult {
			if err := guard(); err != nil {
				return actionResult{Status: backupResultStatus(err)}
			}
			outcomes := update.RefreshInstalledSkills(ctx, targets, m.agents, m.home,
				filepath.Join(m.home, ".active-stack", "backups"), commandRunner{}, assets.SkillsFS)
			failed := 0
			for _, outcome := range outcomes {
				if outcome.Err != nil {
					failed++
				}
			}
			switch {
			case failed == 0:
				return actionResult{Status: "applied"}
			case failed < len(outcomes):
				return actionResult{Status: "degraded"}
			default:
				return actionResult{Status: "failed"}
			}
		},
	}, nil
}

func (m *machineActions) managedSkills() ([]update.SkillTarget, error) {
	found, err := update.ScanInstalledSkills(m.cat, m.agents, m.home)
	if err != nil {
		return nil, err
	}
	state, err := update.LoadState(m.home)
	if err != nil {
		return nil, err
	}
	owned := make(map[string]bool)
	for _, paths := range state.ManagedSkills {
		for _, path := range paths {
			owned[filepath.Clean(path)] = true
		}
	}
	targets := make([]update.SkillTarget, 0, len(found))
	for _, target := range found {
		if owned[filepath.Clean(target.Path)] {
			targets = append(targets, target)
		}
	}
	return targets, nil
}
