// Package launchcontrol manages the owner-only control channel for the CLI.
// It does not serve HTTP or send signals to PIDs read from state.
package launchcontrol

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	ErrRunning    = errors.New("managed panel already holds the profile lock")
	ErrNotRunning = errors.New("no verified managed panel")
)

const (
	lockFile       = "instance.lock"
	stateFile      = "state.json"
	maxRecordBytes = 1024
	controlTimeout = time.Second
	stopTimeout    = 10 * time.Second
)

// Info is the public, non-sensitive part of the managed instance state.
type Info struct {
	PID  int `json:"pid"`
	Port int `json:"port"`
}

type record struct {
	Info
	StartedAt string `json:"startedAt"`
	Instance  string `json:"instance"`
}

type request struct {
	Action   string `json:"action"`
	Instance string `json:"instance"`
}

// Lease protects the managed instance for one profile. Serve is called once
// after binding the HTTP listener, and Close after all sessions have stopped.
type Lease struct {
	dir      *os.Root
	lock     *os.File
	listener net.Listener
	done     chan struct{}
	state    record
	closed   sync.Once
	closeErr error
}

func openProfile(home string, create bool) (*os.Root, error) {
	if home == "" {
		return nil, errors.New("home directory is required for managed panel")
	}
	parent, err := filepath.Abs(filepath.Join(home, ".active-stack"))
	if err != nil {
		return nil, err
	}
	if create {
		if err := os.MkdirAll(parent, 0700); err != nil {
			return nil, err
		}
	}
	path := filepath.Join(parent, "gui-launcher")
	if create {
		if err := makePrivateDir(path); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
	}
	if err := checkPrivateDir(path); err != nil {
		return nil, err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	return os.OpenRoot(path)
}

// Acquire obtains the profile lock. The lock file itself is retained on
// release so competing invocations never lock different file identities.
func Acquire(home string) (*Lease, error) {
	dir, err := openProfile(home, true)
	if err != nil {
		return nil, err
	}
	file, err := acquireLock(dir, os.O_CREATE|os.O_RDWR)
	if err != nil {
		_ = dir.Close()
		return nil, err
	}
	return &Lease{dir: dir, lock: file}, nil
}

func acquireLock(dir *os.Root, flags int) (*os.File, error) {
	if existing, err := dir.Lstat(lockFile); err == nil && !existing.Mode().IsRegular() {
		return nil, errors.New("managed launcher lock is not a regular file")
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	file, err := dir.OpenFile(lockFile, flags, 0600)
	if err != nil {
		return nil, err
	}
	if err := lockExclusive(file); err != nil {
		_ = file.Close()
		return nil, err
	}
	return file, nil
}

// Serve publishes the control endpoint and atomically writes operational
// state. A verified stop invokes stop; the caller still owns shutdown.
func (l *Lease) Serve(port int, stop func()) error {
	if port < 1 || port > 65535 || stop == nil || l.listener != nil {
		return errors.New("invalid managed panel control configuration")
	}
	var salt [16]byte
	if _, err := rand.Read(salt[:]); err != nil {
		return err
	}
	state := record{
		Info:      Info{PID: os.Getpid(), Port: port},
		StartedAt: time.Now().UTC().Format(time.RFC3339Nano),
		Instance:  hex.EncodeToString(salt[:]),
	}
	listener, err := listenControl(l.dir.Name())
	if err != nil {
		return err
	}
	if err := publishRecord(l.dir, state); err != nil {
		_ = listener.Close()
		return err
	}
	l.listener, l.state, l.done = listener, state, make(chan struct{})
	go l.serve(stop)
	return nil
}

func (l *Lease) serve(stop func()) {
	defer close(l.done)
	var requestStop sync.Once
	for {
		connection, err := l.listener.Accept()
		if err != nil {
			return
		}
		if l.serveOne(connection) {
			requestStop.Do(func() { go stop() })
		}
	}
}

func (l *Lease) serveOne(conn net.Conn) bool {
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(controlTimeout)); err != nil {
		return false
	}
	if err := json.NewEncoder(conn).Encode(l.state); err != nil {
		return false
	}
	var command request
	err := decodeRecord(conn, &command)
	if err != nil || command.Action != "stop" || command.Instance != l.state.Instance {
		return false
	}
	return json.NewEncoder(conn).Encode(l.state) == nil
}

// Close releases the channel, record and lock in that order. Cleanup verifies
// record ownership before removing a file that could have been replaced.
func (l *Lease) Close() error {
	l.closed.Do(func() {
		if l.listener != nil {
			l.closeErr = l.listener.Close()
			<-l.done
			if state, err := readRecord(l.dir); err == nil && state == l.state {
				l.closeErr = errors.Join(l.closeErr, l.dir.Remove(stateFile))
			}
		}
		l.closeErr = errors.Join(l.closeErr, l.lock.Close(), l.dir.Close())
	})
	return l.closeErr
}

func publishRecord(dir *os.Root, state record) error {
	temp := "state-" + state.Instance + ".tmp"
	file, err := dir.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer dir.Remove(temp)
	if err := errors.Join(json.NewEncoder(file).Encode(state), file.Close()); err != nil {
		return err
	}
	return dir.Rename(temp, stateFile)
}

func readRecord(dir *os.Root) (record, error) {
	info, err := dir.Lstat(stateFile)
	if err != nil {
		return record{}, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxRecordBytes {
		return record{}, ErrNotRunning
	}
	file, err := dir.Open(stateFile)
	if err != nil {
		return record{}, err
	}
	defer file.Close()
	var state record
	if err := decodeRecord(file, &state); err != nil {
		return record{}, ErrNotRunning
	}
	value, err := hex.DecodeString(state.Instance)
	if err != nil || len(value) != 16 || state.PID <= 0 || state.Port < 1 || state.Port > 65535 || state.StartedAt == "" {
		return record{}, ErrNotRunning
	}
	return state, nil
}

func decodeRecord(source io.Reader, target any) error {
	decoder := json.NewDecoder(io.LimitReader(source, maxRecordBytes))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

// Inspect reports a record only after the live endpoint confirms its identity.
func Inspect(ctx context.Context, home string) (Info, error) {
	dir, err := openProfile(home, false)
	if err != nil {
		return Info{}, absent(err)
	}
	defer dir.Close()
	state, err := exchange(ctx, dir, false)
	return state.Info, err
}

// Stop cooperatively requests shutdown and waits for release or a verified
// successor. It never operates on a PID from disk.
func Stop(ctx context.Context, home string) (Info, error) {
	ctx, cancel := context.WithTimeout(ctx, stopTimeout)
	defer cancel()
	dir, err := openProfile(home, false)
	if err != nil {
		return Info{}, absent(err)
	}
	defer dir.Close()
	state, err := exchange(ctx, dir, true)
	if err != nil {
		return Info{}, err
	}
	return state.Info, waitReleased(ctx, dir, state)
}

func exchange(ctx context.Context, dir *os.Root, stop bool) (record, error) {
	state, err := readRecord(dir)
	if err != nil {
		return record{}, absent(err)
	}
	ctx, cancel := context.WithTimeout(ctx, controlTimeout)
	defer cancel()
	conn, err := dialControl(ctx, dir.Name())
	if err != nil {
		return record{}, absent(err)
	}
	defer conn.Close()
	cancelRead := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer cancelRead()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return record{}, err
	}
	var live record
	if err := decodeRecord(conn, &live); err != nil || live != state {
		return record{}, ErrNotRunning
	}
	if err := verifyPeer(conn, state.PID); err != nil {
		return record{}, err
	}
	if !stop {
		return state, nil
	}
	if err := json.NewEncoder(conn).Encode(request{Action: "stop", Instance: state.Instance}); err != nil {
		return record{}, err
	}
	var ack record
	if err := decodeRecord(conn, &ack); err != nil || ack != state {
		return record{}, errors.New("managed panel did not confirm the stop request")
	}
	return state, nil
}

func waitReleased(ctx context.Context, dir *os.Root, state record) error {
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	for {
		lock, err := acquireLock(dir, os.O_RDWR)
		switch {
		case err == nil:
			return lock.Close()
		case !errors.Is(err, ErrRunning):
			return err
		}
		// A different verified instance can only publish after release.
		if current, err := readRecord(dir); err == nil && current != state {
			if live, err := exchange(ctx, dir, false); err == nil && live != state {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for managed panel release: %w", ctx.Err())
		case <-ticker.C:
		}
	}
}

func absent(err error) error {
	if errors.Is(err, os.ErrNotExist) {
		return ErrNotRunning
	}
	return err
}
