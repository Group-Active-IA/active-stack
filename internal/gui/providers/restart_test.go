package providers

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const restartFixture = "ACTIVE_STACK_TEST_RESTART_FIXTURE"

func TestManagedRestartRollbackAndConcurrentOwner(t *testing.T) {
	for _, busy := range []bool{false, true} {
		t.Run(fmt.Sprint(busy), func(t *testing.T) {
			exe := filepath.Join(t.TempDir(), "active-stack")
			for path, data := range map[string]string{exe: "new", exe + ".old": "previous"} {
				if err := os.WriteFile(path, []byte(data), 0700); err != nil {
					t.Fatal(err)
				}
			}
			attempts := 0
			restored, err := RestartPanelUsing(exe, func(path string) error {
				attempts++
				data, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				if busy {
					return ErrPanelAlreadyRunning
				}
				if string(data) == "previous" {
					return nil
				}
				return errors.New("fixture startup failure")
			})
			if busy {
				if !errors.Is(err, ErrPanelAlreadyRunning) || restored || attempts != 1 {
					t.Fatalf("busy restart restored=%t, err=%v, attempts=%d", restored, err, attempts)
				}
			} else if err != nil || !restored || attempts != 2 {
				t.Fatalf("failed restart restored=%t, err=%v, attempts=%d", restored, err, attempts)
			}
		})
	}
}

func TestMain(m *testing.M) {
	if os.Getenv(restartFixture) == "1" && len(os.Args) >= 6 && os.Args[1] == "gui" {
		runDisposablePanel(os.Args[3])
		return
	}
	os.Exit(m.Run())
}

func runDisposablePanel(port string) {
	srv := &http.Server{Addr: "127.0.0.1:" + port}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Frame-Options", "DENY")
		fmt.Fprint(w, `<p data-app="true"></p><script src="/access.js"></script>`)
	})
	mux.HandleFunc("GET /access.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		fmt.Fprint(w, "console.log('fixture')")
	})
	mux.HandleFunc("GET /stop", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(204)
		go srv.Shutdown(context.Background())
	})
	srv.Handler = mux
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		os.Exit(2)
	}
}

func reserveLocalPort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	return port
}

func stopFixture(t *testing.T, port int) {
	t.Helper()
	client := &http.Client{Timeout: time.Second}
	url := fmt.Sprintf("http://127.0.0.1:%d", port)
	if response, err := client.Get(url + "/stop"); err == nil {
		_ = response.Body.Close()
	}
	for range 30 {
		if response, err := client.Get(url); err != nil {
			return
		} else {
			_ = response.Body.Close()
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("fixture listener survived its shutdown")
}

func TestRestartUsesDisposableBinaryAndRestoresOnStartupFailure(t *testing.T) {
	t.Setenv(restartFixture, "1")
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	payload, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	for _, restoration := range []bool{false, true} {
		t.Run(fmt.Sprint(restoration), func(t *testing.T) {
			port := reserveLocalPort(t)
			exe := filepath.Join(t.TempDir(), "active-stack.exe")
			candidate := payload
			if restoration {
				candidate = []byte("fixture that cannot execute")
				if err := os.WriteFile(exe+".old", payload, 0700); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(exe, candidate, 0700); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { stopFixture(t, port) })
			restored, err := RestartPanel(exe, port, "es", true, io.Discard, io.Discard)
			if err != nil || restored != restoration {
				t.Fatalf("restart: recovered=%t error=%v", restored, err)
			}
			after, err := os.Stat(exe)
			if err != nil || after.Size() != int64(len(payload)) {
				t.Fatalf("original executable was not preserved: %v", err)
			}
		})
	}
}

func TestReplacementStartsAfterOldProcessReleasesPort(t *testing.T) {
	t.Setenv(restartFixture, "1")
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	port := reserveLocalPort(t)
	exe := filepath.Join(t.TempDir(), "active-stack.exe")
	payload, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, payload, 0700); err != nil {
		t.Fatal(err)
	}
	old := exec.Command(exe, "gui", "--port", fmt.Sprint(port), "--lang", "es", "--no-open")
	if err := old.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = old.Process.Kill(); _ = old.Wait() })
	client := &http.Client{Timeout: time.Second}
	address := fmt.Sprintf("http://127.0.0.1:%d/", port)
	for attempt := 0; !readyPanel(context.Background(), client, address); attempt++ {
		if attempt == 30 {
			t.Fatal("old fixture did not listen")
		}
		time.Sleep(100 * time.Millisecond)
	}
	// Match the updater's rename-then-replace while the old executable is live.
	if err := os.Rename(exe, exe+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, payload, 0700); err != nil {
		t.Fatal(err)
	}
	stopFixture(t, port)
	if err := old.Wait(); err != nil {
		t.Fatalf("old panel did not exit cleanly: %v", err)
	}
	t.Cleanup(func() { stopFixture(t, port) })
	restored, err := RestartPanel(exe, port, "es", true, io.Discard, io.Discard)
	if err != nil || restored {
		t.Fatalf("replacement: recovered=%t error=%v", restored, err)
	}
}

func TestReadyPanelRequiresPublicBootstrap(t *testing.T) {
	tests := []struct {
		name, contentType, body string
		status                  int
		want                    bool
	}{
		{"missing", "text/javascript", "", http.StatusNotFound, false},
		{"html fallback", "text/html", "<html></html>", http.StatusOK, false},
		{"blank", "text/javascript", " ", http.StatusOK, false},
		{"oversized", "text/javascript", strings.Repeat("x", (64<<10)+1), http.StatusOK, false},
		{"valid", "text/javascript; charset=utf-8", "init();", http.StatusOK, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/access.js" {
					w.Header().Set("Content-Type", test.contentType)
					w.WriteHeader(test.status)
					fmt.Fprint(w, test.body)
					return
				}
				w.Header().Set("X-Frame-Options", "DENY")
				fmt.Fprint(w, `<p data-app="true"></p><script src="/access.js"></script>`)
			}))
			defer srv.Close()
			if got := readyPanel(context.Background(), srv.Client(), srv.URL+"/"); got != test.want {
				t.Fatalf("ready = %t, want %t", got, test.want)
			}
		})
	}
}
