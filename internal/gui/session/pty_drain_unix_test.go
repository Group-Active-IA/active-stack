//go:build (darwin || linux) && !android

package session

import (
	"bytes"
	"io"
	"testing"
	"time"
)

// This fixture models a master whose kernel buffer can still contain output
// after the leader has exited. Closing the master discards those bytes.
type bufferedTerminal struct {
	output *bytes.Reader
	exited chan struct{}
	closed chan struct{}
}

func (p *bufferedTerminal) Read(data []byte) (int, error) {
	<-p.exited
	select {
	case <-p.closed:
		return 0, io.ErrClosedPipe
	case <-time.After(20 * time.Millisecond):
		return p.output.Read(data)
	}
}

func (p *bufferedTerminal) Wait() error {
	close(p.exited)
	return nil
}

func (p *bufferedTerminal) Close() error {
	close(p.closed)
	return nil
}

func (p *bufferedTerminal) Write(data []byte) (int, error) { return len(data), nil }
func (p *bufferedTerminal) Resize(uint16, uint16) error    { return nil }

func (p *bufferedTerminal) drainAfterExit(done <-chan struct{}) {
	drainTerminalOutput(done)
}

func TestTerminalRetainsFinalOutputOnNaturalExit(t *testing.T) {
	const marker = "ACTIVE_STACK_FINAL_OUTPUT"
	proc := &bufferedTerminal{
		output: bytes.NewReader([]byte(marker)), exited: make(chan struct{}), closed: make(chan struct{}),
	}
	s := &active{
		proc: proc, done: make(chan struct{}), input: make(chan []byte), info: Session{Running: true},
	}
	go s.run()
	select {
	case <-s.done:
	case <-time.After(5 * time.Second):
		t.Fatal("terminal shutdown did not finish")
	}
	if !bytes.Contains(s.data, []byte(marker)) {
		t.Fatalf("final PTY output was lost: %q", s.data)
	}
}
