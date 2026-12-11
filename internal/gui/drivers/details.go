package drivers

import "context"

// SessionDetails describes a selected model when a driver can obtain it from
// the agent's protocol. Providers or models not reported by the agent are omitted.
type SessionDetails struct {
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
	Effort   string `json:"effort,omitempty"`
	Protocol string `json:"protocol,omitempty"`
	// ResolvedModel is the model the agent really uses, as it reports it, also
	// when the person chose none (Model empty).
	ResolvedModel string `json:"resolvedModel,omitempty"`
	// DefaultEffort is the effort the agent applies when none was chosen, only when
	// the person's own configuration says it (never invented).
	DefaultEffort string `json:"defaultEffort,omitempty"`
	// SupportsEffort and Efforts say whether the model in use takes an effort level
	// and which ones, only for a model the agent's catalog did not report.
	SupportsEffort *bool          `json:"supportsEffort,omitempty"`
	Efforts        []EffortOption `json:"efforts,omitempty"`
}

// Empty reports whether the agent said nothing about the session yet.
func (d SessionDetails) Empty() bool {
	return d.Provider == "" && d.Model == "" && d.Effort == "" && d.Protocol == "" && d.ResolvedModel == "" &&
		d.DefaultEffort == "" && d.SupportsEffort == nil && len(d.Efforts) == 0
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
