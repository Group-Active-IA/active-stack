//go:build (!darwin && !linux && !windows) || android

package session

func terminalSupported() bool { return false }

func startTerminal(string, []string, string, uint16, uint16) (process, error) {
	return nil, ErrUnavailable
}
