package codex

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"reflect"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestIsolatedScheduledSignInWithFakeAppServer(t *testing.T) {
	const loginURL = "https://auth.openai.com/oauth/authorize?state=synthetic"
	for _, tc := range []struct {
		name         string
		account      string
		wantErr      error
		sourceChecks int
	}{
		{name: "ChatGPT account after a premature Start", account: "chatgpt", sourceChecks: 2},
		{name: "API key account", account: "apiKey", wantErr: drivers.ErrSubscription, sourceChecks: 1},
		{name: "caller cancels", wantErr: context.Canceled, sourceChecks: 1},
		{name: "browser login reaches ten-minute limit", wantErr: context.DeadlineExceeded, sourceChecks: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				session := &IsolatedScheduledSession{
					rpc: &conversation{
						ctx: t.Context(), done: make(chan struct{}), send: make(chan any, 4),
						waiting: make(map[int64]pendingRPC),
					},
					interrupted: t.Context(),
					logins:      make(chan isolatedLoginResult, 1),
				}
				if err := session.Start(ctx, func() (string, error) {
					t.Fatal("Start without a dedicated account admitted a prompt")
					return "", nil
				}); !errors.Is(err, drivers.ErrSubscription) {
					t.Fatalf("Start without a dedicated account returned %v", err)
				}

				var openedURL string
				sourceChecks := 0
				result := make(chan error, 1)
				go func() {
					result <- session.signIn(ctx, func(_ context.Context, link string) error {
						openedURL = link
						return nil
					}, func(context.Context) error {
						sourceChecks++
						return nil
					})
				}()
				synctest.Wait()
				replyToIsolatedLoginRPC(t, session.rpc, "account/login/start",
					map[string]string{"type": "chatgpt"},
					`{"type":"chatgpt","loginId":"fixture-login","authUrl":"`+loginURL+`"}`)
				synctest.Wait()
				if openedURL != loginURL || sourceChecks != 1 {
					t.Fatal("the browser callback did not receive the expected URL after the first policy check")
				}

				if tc.account != "" {
					session.isolatedNotification(rpcMessage{
						Method: "account/login/completed", Params: []byte(`{"loginId":"fixture-login","success":true}`),
					})
					synctest.Wait()
					replyToIsolatedLoginRPC(t, session.rpc, "account/read", map[string]bool{"refreshToken": false},
						`{"account":{"type":"`+tc.account+`"}}`)
				} else {
					if tc.wantErr == context.Canceled {
						cancel()
					} else {
						time.Sleep(10*time.Minute - time.Second)
						synctest.Wait()
						if len(session.rpc.send) != 0 || len(result) != 0 {
							t.Fatal("login ended before the ten-minute limit")
						}
						time.Sleep(time.Second)
					}
					synctest.Wait()
					replyToIsolatedLoginRPC(t, session.rpc, "account/login/cancel",
						map[string]string{"loginId": "fixture-login"}, `{"status":"canceled"}`)
				}
				if err := <-result; !errors.Is(err, tc.wantErr) {
					t.Fatalf("sign-in returned %v, want %v", err, tc.wantErr)
				}
				if session.signedIn != (tc.wantErr == nil) || session.signingIn || session.loginID != "" ||
					sourceChecks != tc.sourceChecks || len(session.rpc.send) != 0 {
					t.Fatalf("unexpected state after sign-in: signedIn=%t signingIn=%t sourceChecks=%d pendingRPCs=%d",
						session.signedIn, session.signingIn, sourceChecks, len(session.rpc.send))
				}
			})
		})
	}
}

func replyToIsolatedLoginRPC(t *testing.T, rpc *conversation, method string, params any, result string) {
	t.Helper()
	select {
	case message := <-rpc.send:
		request, ok := message.(map[string]any)
		if !ok || request["method"] != method || !reflect.DeepEqual(request["params"], params) {
			t.Fatalf("expected %s with %v, got %v", method, params, message)
		}
		id, ok := request["id"].(int64)
		if !ok {
			t.Fatalf("%s did not include a request ID", method)
		}
		rpc.receive(rpcMessage{ID: []byte(strconv.FormatInt(id, 10)), Result: []byte(result)})
	default:
		t.Fatalf("expected an App Server request for %s", method)
	}
}

func TestLiveIsolatedScheduledAuthenticatedTurn(t *testing.T) {
	if os.Getenv("ACTIVE_STACK_TEST_ISOLATED_BROWSER_LOGIN") != "1" {
		t.Skip("requires a person to sign into a new disposable Codex profile")
	}
	driver, project := isolatedNativeFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 13*time.Minute)
	defer cancel()
	session, err := driver.OpenIsolatedScheduled(ctx, project)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if err := session.Close(cleanup); err != nil {
			t.Error(err)
		}
	}()
	err = session.SignIn(ctx, func(ctx context.Context, link string) error {
		if err := exec.CommandContext(ctx, "/usr/bin/open", link).Run(); err != nil {
			return err
		}
		t.Log("Official sign-in opened. Waiting for the browser callback.")
		return nil
	})
	if err != nil {
		t.Fatalf("dedicated sign-in failed: %v", err)
	}
	t.Log("Codex confirmed the dedicated account. Starting one isolated turn.")
	if err := session.Start(ctx, func() (string, error) {
		return "Respondé únicamente GUI42-AUTH-OK. No uses herramientas.", nil
	}); err != nil {
		t.Fatalf("authenticated isolated turn failed to start: %v", err)
	}
	select {
	case event := <-session.Events():
		if event.Type != "turn.completed" {
			t.Fatalf("authenticated isolated turn ended with %q", event.Type)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func TestIsolatedScheduledLoginURL(t *testing.T) {
	for _, link := range []string{
		"https://auth.openai.com/oauth/authorize?state=fake",
		"http://auth.openai.com/oauth/authorize?state=fake",
		"https://auth.openai.com.evil.example/oauth/authorize?state=fake",
		"https://other@auth.openai.com/oauth/authorize?state=fake",
		"https://auth.openai.com/oauth/authorize",
		"https://auth.openai.com/oauth/authorize?state=fake#fragment",
	} {
		if got, want := officialIsolatedLoginURL(link), link == "https://auth.openai.com/oauth/authorize?state=fake"; got != want {
			t.Fatalf("allow listed login URL (%q) = %t, want %t", link, got, want)
		}
	}
}

func TestIsolatedScheduledIgnoresOtherLoginResults(t *testing.T) {
	s := &IsolatedScheduledSession{signingIn: true, loginID: "current", logins: make(chan isolatedLoginResult, 1)}
	s.acceptLoginResult(isolatedLoginResult{LoginID: "previous", Success: true})
	s.acceptLoginResult(isolatedLoginResult{LoginID: "current", Success: false})
	select {
	case result := <-s.logins:
		if result.LoginID != "current" || result.Success {
			t.Fatalf("unexpected login result: %+v", result)
		}
	default:
		t.Fatal("did not receive the current login result")
	}
	s.signingIn = false
	s.acceptLoginResult(isolatedLoginResult{LoginID: "current", Success: true})
	if len(s.logins) != 0 {
		t.Fatal("accepted a login outside an active sign-in")
	}
}

func TestIsolatedScheduledLoginFailureKeepsNativeDetailsPrivate(t *testing.T) {
	last := isolatedLoginResult{Error: "Login timed out"}
	if err := last.failure(); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected a timeout, got %v", err)
	}
	last.Error = "unexpected native detail"
	if err := last.failure(); !errors.Is(err, drivers.ErrSubscription) || err.Error() == last.Error {
		t.Fatalf("expected a safe subscription failure, got %v", err)
	}
}

func TestLiveIsolatedScheduledStartsAndCancelsOfficialSignIn(t *testing.T) {
	driver, project := isolatedNativeFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	session, err := driver.OpenIsolatedScheduled(ctx, project)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close(ctx)
	opened := 0
	for range 2 {
		if err := session.SignIn(ctx, func(_ context.Context, _ string) error {
			opened++
			return context.Canceled
		}); !errors.Is(err, drivers.ErrUnavailable) {
			t.Fatalf("expected the browser refusal to cancel sign-in, got %v", err)
		}
	}
	if opened != 2 || session.signedIn {
		t.Fatal("the cancelled sign-in was recorded or not restartable")
	}
	if err := session.Start(ctx, func() (string, error) {
		t.Fatal("a canceled sign-in admitted a prompt")
		return "", nil
	}); !errors.Is(err, drivers.ErrSubscription) {
		t.Fatalf("expected a cancelled sign-in to prevent a turn, got %v", err)
	}
}
