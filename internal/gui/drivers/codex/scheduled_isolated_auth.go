package codex

import (
	"context"
	"net/url"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

type isolatedLoginResult struct {
	LoginID string
	Success bool
	Error   string
}

func (r isolatedLoginResult) failure() error {
	if r.Error == "Login timed out" {
		return context.DeadlineExceeded
	}
	return drivers.ErrSubscription
}

// SignIn opens Codex's official browser flow for this disposable profile.
// The caller presents the URL to the person and must not retain or log it.
// Codex handles credentials and the OAuth callback inside its own process.
func (s *IsolatedScheduledSession) SignIn(ctx context.Context, openBrowser func(context.Context, string) error) error {
	return s.signIn(ctx, openBrowser, s.verifySources)
}

func (s *IsolatedScheduledSession) signIn(ctx context.Context, openBrowser func(context.Context, string) error, verifySources func(context.Context) error) error {
	if openBrowser == nil {
		return drivers.ErrInvalid
	}
	s.mu.Lock()
	if s.fixture || s.closed || s.attempted || s.signingIn || s.signedIn {
		s.mu.Unlock()
		return drivers.ErrClosed
	}
	s.signingIn = true
	select {
	case <-s.logins:
	default:
	}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.signingIn = false
		s.loginID = ""
		s.mu.Unlock()
	}()

	// Match the App Server's browser login budget.
	loginCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	stopIntervention := context.AfterFunc(s.interrupted, cancel)
	defer stopIntervention()
	if err := verifySources(loginCtx); err != nil {
		return err
	}
	var login struct{ Type, LoginID, AuthURL string }
	if err := s.rpc.request(loginCtx, "account/login/start", map[string]string{"type": "chatgpt"}, &login); err != nil {
		return err
	}
	var completed bool
	if login.LoginID != "" {
		defer func() {
			if !completed {
				cleanup, stop := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
				defer stop()
				_ = s.rpc.request(cleanup, "account/login/cancel", map[string]string{"loginId": login.LoginID}, nil)
			}
		}()
	}
	if login.Type != "chatgpt" || login.LoginID == "" || !officialIsolatedLoginURL(login.AuthURL) {
		return drivers.ErrProtocol
	}
	s.mu.Lock()
	s.loginID = login.LoginID
	s.mu.Unlock()
	if err := openBrowser(loginCtx, login.AuthURL); err != nil {
		return drivers.ErrUnavailable
	}
	for {
		select {
		case <-loginCtx.Done():
			return loginCtx.Err()
		case <-s.rpc.done:
			return drivers.ErrClosed
		case result := <-s.logins:
			if result.LoginID != login.LoginID {
				continue
			}
			if !result.Success {
				return result.failure()
			}
			completed = true
			if err := s.rpc.requireChatGPTAccount(loginCtx); err != nil {
				return err
			}
			if err := verifySources(loginCtx); err != nil {
				return err
			}
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.closed || loginCtx.Err() != nil {
				return drivers.ErrClosed
			}
			s.signedIn = true
			return nil
		}
	}
}

func (s *IsolatedScheduledSession) acceptLoginResult(result isolatedLoginResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.signingIn || s.loginID != result.LoginID {
		return
	}
	select {
	case s.logins <- result:
	default:
	}
}

func officialIsolatedLoginURL(raw string) bool {
	link, err := url.Parse(raw)
	return err == nil && link.Scheme == "https" && link.Host == "auth.openai.com" &&
		link.User == nil && link.EscapedPath() == "/oauth/authorize" && link.Fragment == "" &&
		link.Query().Get("state") != ""
}
