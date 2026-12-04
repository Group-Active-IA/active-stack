// Package drivers defines the protocol shared by optional GUI agent integrations.
package drivers

import (
	"context"
	"errors"
	"fmt"

	"github.com/Group-Active-IA/active-stack/internal/model"
)

var (
	ErrUnavailable = errors.New("agent driver unavailable")
	ErrUnsupported = errors.New("operation unsupported by agent driver")
	ErrClosed      = errors.New("agent session closed")
	ErrInvalid     = errors.New("invalid agent request")

	// Startup errors describe a stage without exposing the agent output.
	ErrExecutableNotFound = fmt.Errorf("%w: executable not found", ErrUnavailable)
	ErrLaunch             = fmt.Errorf("%w: executable could not start", ErrUnavailable)
	ErrProtocol           = fmt.Errorf("%w: incompatible or incomplete protocol exchange", ErrUnavailable)
	ErrSubscription       = fmt.Errorf("%w: official CLI subscription could not be verified", ErrUnavailable)
	ErrSessionPolicy      = fmt.Errorf("%w: session requirements could not be verified", ErrUnavailable)
	ErrPending            = errors.New("agent turn in progress")
	ErrRequestGone        = errors.New("agent approval is no longer pending")
)

type AgentDriver interface {
	Agent() model.Agent
	Capabilities() Capabilities
	Start(context.Context, SessionSpec) (Session, error)
}

type Session interface {
	Events() <-chan Event
	Send(context.Context, Message) error
	Decide(context.Context, string, Decision) error
	Interrupt(context.Context) error
	Close() error
}

type Capabilities struct {
	Chat             bool   `json:"chat"`
	Approvals        bool   `json:"approvals"`
	Diff             bool   `json:"diff"`
	Usage            bool   `json:"usage"`
	Quota            bool   `json:"quota"`
	Subagents        bool   `json:"subagents"`
	Effort           bool   `json:"effort"`
	Resume           bool   `json:"resume"`
	BroadPermissions bool   `json:"broadPermissions,omitempty"`
	AuthProvider     string `json:"authProvider,omitempty"`
}

type SessionSpec struct {
	Directory          string
	PermissionTier     model.PermissionTier
	PermissionFallback bool
}

type Message struct {
	Text string
}

type Decision string

const (
	Allow Decision = "allow"
	Deny  Decision = "deny"
)

// Event contains normalized data. The GUI manager supplies the session,
// sequence, and timestamp envelope independently of the native protocol.
type Event struct {
	Type      string    `json:"type"`
	Text      string    `json:"text,omitempty"`
	Approval  *Approval `json:"approval,omitempty"`
	Command   *Command  `json:"command,omitempty"`
	RequestID string    `json:"requestId,omitempty"`
	Decision  Decision  `json:"decision,omitempty"`
	Reason    string    `json:"reason,omitempty"`
	Usage     *Usage    `json:"usage,omitempty"`
}

type Command struct {
	ID        string `json:"id"`
	Command   string `json:"command"`
	Directory string `json:"directory"`
	Status    string `json:"status"`
	Output    string `json:"output,omitempty"`
	ExitCode  *int   `json:"exitCode,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

type FileOperation string

const (
	CreateFile FileOperation = "create"
	EditFile   FileOperation = "edit"
)

type Approval struct {
	ID        string        `json:"id"`
	Operation FileOperation `json:"operation"`
	Tool      string        `json:"tool"`
	Path      string        `json:"path"`
	Before    string        `json:"before,omitempty"`
	After     string        `json:"after,omitempty"`
}

type Usage struct {
	InputTokens           *int64 `json:"inputTokens"`
	OutputTokens          *int64 `json:"outputTokens"`
	CachedInputTokens     *int64 `json:"cachedInputTokens,omitempty"`
	CacheWriteInputTokens *int64 `json:"cacheWriteInputTokens,omitempty"`
	Model                 string `json:"model,omitempty"`
	Cumulative            bool   `json:"cumulative,omitempty"`
	Subscription          bool   `json:"subscription,omitempty"`
}

// QuotaProvider supplies only normalized account limits, without identity.
type QuotaProvider interface {
	ReadQuota(context.Context) (Quota, error)
}

type Quota struct {
	Primary   *QuotaWindow `json:"primary"`
	Secondary *QuotaWindow `json:"secondary"`
}

type QuotaWindow struct {
	RemainingPercent   float64 `json:"remainingPercent"`
	WindowDurationMins *int64  `json:"windowDurationMins"`
	ResetsAt           *int64  `json:"resetsAt"`
}
