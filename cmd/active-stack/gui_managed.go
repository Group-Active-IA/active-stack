package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/launchcontrol"
	"github.com/Group-Active-IA/active-stack/internal/gui/launchproc"
	"github.com/Group-Active-IA/active-stack/internal/gui/providers"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
)

const guiWorkerFlag = "--managed-child"

type guiManagedStartup struct {
	ready   func(port int, url string, stop context.CancelFunc) error
	restart func(exe string, port int, o guiOptions, env guiEnv) int
	failure string
}

func runManagedGUI(o guiOptions, env guiEnv) int {
	if o.mode == "detach" {
		exe, err := os.Executable()
		if err != nil {
			return writeGUIResult(o, env, guiResult{Status: "error", Error: "start_failed"})
		}
		return writeGUIResult(o, env, launchGUIWorker(exe, o))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	inspect := launchcontrol.Inspect
	status := "running"
	if o.mode == "stop" {
		inspect = launchcontrol.Stop
		status = "stopped"
	}
	info, err := inspect(ctx, env.home)
	switch {
	case errors.Is(err, launchcontrol.ErrNotRunning):
		return writeGUIResult(o, env, guiResult{Status: "not_running"})
	case err != nil:
		return writeGUIResult(o, env, guiResult{Status: "error", Error: "control_failed"})
	default:
		return writeGUIResult(o, env, guiResult{Status: status, PID: info.PID, Port: info.Port})
	}
}

func launchGUIWorker(exe string, o guiOptions) guiResult {
	args := []string{"gui", guiWorkerFlag, "--lang", string(o.lang)}
	if o.portExplicit {
		args = append(args, "--port", strconv.Itoa(o.port))
	}
	message, err := launchproc.Start(exe, args)
	if errors.Is(err, launchproc.ErrWorkerUnreaped) {
		return guiResult{Status: "error", Error: "worker_unreaped"}
	}
	var result guiResult
	if err != nil || json.Unmarshal(message, &result) != nil || result.Status == "" {
		return guiResult{Status: "error", Error: "start_failed"}
	}
	return result
}

func runGUIWorker(args []string, env guiEnv) int {
	o, err := parseGUIFlags(args, env.lang)
	o.json = true
	if err != nil || o.help || o.noOpen || o.mode != "" {
		return writeGUIResult(o, env, guiResult{Status: "error", Error: "arguments"})
	}
	frontend, ok := env.assets()
	if !ok {
		return writeGUIResult(o, env, guiResult{Status: "error", Error: "frontend_missing"})
	}
	lease, err := launchcontrol.Acquire(env.home)
	if errors.Is(err, launchcontrol.ErrRunning) {
		info, waitErr := waitForManagedPanel(env.home)
		if waitErr == nil {
			if o.portExplicit && info.Port != o.port {
				return writeGUIResult(o, env, guiResult{Status: "error", Error: "port_mismatch", PID: info.PID, Port: info.Port})
			}
			return writeGUIResult(o, env, guiResult{Status: "already_running", PID: info.PID, Port: info.Port})
		}
		return writeGUIResult(o, env, guiResult{Status: "error", Error: "instance_busy"})
	}
	if err != nil {
		return writeGUIResult(o, env, guiResult{Status: "error", Error: "control_failed"})
	}
	defer lease.Close()

	reported := false
	startup := &guiManagedStartup{failure: "start_failed"}
	startup.ready = func(port int, url string, stop context.CancelFunc) error {
		if err := lease.Serve(port, stop); err != nil {
			return err
		}
		browser := "opened"
		if err := env.open(url); err != nil {
			browser = "failed"
		}
		reported = true
		return json.NewEncoder(env.stdout).Encode(guiResult{Status: "started", PID: os.Getpid(), Port: port, Browser: browser})
	}
	startup.restart = func(exe string, port int, o guiOptions, env guiEnv) int {
		if err := lease.Close(); err != nil {
			return 1
		}
		return restartManagedGUI(exe, port, o, env)
	}
	env.managed = startup
	code := serveGUI(o, env, frontend)
	if !reported {
		return writeGUIResult(o, env, guiResult{Status: "error", Error: startup.failure})
	}
	return code
}

func waitForManagedPanel(home string) (launchcontrol.Info, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		info, err := launchcontrol.Inspect(ctx, home)
		if !errors.Is(err, launchcontrol.ErrNotRunning) {
			return info, err
		}
		select {
		case <-ctx.Done():
			return launchcontrol.Info{}, ctx.Err()
		case <-tick.C:
		}
	}
}

func restartManagedGUI(exe string, port int, o guiOptions, env guiEnv) int {
	o.port, o.portExplicit = port, true
	restored, err := providers.RestartPanelUsing(exe, func(candidate string) error {
		result := launchGUIWorker(candidate, o)
		switch result.Status {
		case "started":
			return nil
		case "already_running":
			return providers.ErrPanelAlreadyRunning
		default:
			switch result.Error {
			case "instance_busy", "port_mismatch":
				return providers.ErrPanelAlreadyRunning
			case "worker_unreaped":
				return providers.ErrUnreapedPanel
			}
			return errors.New(result.Error)
		}
	})
	if restored {
		fmt.Fprintln(env.stderr, i18n.T(o.lang, "gui.update.restored"))
	}
	if err != nil {
		fmt.Fprintln(env.stderr, i18n.Tf(o.lang, "gui.failed", err))
		return 1
	}
	return 0
}
