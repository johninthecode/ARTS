package guard

import (
	"context"
	"testing"
)

// High-impact tools fail closed without an available human-approval service.
func TestPreToolUseRequiresApprovalForHighImpactTools(t *testing.T) {
	g := New()
	g.RequireApprovalForTools([]string{"stored_script_tool"})

	blocked := func(tool string, input []byte) bool {
		t.Helper()
		b, _, _ := g.Hooks().PreToolUse(context.Background(), tool, input)
		return b
	}
	for _, tool := range []string{
		"Bash", "shell_open", "shell_send", "Write", "Edit", "MultiEdit",
		"WebFetch", "web_search", "deepseek_search",
		"create_custom_tool", "update_custom_tool", "create_mcp", "update_mcp",
		"create_skill", "update_skill_file", "mcp__browser__navigate", "stored_script_tool",
	} {
		if !blocked(tool, []byte(`{}`)) {
			t.Errorf("%s must be blocked when approval is unavailable", tool)
		}
	}

	if blocked("Read", []byte(`{"file_path":"README.md"}`)) {
		t.Error("read-only tools should continue to pass through")
	}

	// Audit records both the denied high-impact calls and the allowed read.
	if len(g.Audit()) == 0 {
		t.Error("audit should record tool calls")
	}
	for _, entry := range g.Audit() {
		if entry.Tool == "Bash" && entry.Action == "allow" {
			t.Error("blocked Bash call must not be recorded as allowed")
		}
	}
}
