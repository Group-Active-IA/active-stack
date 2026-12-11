package codex

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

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
	loginCtx, stopLogin := context.WithTimeout(ctx, 12*time.Minute)
	err = session.signIn(loginCtx, func(ctx context.Context, link string) error {
		if err := exec.CommandContext(ctx, "/usr/bin/open", link).Run(); err != nil {
			return err
		}
		t.Log("Official sign-in opened. Waiting for the browser callback.")
		return nil
	})
	stopLogin()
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
