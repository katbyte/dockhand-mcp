package tools

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/katbyte/dockhand-mcp/sdk/dockhandtest"
	mcpregistry "github.com/katbyte/go-kt/mcp/registry"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// askingSession is a session of every tool the options load, to a client that answers each question it is asked with reply. asked is what it has
// been asked so far.
func askingSession(t *testing.T, dock *dockhandtest.Server, opts Options, reply string) (cs *mcp.ClientSession, asked func() []string) {
	t.Helper()

	srv := newServer()
	opts.Toolsets = []string{mcpregistry.All}
	if _, err := RegisterAll(srv, dock.Client(), opts); err != nil {
		t.Fatal(err)
	}

	st, ct := mcp.NewInMemoryTransports()
	if _, err := srv.Connect(context.Background(), st, nil); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var questions []string
	answer := func(_ context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		mu.Lock()
		defer mu.Unlock()
		questions = append(questions, req.Params.Message)

		return &mcp.ElicitResult{Action: reply}, nil
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "c", Version: "0"}, &mcp.ClientOptions{ElicitationHandler: answer}).Connect(context.Background(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })

	return cs, func() []string {
		mu.Lock()
		defer mu.Unlock()

		return slices.Clone(questions)
	}
}

// called calls a tool and says whether it was refused.
func called(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (refused bool) {
	t.Helper()

	res, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}

	return res.IsError
}

// With Ask, each call of a tool that changes runs only once the person at the client says yes to it. A tool that only reads is not asked about,
// and neither is a call that only shows what it would do: switching the login off without confirm.
func TestAsk(t *testing.T) {
	t.Parallel()

	for _, reply := range []string{"accept", "decline", "cancel"} {
		t.Run(reply, func(t *testing.T) {
			t.Parallel()

			dock := withUsers(t)
			dock.Answer(offeredCall, offered)
			dock.Answer(loginSave, loginIsOn)
			cs, asked := askingSession(t, dock, Options{EnableWrite: true, EnableDelete: true, Ask: true}, reply)

			if called(t, cs, "user_list", nil) || called(t, cs, "login_set", map[string]any{"enabled": false}) {
				t.Error("a read or a switch without confirm was refused")
			}
			if got := asked(); len(got) != 0 {
				t.Errorf("a call that changes nothing was asked about: %q", got)
			}

			// how long a session lasts is set without confirm, so it is asked about
			refused := called(t, cs, "login_set", map[string]any{"session_timeout": 7200})
			got := asked()
			if len(got) != 1 || !strings.Contains(got[0], "run login_set?") || !strings.Contains(got[0], "session_timeout: 7200") {
				t.Errorf("the question = %q, want one naming the tool and what it was called with", got)
			}

			sent := len(dock.Requests(loginSave))
			if reply == "accept" {
				if sent != 1 {
					t.Errorf("said yes: %d sent, want the change made", sent)
				}

				return
			}
			if !refused || sent != 0 {
				t.Errorf("said %s: refused %v, %d sent, want it refused and nothing sent", reply, refused, sent)
			}
		})
	}
}

// A tool that waits for confirm on some calls only says which of its calls only show what they would do.
func TestWhatIsAskedAboutWithoutConfirm(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		say     sayBeforeAsk
		sent    string
		preview bool
	}{
		{loginSetAsked, `{"enabled":false}`, true},
		{loginSetAsked, `{"enabled":false,"session_timeout":7200}`, false},
		{loginSetAsked, `{"default_provider":"local"}`, false},
		{restoreAsked, `{"snapshot":"a","in_place":true}`, true},
		{restoreAsked, `{"snapshot":"a","in_place":true,"confirm":true}`, false},
		{restoreAsked, `{"snapshot":"a","to":"/restored"}`, false},
		{restoreAsked, `{"snapshot":"a","to":"/restored","dry_run":true}`, true},
	} {
		// as the registry reads a call with no confirm and no dry run: one that only shows what it would do
		got, err := tc.say(t.Context(), mcpregistry.AskedCall{Arguments: []byte(tc.sent), Preview: !strings.Contains(tc.sent, `"confirm":true`)})
		if err != nil || got.Preview != tc.preview {
			t.Errorf("%s: preview %v, %v, want %v", tc.sent, got.Preview, err, tc.preview)
		}
	}
}

// A client that cannot ask its user is refused a tool that asks, and Ask without EnableWrite is refused, as nothing would be there to ask about.
func TestAskNeedsAClientThatAsksAndWrites(t *testing.T) {
	t.Parallel()

	dock := withUsers(t)
	suite := session(t, dock, Options{EnableWrite: true, Ask: true})
	if msg := suite.CallErr(t, "login_set", map[string]any{"session_timeout": 7200}); !strings.Contains(msg, "cannot ask its user") {
		t.Errorf("a client that cannot ask was told %q", msg)
	}
	if n := len(dock.Requests(loginSave)); n != 0 {
		t.Errorf("%d changes were sent for a client that cannot ask", n)
	}

	if msg := refused(t, Options{Ask: true}); !strings.Contains(msg, "--ask needs --enable-write") {
		t.Errorf("ask without writes = %q", msg)
	}
}
