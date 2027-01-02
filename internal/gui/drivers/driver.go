// Package drivers defines the protocol shared by optional GUI agent integrations.
package drivers

import (
	"context"
	"errors"
	"fmt"
	"time"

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

// PermissionModeSession is implemented by sessions whose agent can change its
// own permission mode without restarting.
type PermissionModeSession interface {
	SetPermissionMode(ctx context.Context, mode string) error
}

// ModeReportingSession is implemented by sessions that know the permission mode
// they started with, so the panel never shows a mode the agent is not using.
type ModeReportingSession interface {
	PermissionMode() string
}

type Capabilities struct {
	Chat             bool `json:"chat"`
	Approvals        bool `json:"approvals"`
	Diff             bool `json:"diff"`
	Usage            bool `json:"usage"`
	Quota            bool `json:"quota"`
	Subagents        bool `json:"subagents"`
	Effort           bool `json:"effort"`
	Resume           bool `json:"resume"`
	BroadPermissions bool `json:"broadPermissions,omitempty"`
	// RememberPermissions: a tool call can be allowed for the session or for good (AllowSession, AllowAlways).
	RememberPermissions bool `json:"rememberPermissions,omitempty"`
	// PermissionModes are the agent's own permission modes the person may switch to
	// while chatting, exactly as the agent names them. Empty: only the manager's
	// ask/read levels apply.
	PermissionModes []string `json:"permissionModes,omitempty"`
	AuthProvider    string   `json:"authProvider,omitempty"`
	// Attachments are the media types the agent can receive with a message.
	Attachments []string `json:"attachments,omitempty"`
	// PDFText allows the composer to extract selectable PDF text before sending.
	PDFText bool `json:"pdfText,omitempty"`
	// LocalFiles: the agent reads uploaded files from a folder of the chat by
	// path (Message.Files). A session may still refuse them (LocalFilesSession).
	LocalFiles bool `json:"localFiles,omitempty"`
}

// LocalFilesSession is implemented by sessions that can turn local files off
// even though their driver declares the capability (Claude without Read).
type LocalFilesSession interface {
	AcceptsLocalFiles() bool
}

type SessionSpec struct {
	Directory string
	// ProjectID identifies the registered GUI project for opt-in saved threads.
	ProjectID string
	// RulesFile is an optional file whose text is appended to the system prompt.
	RulesFile string
	// Persist keeps the conversation on disk (Claude: ~/.claude) so it can be
	// resumed later. Off by default: the chat is private.
	Persist bool
	// SessionID is a saved conversation to continue. It implies Persist.
	SessionID string
	// ResumeSource is the previously verified folder for an authorized Codex handoff.
	ResumeSource string
	// Hooks loads the project's hooks and local settings. Off by default for a
	// driver started directly; the session manager passes the project's choice.
	Hooks bool
	// FilesDir is the folder where the chat's uploaded files live. The agent may
	// read it, and only it, beyond the project. Empty: the chat has no uploads.
	FilesDir string
	// PathPrefix is a folder put in front of the PATH of the agent process only
	// (the PDF tools). Empty: the PATH is untouched.
	PathPrefix string
}

type Message struct {
	Text string
	// Attachments travel as bytes, never as paths supplied by the sender. A
	// driver that does not declare their media type in its capabilities refuses
	// the whole message.
	Attachments []Attachment
	// Files are uploaded files already on disk. The server builds every path from
	// an id it generated and checked inside the chat's folder; a path never comes
	// from the browser. A driver without Capabilities.LocalFiles refuses them.
	Files []LocalFile
}

type Decision string

const (
	Allow Decision = "allow"
	Deny  Decision = "deny"
	// AllowSession and AllowAlways allow this call and remember a rule for the
	// same tool, for the rest of the session or for the project. Only tool calls
	// (KindTool) can be remembered; file changes keep being reviewed one by one.
	AllowSession Decision = "allow_session"
	AllowAlways  Decision = "allow_always"
)

// Allows says whether the decision lets the call run.
func (d Decision) Allows() bool { return d == Allow || d == AllowSession || d == AllowAlways }

// Remembers says whether the decision also stores a permission rule.
func (d Decision) Remembers() bool { return d == AllowSession || d == AllowAlways }

// Event contains normalized data. The GUI manager supplies the session,
// sequence, and timestamp envelope independently of the native protocol.
type Event struct {
	Type string `json:"type"`
	// Text is the event's text; for permission.mode it is the new permission mode,
	// changed by the agent itself (a plan was approved or plan mode was entered).
	Text      string    `json:"text,omitempty"`
	Approval  *Approval `json:"approval,omitempty"`
	RequestID string    `json:"requestId,omitempty"`
	Decision  Decision  `json:"decision,omitempty"`
	Reason    string    `json:"reason,omitempty"`
	Usage     *Usage    `json:"usage,omitempty"`
	// AgentSessionID is the id the agent gave the conversation (session.commands only).
	AgentSessionID string `json:"agentSessionId,omitempty"`
	// Catalog lists what the agent says it can run in this session.
	Catalog *Catalog `json:"catalog,omitempty"`
	// Todos is the agent's own task list, replaced whole on every update.
	Todos []Todo `json:"todos,omitempty"`
	// Jobs are the commands and subagents the agent has running in the background
	// right now; each update replaces the whole list.
	Jobs []Job `json:"jobs,omitempty"`
	// CostUSD is the session's running cost as the agent reports it. With a
	// subscription it is an estimate, not a charge.
	CostUSD *float64 `json:"costUsd,omitempty"`
	// ID names a text block (assistant.delta and assistant.completed of the same
	// block share it; the completed one replaces the delta) or a tool call
	// (tool.used and tool.result share it). A delta carries the text of the block
	// so far, so a newer delta replaces an older one.
	ID string `json:"id,omitempty"`
	// Detail is what a tool call acts on besides a file: a command, a search
	// pattern, an address or a query. Cut to a short length.
	Detail string `json:"detail,omitempty"`
	// Output is a tool's result, cut to a bounded size; Truncated says it was cut
	// and Failed that the tool reported an error. It may contain anything the tool
	// printed, so it lives only in the chat's in-memory buffer.
	Output    string `json:"output,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
	Failed    bool   `json:"failed,omitempty"`
	// CommandStatus and ExitCode report a terminal shell result when known.
	CommandStatus string `json:"commandStatus,omitempty"`
	ExitCode      *int32 `json:"exitCode,omitempty"`
	// Parent is the id of the tool call (a subagent) that produced this event,
	// when the agent reports it.
	Parent string `json:"parent,omitempty"`
	// Images are the pictures a tool returned. The bytes stay in the session
	// (see MediaSession); the event carries only an id and the type.
	Images              []Image        `json:"images,omitempty"`
	TextArtifacts       []TextArtifact `json:"textArtifacts,omitempty"`
	ArtifactUnavailable bool           `json:"artifactUnavailable,omitempty"`
	// WebSearch is present when a completed search was reported, even without sources.
	WebSearch *WebSearch `json:"webSearch,omitempty"`
	// History marks a message loaded from a resumed conversation, not a live one.
	History bool `json:"history,omitempty"`
	// HistoryImage identifies a saved attachment without publishing bytes or a path.
	HistoryImage bool `json:"historyImage,omitempty"`
	// ResetsAt is when a plan usage limit ends, in Unix seconds (turn.failed
	// with reason usageLimit), when the agent says it.
	ResetsAt int64 `json:"resetsAt,omitempty"`
	// Retry is the agent's own retry of a failed request (turn.retrying). The
	// turn goes on; the event only tells why it is slow.
	Retry *Retry `json:"retry,omitempty"`
}

// Retry says which attempt the agent is on and how long it waits before it.
type Retry struct {
	Attempt int `json:"attempt"`
	Max     int `json:"max"`
	DelayMs int `json:"delayMs"`
	// Status is the HTTP status that caused the retry (429, 529...), when known.
	Status int `json:"status,omitempty"`
}

// NoticeMediaRemoved is the reason of a turn.notice: the agent answered without
// an attachment the model could not process.
const NoticeMediaRemoved = "mediaRemoved"

// Reasons of a turn.failed event. Text carries the agent's own words, bounded.
const (
	FailContextExceeded = "contextExceeded"
	FailPDFRejected     = "pdfRejected"
	FailUsageLimit      = "usageLimit"
	FailRateLimited     = "rateLimited"
	FailOverloaded      = "overloaded"
	FailOther           = "other"
)

// TextArtifact is a bounded inline resource displayed and opened as plain text.
type TextArtifact struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

type WebSearch struct {
	Sources []WebSource `json:"sources,omitempty"`
}

type WebSource struct {
	URL   string `json:"url,omitempty"`
	Host  string `json:"host"`
	Title string `json:"title,omitempty"`
}

// Image names a picture held by the session; fetch it with MediaSession.Media.
type Image struct {
	ID   string `json:"id"`
	Mime string `json:"mime"`
}

// MediaSession is implemented by sessions that keep tool images aside from the
// event buffer. Media returns the bytes and a MIME type from MediaTypes.
type MediaSession interface {
	Media(id string) (data []byte, mime string, ok bool)
}

// MediaTypes is the allowlist of image types a session may keep and serve.
var MediaTypes = map[string]bool{"image/png": true, "image/jpeg": true, "image/gif": true, "image/webp": true}

// Job is one background command or subagent. Kind is "command", "agent" or "other".
type Job struct {
	ID          string       `json:"id"`
	Kind        string       `json:"kind"`
	Description string       `json:"description,omitempty"`
	Subagent    *SubagentJob `json:"subagent,omitempty"`
}

// SubagentJob is an observed attempt in the scope of the parent chat.
type SubagentJob struct {
	Attempt    int      `json:"attempt"`
	Name       string   `json:"name,omitempty"`
	Status     string   `json:"status"`
	Transcript []string `json:"transcript,omitempty"`
	Openable   bool     `json:"openable,omitempty"`
}

// Todo is one line of the agent's task list. Status is pending, in_progress or completed.
type Todo struct {
	ID     string `json:"id,omitempty"`
	Text   string `json:"text"`
	Status string `json:"status"`
}

// Catalog is the agent's own list of slash commands and skills. The interface
// shows exactly this list and never adds names of its own.
type Catalog struct {
	Commands []string      `json:"commands"`
	Skills   []string      `json:"skills"`
	Models   []ModelOption `json:"models,omitempty"`
	// Descriptions maps a name to the one-line description the agent gives it, and
	// Hints to its argument hint. Both are optional and already bounded.
	Descriptions map[string]string `json:"descriptions,omitempty"`
	Hints        map[string]string `json:"hints,omitempty"`
	// SkillTrigger is what the person types to call a skill when it is not "/".
	SkillTrigger string `json:"skillTrigger,omitempty"`
}

type FileOperation string

const (
	CreateFile FileOperation = "create"
	EditFile   FileOperation = "edit"
)

// EditDeclined reports a file edit refused without showing it to the person.
// Detail is its path inside the folder, only when it is safe to show.
const EditDeclined = "edit.declined"

// Approval kinds. An empty kind is a file change (Before/After diff).
const (
	KindFile     = ""
	KindQuestion = "question"
	KindTool     = "tool"
	// KindPlan is the agent's plan, shown whole for the person to approve before it
	// leaves plan mode. Only the text in Plan is shown.
	KindPlan = "plan"
)

// ApprovalTTL is how long a request waits for the person before it is denied. The
// drivers and the session share it, so the panel never shows more time than there is.
const ApprovalTTL = 5 * time.Minute

// QuestionTTLFactor stretches the approval time limit for questions: a person
// needs longer to answer than to accept a diff.
const QuestionTTLFactor = 13

// Question is one multiple-choice question the agent asks the person.
type Question struct {
	Question    string           `json:"question"`
	Header      string           `json:"header,omitempty"`
	MultiSelect bool             `json:"multiSelect,omitempty"`
	Options     []QuestionOption `json:"options"`
}

type QuestionOption struct {
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

// AnswerSession is implemented by sessions that can pass the person's answers
// to a question back to the agent.
type AnswerSession interface {
	Answer(ctx context.Context, id string, answers map[string]string) error
}

type Approval struct {
	// Kind is KindFile (default), KindQuestion or KindTool.
	Kind string `json:"kind,omitempty"`
	// Questions is set for KindQuestion.
	Questions []Question `json:"questions,omitempty"`
	// Input is the tool's parameters, as compact JSON, for KindTool.
	Input string `json:"input,omitempty"`
	// Plan is the plan text for KindPlan (markdown); PlanTruncated says it was cut.
	Plan          string        `json:"plan,omitempty"`
	PlanTruncated bool          `json:"planTruncated,omitempty"`
	ID            string        `json:"id"`
	Operation     FileOperation `json:"operation"`
	Tool          string        `json:"tool"`
	Path          string        `json:"path"`
	Before        string        `json:"before,omitempty"`
	After         string        `json:"after,omitempty"`
	// ReplaceAll is set when an Edit replaces every occurrence of Before.
	ReplaceAll bool `json:"replaceAll,omitempty"`
	// Overwrite marks an EditFile that comes from a Write replacing the whole file:
	// the file must still equal Before, byte for byte, when the person approves.
	Overwrite bool `json:"overwrite,omitempty"`
	// LineEndings says the change mixes line endings, which a preview cannot show.
	LineEndings bool `json:"lineEndings,omitempty"`
	// Rule is the exact permission rule "Allow always" would save for a tool call
	// (empty when it cannot be remembered); AlwaysPersists says that the chat
	// loads that saved rule again, so "always" really outlasts the session.
	Rule           string `json:"rule,omitempty"`
	AlwaysPersists bool   `json:"alwaysPersists,omitempty"`
	// Deadline is when the driver itself denies the request, if it set one. The
	// manager honors it instead of starting a new time limit when it shows the request.
	Deadline time.Time `json:"-"`
}

type Usage struct {
	InputTokens           *int64 `json:"inputTokens"`
	OutputTokens          *int64 `json:"outputTokens"`
	CachedInputTokens     *int64 `json:"cachedInputTokens,omitempty"`
	CacheWriteInputTokens *int64 `json:"cacheWriteInputTokens,omitempty"`
	// ContextWindow is the model context size the agent reported; ContextUsed the tokens the last request held.
	ContextWindow *int64 `json:"contextWindow,omitempty"`
	ContextUsed   *int64 `json:"contextUsed,omitempty"`
	Model         string `json:"model,omitempty"`
	Cumulative    bool   `json:"cumulative,omitempty"`
	Subscription  bool   `json:"subscription,omitempty"`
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
