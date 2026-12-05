package drivers

import "context"

// SessionDetails describes a selected model when a driver can obtain it from
// the agent's protocol. Providers or models not reported by the agent are omitted.
type SessionDetails struct {
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
	Effort   string `json:"effort,omitempty"`
	Protocol string `json:"protocol,omitempty"`
}

// DescribedSession is an optional capability separate from Session.
type DescribedSession interface {
	Details() SessionDetails
}

// ConfigurableSession is an optional capability: the agent can change its model
// or reasoning effort while the conversation stays open. A driver that cannot
// do it safely does not implement it, and the session keeps its start values.
type ConfigurableSession interface {
	Configure(context.Context, ModelSelection) error
}
