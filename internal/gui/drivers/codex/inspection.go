package codex

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const (
	mcpStartupStatusMethod = "mcpServer/startupStatus/updated"
	memoryStatusMethod     = "memory/status"
	maxServers             = 32
	maxTools               = 24
)

type mcpRegistration struct {
	thread, environment, name string
}

type mcpObservations struct {
	servers   map[mcpRegistration]*drivers.MCPServer
	truncated bool
}

func (c *conversation) MCPInventory() (drivers.MCPInventory, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closing || c.ctx.Err() != nil || c.thread == "" {
		return drivers.MCPInventory{}, drivers.ErrClosed
	}
	out := drivers.MCPInventory{Servers: []drivers.MCPServer{}, Truncated: c.mcp.truncated}
	for key, server := range c.mcp.servers {
		if key.thread == c.thread {
			out.Servers = append(out.Servers, drivers.MCPServer{
				Name: server.Name, Status: server.Status, Tools: slices.Clone(server.Tools),
			})
		}
	}
	slices.SortFunc(out.Servers, func(a, b drivers.MCPServer) int {
		if a.Name != b.Name {
			return cmp.Compare(a.Name, b.Name)
		}
		if a.Status != b.Status {
			return cmp.Compare(a.Status, b.Status)
		}
		return slices.Compare(a.Tools, b.Tools)
	})
	return out, nil
}

func (c *conversation) NativeMemory(ctx context.Context) (drivers.NativeMemoryStatus, error) {
	c.mu.Lock()
	open := !c.closing && c.thread != ""
	c.mu.Unlock()
	if !open || c.ctx.Err() != nil {
		return drivers.NativeMemoryStatus{}, drivers.ErrClosed
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var report struct {
		V2Ready               *bool
		V2ConsolidatedThreads *uint32
	}
	err := c.request(ctx, memoryStatusMethod, struct{}{}, &report)
	if err != nil {
		return drivers.NativeMemoryStatus{}, err
	}
	if report.V2Ready == nil || report.V2ConsolidatedThreads == nil {
		return drivers.NativeMemoryStatus{}, drivers.ErrProtocol
	}
	return drivers.NativeMemoryStatus{Ready: *report.V2Ready, ConsolidatedThreads: *report.V2ConsolidatedThreads}, nil
}

// observeMCPStartup runs on the notification reader with c.mu held. Early
// notifications may follow the start reply before initialize binds c.thread;
// MCPInventory only exposes registrations belonging to the bound thread.
func (c *conversation) observeMCPStartup(params json.RawMessage) {
	var input struct {
		ThreadID      string
		EnvironmentID string
		Name          string
		Status        string
		FailureReason string
	}
	if json.Unmarshal(params, &input) != nil || c.closing || input.ThreadID == "" ||
		len(input.ThreadID) > 128 || len(input.EnvironmentID) > 128 ||
		(c.thread != "" && c.thread != input.ThreadID) {
		return
	}
	status := input.Status
	switch status {
	case "starting", "ready":
	case "failed":
		if input.FailureReason == "reauthenticationRequired" {
			status = "authenticationRequired"
		}
	case "cancelled":
		status = "disconnected"
	default:
		return
	}
	if server := c.mcp.registration(mcpRegistration{input.ThreadID, input.EnvironmentID, input.Name}); server != nil {
		server.Status = status
	}
}

// observeMCPTool records the name from agent activity that already occurred.
// Content and arguments never belong to the catalog.
func (c *conversation) observeMCPTool(n notification) {
	if !validMCPName(n.Item.Tool) || len(n.Item.EnvironmentID) > 128 {
		return
	}
	key := mcpRegistration{thread: n.ThreadID, environment: n.Item.EnvironmentID, name: n.Item.Server}
	if server := c.mcp.registration(key); server != nil && !slices.Contains(server.Tools, n.Item.Tool) {
		if len(server.Tools) >= maxTools {
			c.mcp.truncated = true
			return
		}
		server.Tools = append(server.Tools, n.Item.Tool)
		slices.Sort(server.Tools)
	}
}

func (o *mcpObservations) registration(key mcpRegistration) *drivers.MCPServer {
	if !validMCPName(key.name) {
		return nil
	}
	if server := o.servers[key]; server != nil {
		return server
	}
	if len(o.servers) >= maxServers {
		o.truncated = true
		return nil
	}
	if o.servers == nil {
		o.servers = make(map[mcpRegistration]*drivers.MCPServer)
	}
	server := &drivers.MCPServer{Name: key.name, Status: "observed"}
	o.servers[key] = server
	return server
}

func validMCPName(name string) bool {
	return name != "" && len(name) <= 120 && !strings.HasPrefix(name, "/") &&
		!slices.Contains(strings.Split(name, "/"), "..") && !strings.ContainsFunc(name, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' ||
			r == '-' || r == '_' || r == '.' || r == '/')
	})
}

var _ drivers.InspectionSession = (*conversation)(nil)

func memoryStatusUnsupported(raw json.RawMessage) bool {
	var failure struct {
		Code    int
		Message string
	}
	if json.Unmarshal(raw, &failure) != nil {
		return false
	}
	return failure.Code == -32601 ||
		(failure.Code == -32600 && strings.HasPrefix(failure.Message, "Invalid request: unknown variant `"+memoryStatusMethod+"`"))
}
