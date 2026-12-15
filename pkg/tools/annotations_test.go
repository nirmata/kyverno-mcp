package tools

import (
	"testing"

	"github.com/mark3labs/mcp-go/server"
)

// TestToolBehaviorHints checks the behavior hints each tool publishes.
// A tool registered without hints is reported with the library defaults,
// which describe it as destructive and not read-only.
func TestToolBehaviorHints(t *testing.T) {
	s := server.NewMCPServer("kyverno-mcp-test", "0.0.0")
	ListContexts(s)
	SwitchContext(s)
	ApplyPolicies(s)
	Help(s)
	ShowViolations(s)

	type hints struct {
		readOnly, destructive, idempotent, openWorld bool
	}
	want := map[string]hints{
		"help":            {readOnly: true, idempotent: true},
		"list_contexts":   {readOnly: true, idempotent: true},
		"show_violations": {readOnly: true, idempotent: true, openWorld: true},
		"apply_policies":  {readOnly: true, idempotent: true, openWorld: true},
		"switch_context":  {idempotent: true},
	}

	registered := s.ListTools()
	if len(registered) != len(want) {
		t.Errorf("registered %d tools, test covers %d: add the new tool to this test", len(registered), len(want))
	}

	for name, w := range want {
		st, ok := registered[name]
		if !ok {
			t.Errorf("tool %q is not registered", name)
			continue
		}
		a := st.Tool.Annotations
		check := func(hint string, got *bool, want bool) {
			if got == nil {
				t.Errorf("%s: %s is not set", name, hint)
				return
			}
			if *got != want {
				t.Errorf("%s: %s = %v, want %v", name, hint, *got, want)
			}
		}
		check("readOnlyHint", a.ReadOnlyHint, w.readOnly)
		check("destructiveHint", a.DestructiveHint, w.destructive)
		check("idempotentHint", a.IdempotentHint, w.idempotent)
		check("openWorldHint", a.OpenWorldHint, w.openWorld)
	}
}
