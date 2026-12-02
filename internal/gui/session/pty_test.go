package session

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/term"
)

const terminalFixtureArg = "active-stack-terminal-fixture"

func TestTerminalFixtureProcess(t *testing.T) {
	if os.Args[len(os.Args)-1] != terminalFixtureArg {
		return
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		t.Fatal("stdio is not a terminal")
	}
	if os.Getenv("CLAUDECODE") != "" || os.Getenv("CLAUDE_CODE_CHILD_SESSION") != "" || os.Getenv("ACTIVE_STACK_TERMINAL_PROFILE") != "perfil" || os.Getenv("TERM") != "xterm-256color" {
		t.Fatal("unexpected terminal child environment")
	}
	cols, rows, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("TERMINAL_READY=%dx%d\n", cols, rows)
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		switch strings.TrimSpace(scanner.Text()) {
		case "probe":
			fmt.Println("TERMINAL_IO_OK")
		case "size":
			cols, rows, err := term.GetSize(int(os.Stdout.Fd()))
			if err != nil {
				t.Fatal(err)
			}
			fmt.Printf("TERMINAL_SIZE=%dx%d\n", cols, rows)
		}
	}
}

func TestNativeTerminalInputOutputResizeAndClose(t *testing.T) {
	if !terminalSupported() {
		t.Skip("native terminal is not available on this platform")
	}
	t.Setenv("TERM", "dumb")
	t.Setenv("CLAUDECODE", "fixture")
	t.Setenv("CLAUDE_CODE_CHILD_SESSION", "fixture")
	t.Setenv("ACTIVE_STACK_TERMINAL_PROFILE", "perfil")
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	console, err := startTerminal(bin, []string{"-test.run=^TestTerminalFixtureProcess$", "--", terminalFixtureArg}, t.TempDir(), 57, 22)
	if err != nil {
		t.Fatalf("start native terminal: %v", err)
	}
	t.Cleanup(func() { _ = console.Close() })
	chunks := make(chan []byte, 16)
	readDone := make(chan struct{})
	stopRead := make(chan struct{})
	defer close(stopRead)
	go func() {
		defer close(readDone)
		defer close(chunks)
		buffer := make([]byte, 4096)
		for {
			n, err := console.Read(buffer)
			if n > 0 {
				select {
				case chunks <- bytes.Clone(buffer[:n]):
				case <-stopRead:
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	wait := make(chan error, 1)
	go func() { wait <- console.Wait() }()
	output := ""
	expect := func(text string) {
		t.Helper()
		timer := time.NewTimer(8 * time.Second)
		defer timer.Stop()
		for !strings.Contains(output, text) {
			select {
			case chunk, ok := <-chunks:
				if !ok {
					t.Fatalf("terminal ended waiting for %s: %q", text, output)
				}
				output += string(chunk)
			case <-timer.C:
				t.Fatalf("terminal timeout waiting for %s: %q", text, output)
			}
		}
	}
	send := func(text string) {
		t.Helper()
		if _, err := console.Write([]byte(text + "\r")); err != nil {
			t.Fatal(err)
		}
	}

	expect("TERMINAL_READY=57x22")
	send("probe")
	expect("TERMINAL_IO_OK")
	if err := console.Resize(112, 31); err != nil {
		t.Fatal(err)
	}
	send("size")
	expect("TERMINAL_SIZE=112x31")
	closed := make(chan struct{})
	go func() { _ = console.Close(); close(closed) }()
	for _, result := range []<-chan struct{}{closed, readDone} {
		select {
		case <-result:
		case <-time.After(8 * time.Second):
			t.Fatal("native terminal did not close IO")
		}
	}
	select {
	case <-wait:
	case <-time.After(8 * time.Second):
		t.Fatal(errors.New("terminal did not reap its child"))
	}
}
