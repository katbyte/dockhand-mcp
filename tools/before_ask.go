package tools

import (
	"context"
	"encoding/json"

	mcpregistry "github.com/katbyte/go-kt/mcp/registry"
)

// sayBeforeAsk is a tool's say over one call before the person is asked about it: the call as the registry reads it, given back as it should be.
type sayBeforeAsk = func(context.Context, mcpregistry.AskedCall) (mcpregistry.AskedCall, error)

// beforeAsk gives a tool, already added, its own say over one call before the person is asked about it (--ask).
func (r *registry) beforeAsk(tool string, say sayBeforeAsk) {
	r.queued()
	r.asked[tool] = say
}

// restoreAsked has a restore asked about unless it only shows what it would do: a dry run, or one in place without confirm. A restore beside what
// is there runs without confirm.
func restoreAsked(_ context.Context, call mcpregistry.AskedCall) (mcpregistry.AskedCall, error) {
	var sent struct {
		InPlace bool `json:"in_place"`
		Confirm bool `json:"confirm"`
		DryRun  bool `json:"dry_run"`
	}
	if json.Unmarshal(call.Arguments, &sent) == nil {
		call.Preview = sent.DryRun || (sent.InPlace && !sent.Confirm)
	}

	return call, nil
}

// loginSetAsked has a login change without confirm asked about unless all it would do is switch the login on or off, which waits for confirm:
// how long a session lasts and the default provider are set without it.
func loginSetAsked(_ context.Context, call mcpregistry.AskedCall) (mcpregistry.AskedCall, error) {
	var sent struct {
		SessionTimeout  *int   `json:"session_timeout"`
		DefaultProvider string `json:"default_provider"`
	}
	call.Preview = call.Preview && json.Unmarshal(call.Arguments, &sent) == nil && sent.SessionTimeout == nil && sent.DefaultProvider == ""

	return call, nil
}
