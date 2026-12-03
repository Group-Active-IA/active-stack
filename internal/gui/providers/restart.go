package providers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os/exec"
	"strconv"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/selfupdate"
)

var errUnreapedPanel = errors.New("could not confirm that the replacement exited")

// ErrPanelAlreadyRunning prevents replacing an executable while another managed panel owns the profile.
var ErrPanelAlreadyRunning = errors.New("another managed panel is already running")

// RestartPanel is called only after the old listener has shut down. It starts
// the replacement on the original port, and waits until the replacement can
// serve the embedded panel. An unhealthy candidate is killed and waited for
// before the saved executable is restored and started.
func RestartPanel(exe string, port int, lang string, noOpen bool, output, diagnostic io.Writer) (restored bool, err error) {
	args := []string{"gui", "--port", strconv.Itoa(port), "--lang", lang}
	if noOpen {
		args = append(args, "--no-open")
	}
	return RestartPanelUsing(exe, func(exe string) error {
		return startPanel(exe, args, port, output, diagnostic)
	})
}

// RestartPanelUsing reuses the existing executable rollback with a different panel launcher.
func RestartPanelUsing(exe string, start func(string) error) (restored bool, err error) {
	if err := start(exe); err != nil {
		if errors.Is(err, errUnreapedPanel) || errors.Is(err, ErrPanelAlreadyRunning) {
			return false, err
		}
		if restoreErr := selfupdate.RestorePrevious(exe); restoreErr != nil {
			return false, errors.Join(err, restoreErr)
		}
		if restartErr := start(exe); restartErr != nil {
			return true, errors.Join(err, restartErr)
		}
		return true, nil
	}
	return false, nil
}

func startPanel(exe string, args []string, port int, output, diagnostic io.Writer) error {
	cmd := exec.Command(exe, args...)
	cmd.Stdout, cmd.Stderr = output, diagnostic
	if err := cmd.Start(); err != nil {
		return err
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	tick := time.NewTicker(125 * time.Millisecond)
	defer tick.Stop()
	client := &http.Client{
		Timeout:       400 * time.Millisecond,
		Transport:     &http.Transport{DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	address := "http://127.0.0.1:" + strconv.Itoa(port) + "/"
	ready := false
	for {
		select {
		case <-ctx.Done():
			killErr := cmd.Process.Kill()
			select {
			case <-exited:
				return errors.New("replacement did not start the graphical panel")
			case <-time.After(2 * time.Second):
				return errors.Join(errUnreapedPanel, killErr)
			}
		case err := <-exited:
			if err == nil {
				return errors.New("replacement exited before its graphical panel was ready")
			}
			return fmt.Errorf("replacement process: %w", err)
		case <-tick.C:
			current := readyPanel(ctx, client, address)
			if ready && current {
				select {
				case err := <-exited:
					return fmt.Errorf("replacement exited during startup: %v", err)
				default:
					return nil
				}
			}
			ready = current
		}
	}
}

func readyPanel(ctx context.Context, client *http.Client, address string) bool {
	body, header, ok := readPanelResource(ctx, client, address, 64<<10)
	if !ok || header.Get("X-Frame-Options") != "DENY" ||
		!bytes.Contains(body, []byte(`data-app="true"`)) ||
		!bytes.Contains(body, []byte(`src="/access.js"`)) {
		return false
	}
	// The app marker is emitted only after the candidate validates its
	// embedded entrypoint. Fetch the public bootstrap itself without auth.
	script, header, ok := readPanelResource(ctx, client, address+"access.js", 64<<10)
	mediaType, _, err := mime.ParseMediaType(header.Get("Content-Type"))
	return ok && len(bytes.TrimSpace(script)) > 0 && err == nil &&
		(mediaType == "text/javascript" || mediaType == "application/javascript")
}

func readPanelResource(ctx context.Context, client *http.Client, address string, limit int64) ([]byte, http.Header, bool) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, nil, false
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, nil, false
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, nil, false
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	return body, response.Header, err == nil && int64(len(body)) <= limit
}
