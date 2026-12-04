package drivers

import "github.com/Group-Active-IA/active-stack/internal/model"

// SessionDetails describes a selected model when a driver can obtain it from
// the agent's protocol. Providers or models not reported by the agent are omitted.
type SessionDetails struct {
	Provider           string               `json:"provider,omitempty"`
	Model              string               `json:"model,omitempty"`
	Effort             string               `json:"effort,omitempty"`
	Protocol           string               `json:"protocol,omitempty"`
	PermissionTier     model.PermissionTier `json:"permissionTier,omitempty"`
	PermissionFallback bool                 `json:"permissionFallback,omitempty"`
	BroadPermissions   bool                 `json:"broadPermissions,omitempty"`
}

// DescribedSession is an optional capability separate from Session.
type DescribedSession interface {
	Details() SessionDetails
}
