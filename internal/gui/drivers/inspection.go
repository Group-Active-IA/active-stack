package drivers

import "context"

// InspectionSession exposes bounded metadata for an already open agent chat.
type InspectionSession interface {
	MCPInventory() (MCPInventory, error)
	NativeMemory(context.Context) (NativeMemoryStatus, error)
}

// MCPInventory holds observations from the active chat, including tool names
// for calls the agent already made. It is not a connector configuration list.
type MCPInventory struct {
	Servers   []MCPServer `json:"servers"`
	Truncated bool        `json:"truncated,omitempty"`
}

type MCPServer struct {
	Name   string   `json:"name"`
	Status string   `json:"status"`
	Tools  []string `json:"tools,omitempty"`
}

type NativeMemoryStatus struct {
	Ready               bool   `json:"ready"`
	ConsolidatedThreads uint32 `json:"consolidatedThreads"`
}
