// Package drivers defines the protocol shared by optional GUI agent integrations.
package drivers

import (
	"context"
	"errors"

	"github.com/Group-Active-IA/active-stack/internal/model"
)

var (
	ErrUnavailable = errors.New("agent driver unavailable")
	ErrUnsupported = errors.New("operation unsupported by agent driver")
	ErrClosed      = errors.New("agent session closed")
	ErrInvalid     = errors.New("invalid agent request")
	ErrPending     = errors.New("agent turn in progress")
	ErrRequestGone = errors.New("agent approval is no longer pending")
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
	Directory string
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
	RequestID string    `json:"requestId,omitempty"`
	Decision  Decision  `json:"decision,omitempty"`
	Reason    string    `json:"reason,omitempty"`
	Usage     *Usage    `json:"usage,omitempty"`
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
	InputTokens  *int64 `json:"inputTokens"`
	OutputTokens *int64 `json:"outputTokens"`
}
