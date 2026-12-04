package codex

import (
	"context"
	"encoding/json"
	"runtime"
	"strings"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const (
	shellTool          = "active_stack_shell"
	patchTool          = "active_stack_patch"
	commandOutputLimit = 12 << 10
)

func (p chatPolicy) toolInstructions() string {
	const common = "Use active_stack_shell to read project files and execute commands. This tool uses Active Stack's separate sandbox, which has network access disabled. The absence of a native Codex environment does not disable active_stack_shell. Report the tool result accurately. "
	if p.writable() {
		return common + "The Active Stack shell may edit files inside the project. Use it for edits when the user asks; the sandbox blocks access outside the permitted scope."
	}
	if runtime.GOOS == "windows" {
		return common + "The Active Stack shell is read-only. Use active_stack_patch to request a mediated edit when the user asks."
	}
	return common + "The Active Stack shell is read-only."
}

func (p chatPolicy) dynamicTools() []any {
	tools := []any{toolSpec(shellTool,
		"Run a shell script in the Active Stack project sandbox. Use this for reading files and running local commands. Use PowerShell syntax on Windows and POSIX sh syntax elsewhere. The working directory and permissions are fixed.",
		"command")}
	if !p.writable() && runtime.GOOS == "windows" {
		tools = append(tools, toolSpec(patchTool,
			"Propose an exact textual change to one file for the user to review. Use a relative path. For operation add, diff is complete new file content. For operation update, diff is exactly one unified hunk beginning with @@ and ending with a newline.",
			"operation", "path", "diff"))
	}
	return tools
}

func toolSpec(name, description string, fields ...string) map[string]any {
	properties := make(map[string]any, len(fields))
	for _, field := range fields {
		properties[field] = map[string]string{"type": "string"}
	}
	return map[string]any{"type": "function", "name": name, "description": description,
		"inputSchema": map[string]any{"type": "object", "properties": properties, "required": fields, "additionalProperties": false}}
}

func (c *conversation) toolResult(id json.RawMessage, success bool, output string) error {
	return c.queue(map[string]any{"id": id, "result": map[string]any{"success": success,
		"contentItems": []any{map[string]string{"type": "inputText", "text": output}}}})
}

func (c *conversation) toolCall(msg rpcMessage, n notification) {
	key := itemKey{n.ThreadID, n.TurnID, n.CallID}
	if c.runner == nil || !c.active || n.ThreadID != c.thread || n.TurnID != c.turn ||
		c.turn == "" || n.CallID == "" || len(n.CallID) > 128 || c.seen[key] || len(c.seen) >= 64 {
		_ = c.toolResult(msg.ID, false, "Inactive, duplicate or unsupported tool request.")
		return
	}
	c.seen[key] = true
	switch n.Tool {
	case shellTool:
		var args struct{ Command string }
		if json.Unmarshal(n.Arguments, &args) != nil || strings.TrimSpace(args.Command) == "" ||
			len(args.Command) > 8<<10 || strings.ContainsRune(args.Command, 0) || c.command || c.pending != nil {
			_ = c.toolResult(msg.ID, false, "Invalid shell command or another request is active.")
			return
		}
		argv := sandboxCommand(args.Command)
		if len(argv) == 0 {
			_ = c.toolResult(msg.ID, false, "The project sandbox could not start a shell.")
			return
		}
		c.command = true
		command := drivers.Command{ID: n.TurnID + "/" + n.CallID, Command: args.Command, Directory: c.dir, Status: "inProgress"}
		c.emit(drivers.Event{Type: "command.started", Command: &command})
		go c.runCommand(msg.ID, key, argv, command)
	case patchTool:
		var args struct{ Operation, Path, Diff string }
		if c.policy.writable() || runtime.GOOS != "windows" || c.pending != nil || c.command || json.Unmarshal(n.Arguments, &args) != nil {
			_ = c.toolResult(msg.ID, false, "The edit request is unavailable.")
			return
		}
		change := fileChange{Path: args.Path, Diff: args.Diff}
		change.Kind.Type = args.Operation
		if !c.requestPatch(msg.ID, key, change, true) {
			_ = c.toolResult(msg.ID, false, "The requested diff does not match a reviewable change.")
		}
	default:
		_ = c.toolResult(msg.ID, false, "Unsupported tool.")
	}
}

func (c *conversation) runCommand(id json.RawMessage, key itemKey, argv []string, command drivers.Command) {
	ctx, cancel := context.WithTimeout(c.ctx, 32*time.Second)
	defer cancel()
	var result struct {
		ExitCode *int
		Stdout   string
		Stderr   string
	}
	err := c.runner.request(ctx, "command/exec", c.commandOptions(argv, 30_000), &result)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.command = false
	if c.closing || !c.active || c.turn != key.turn {
		return
	}
	success := err == nil && result.ExitCode != nil && *result.ExitCode == 0
	command.Status = "failed"
	command.ExitCode = result.ExitCode
	output := result.Stdout
	if result.Stderr != "" {
		if output != "" && !strings.HasSuffix(output, "\n") {
			output += "\n"
		}
		output += result.Stderr
	}
	if success {
		command.Status = "completed"
	}
	if err != nil || result.ExitCode == nil {
		command.Reason = "sandbox"
		output = "The sandbox could not run this command."
	}
	command.Truncated = len(output) > commandOutputLimit
	if command.Truncated {
		output = strings.ToValidUTF8(output[:commandOutputLimit], "")
	}
	command.Output = output
	c.emit(drivers.Event{Type: "command.completed", Command: &command})
	reply := command.Output
	if command.Truncated {
		reply += "\n[Output truncated by Active Stack]"
	}
	_ = c.toolResult(id, success, reply)
}
