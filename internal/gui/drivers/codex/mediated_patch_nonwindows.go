//go:build !windows

package codex

import (
	"os"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// The portable path operations use os.Root and revalidate immediately before
// publication. Windows additionally supports holding directories against moves.
func pinMediatedParent(_, _ string) (func(), error) {
	return func() {}, nil
}

func replaceMediatedFile(_, _ string, _ os.FileInfo, _, _ []byte) error {
	return drivers.ErrRequestGone
}
