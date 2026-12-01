package main

import (
	"os/exec"
	"runtime"
	"time"
)

// How long the browser launcher may take to report a failure.
const browserTimeout = 10 * time.Second

// This is the only source of `active-stack gui` that runs a program. A test of
// internal/gui/server holds it to running what browserCommand names.

func browserCommand(goos, url string) (string, []string) {
	switch goos {
	case "windows":
		return "rundll32", []string{"url.dll,FileProtocolHandler", url}
	case "darwin":
		return "open", []string{url}
	default:
		return "xdg-open", []string{url}
	}
}

// openBrowser asks the system to open url. A launcher that is still running
// after the timeout is taken as success: some stay as long as the browser.
func openBrowser(url string) error {
	name, args := browserCommand(runtime.GOOS, url)
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(browserTimeout):
		return nil
	}
}
