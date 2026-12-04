//go:build !windows

package codex

// The portable path operations use os.Root and revalidate immediately before
// publication. Windows additionally supports holding directories against moves.
func pinMediatedParent(_, _ string) (func(), error) {
	return func() {}, nil
}
