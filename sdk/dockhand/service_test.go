package dockhand

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/katbyte/pandorest/client"
)

// This file is written by hand, beside the generated ones: it tests what is Dockhand's own about being talked to (service.go).

// aToken is an API token in the shape Dockhand mints them, and no real one.
const aToken = "dh_0000000000000000000000000000000000000000000"

// answering is a server that answers every request with fn, closed when the test ends.
func answering(t *testing.T, fn http.HandlerFunc) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(fn)
	t.Cleanup(srv.Close)

	return srv
}

func TestNewWithoutLogin(t *testing.T) {
	t.Parallel()

	var sent []http.Header
	var mu sync.Mutex
	srv := answering(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		sent = append(sent, r.Header.Clone())
		mu.Unlock()
		_, _ = w.Write([]byte(`{"authenticated":false,"authEnabled":false}`))
	})

	open, err := NewWithoutLogin(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := open.GetAuthSession(context.Background()); err != nil {
		t.Fatal(err)
	}
	withToken, err := New(srv.URL, aToken)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := withToken.GetAuthSession(context.Background()); err != nil {
		t.Fatal(err)
	}

	if len(sent) != 2 || sent[0].Get("Authorization") != "" || sent[1].Get("Authorization") != "Bearer "+aToken {
		t.Errorf("Authorization was %q and %q: nothing with no login, and the token as a bearer header with one", sent[0].Get("Authorization"), sent[1].Get("Authorization"))
	}
	if !strings.HasPrefix(sent[0].Get("User-Agent"), "dockhand-mcp/") {
		t.Errorf("User-Agent = %q, want this client's name and version", sent[0].Get("User-Agent"))
	}

	if _, err := NewWithoutLogin("dockhand:3000"); err == nil || !strings.Contains(err.Error(), "http://dockhand:3000") {
		t.Errorf("an address that is none = %v, want it refused with an example of one", err)
	}
}

func TestErrorMessages(t *testing.T) {
	t.Parallel()

	for body, want := range map[string]string{
		`{"error":"Environment not found"}`:                                "Environment not found",
		`{"error":"Unauthorized","message":"Authentication required"}`:     "Unauthorized|Authentication required",
		`{"error":"Failed to deploy","details":"compose file is missing"}`: "Failed to deploy|compose file is missing",
		`{"error":"Not found","message":"not found"}`:                      "Not found",
		`{"error":"  "}`: "",
		`Not found`:      "",
		`[]`:             "",
		``:               "",
	} {
		if got := strings.Join(errorMessages([]byte(body)), "|"); got != want {
			t.Errorf("errorMessages(%s) = %q, want %q", body, got, want)
		}
	}
}

func TestNote(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		failure client.Failure
		want    string
	}{
		"a token refused":           {client.Failure{StatusCode: http.StatusUnauthorized, Credentialed: true}, "the API token was refused"},
		"no token where one is due": {client.Failure{StatusCode: http.StatusUnauthorized}, "was sent no API token"},
		"a call kept for a session": {client.Failure{StatusCode: http.StatusUnauthorized, Credentialed: true, Body: []byte(`{"error":"Not authenticated"}`)}, "answers a logged-in session and no API token"},
		"the free edition":          {client.Failure{StatusCode: http.StatusForbidden, Credentialed: true, Body: []byte(`{"error":"Enterprise license required","status":403}`)}, "Enterprise edition"},
		"not allowed":               {client.Failure{StatusCode: http.StatusForbidden, Credentialed: true, Body: []byte(`{"error":"Permission denied"}`)}, "may not do this"},
		"a call that is not there":  {client.Failure{StatusCode: http.StatusNotFound, Body: []byte("Not found")}, "does not answer this call"},
		"a thing that is not there": {client.Failure{StatusCode: http.StatusNotFound, Body: []byte(`{"error":"Environment not found"}`)}, ""},
		"the server's own failure":  {client.Failure{StatusCode: http.StatusInternalServerError, Body: []byte(`{"error":"Failed to restart container"}`)}, ""},
	} {
		got := note(tc.failure)
		if (tc.want == "") != (got == "") || !strings.Contains(got, tc.want) {
			t.Errorf("%s: note = %q, want %q", name, got, tc.want)
		}
	}
}

// A refusal reaches its reader as what Dockhand said, with what is known of it here, and is recognised for what it is.
func TestRefusals(t *testing.T) {
	t.Parallel()

	srv := answering(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/environments":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"Unauthorized","message":"Authentication required"}`))
		case "/api/audit":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"Enterprise license required","status":403}`))
		default:
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte("Not found"))
		}
	})

	withToken, err := New(srv.URL, aToken)
	if err != nil {
		t.Fatal(err)
	}
	open, err := NewWithoutLogin(srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	_, err = withToken.GetEnvironments(context.Background())
	if !client.IsUnauthorized(err) || !strings.Contains(err.Error(), "Authentication required") || !strings.Contains(err.Error(), "the API token was refused") || strings.Contains(err.Error(), aToken) {
		t.Errorf("a token refused = %v", err)
	}
	_, err = open.GetEnvironments(context.Background())
	if !client.IsUnauthorized(err) || !strings.Contains(err.Error(), "login switched on") || !strings.Contains(err.Error(), "Profile, API tokens") {
		t.Errorf("no token where one is due = %v", err)
	}
	_, err = withToken.GetAudit(context.Background(), GetAuditOptions{})
	if !client.IsForbidden(err) || !strings.Contains(err.Error(), "Enterprise license required") || !strings.Contains(err.Error(), "Enterprise edition") {
		t.Errorf("a call of the Enterprise edition = %v", err)
	}
	_, err = withToken.GetBackupConfigs(context.Background(), GetBackupConfigsOptions{})
	if !client.IsNotFound(err) || !strings.Contains(err.Error(), "does not answer this call") {
		t.Errorf("a call the server does not answer = %v", err)
	}
}

// traced collects what a client says it sent and was sent.
type traced struct {
	mu    sync.Mutex
	lines []string
}

func (l *traced) Debugf(format string, args ...any) { l.add(format, args...) }
func (l *traced) Tracef(format string, args ...any) { l.add(format, args...) }

func (l *traced) add(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

func (l *traced) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()

	return strings.Join(l.lines, "\n")
}

// Nothing that lets someone in is ever in a trace: not the API token, not a session's cookie, not a password, and not the keys and tokens Dockhand is
// given to reach a host or a repository with.
func TestTheTraceHoldsNoSecret(t *testing.T) {
	t.Parallel()

	srv := answering(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/auth/login":
			http.SetCookie(w, &http.Cookie{Name: "dockhand_session", Value: "a-session-cookie", Path: "/"}) //nolint:gosec // G124: a canned server's cookie, over the plain HTTP a test is served on
			_, _ = w.Write([]byte(`{"success":true}`))
		case "/api/auth/tokens":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":1,"token":"dh_1111111111111111111111111111111111111111111","tokenPrefix":"11111111"}`))
		default:
			_, _ = w.Write([]byte(`{"id":7,"name":"kept-name","hasHawserToken":true}`))
		}
	})

	log := &traced{}
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	session, err := NewWithoutLogin(srv.URL, client.WithLog(log), client.WithCookies(jar))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := session.PostAuthLogin(context.Background(), PostAuthLoginRequest{Username: "sent-name", Password: "a-login-password", Provider: "local"}); err != nil {
		t.Fatal(err)
	}
	if _, err := session.PostAuthTokens(context.Background(), PostAuthTokensRequest{Name: "a-token-name", Password: "a-login-password"}); err != nil {
		t.Fatal(err)
	}

	withToken, err := New(srv.URL, aToken, client.WithLog(log))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := withToken.PostEnvironments(context.Background(), PostEnvironmentsRequest{Name: "sent-environment", ConnectionType: "hawser-standard", Host: "agent", HawserToken: "an-agent-token", TlsKey: "a-tls-key", TlsCert: "a-certificate"}); err != nil {
		t.Fatal(err)
	}

	said := log.String()
	for _, shown := range []string{"/api/auth/login", "/api/environments", "sent-name", "a-token-name", "sent-environment", "kept-name", "a-certificate"} {
		if !strings.Contains(said, shown) {
			t.Errorf("the trace does not show %q, so it is not the exchanges that were traced:\n%s", shown, said)
		}
	}
	for _, secret := range []string{aToken, "dh_1111111111111111111111111111111111111111111", "a-session-cookie", "a-login-password", "an-agent-token", "a-tls-key"} {
		if strings.Contains(said, secret) {
			t.Errorf("the trace shows %q:\n%s", secret, said)
		}
	}
}

// TestEmptiesAndNullsAreSent holds the client to how Dockhand is told to forget something: it keeps what a change leaves out, so an empty text, a 0
// or a null has to be sent as one, and nothing else beside it.
func TestEmptiesAndNullsAreSent(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	var sent string
	srv := answering(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var fields any
		_ = json.Unmarshal(body, &fields)
		ordered, _ := json.Marshal(fields)
		mu.Lock()
		sent = r.Method + " " + r.URL.EscapedPath() + "?" + r.URL.RawQuery + " " + string(ordered)
		mu.Unlock()
		_, _ = w.Write([]byte(`{}`))
	})
	c, err := NewWithoutLogin(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	// sends checks a call sent what is wanted, and nothing else
	sends := func(what, want string) func(any, error) {
		return func(_ any, err error) {
			t.Helper()
			mu.Lock()
			got := sent
			mu.Unlock()
			switch {
			case err != nil:
				t.Errorf("forgetting %s: %v", what, err)
			case got != want:
				t.Errorf("forgetting %s sent\n%s\nwant\n%s", what, got, want)
			default:
			}
		}
	}

	sends("an environment's public address", `PUT /api/environments/2? {"publicIp":""}`)(c.PutEnvironmentsById(ctx, 2, PutEnvironmentsByIdRequest{PublicIp: new("")}))
	sends("a registry's credentials, beside the name and address a change must carry", `PUT /api/registries/2? {"name":"mirror","password":"","url":"https://mirror.example","username":""}`)(c.PutRegistriesById(ctx, 2, PutRegistriesByIdRequest{Name: "mirror", Url: "https://mirror.example", Username: new(""), Password: new("")}))
	sends("general settings, only the ones named", `POST /api/settings/general? {"externalStackPaths":["/srv/stacks"],"primaryStackLocation":"","scanRetentionGraceDays":0,"showWhatsNew":false}`)(c.PostSettingsGeneral(ctx, PostSettingsGeneralRequest{ScanRetentionGraceDays: new(0), PrimaryStackLocation: new(""), ExternalStackPaths: []string{"/srv/stacks"}, ShowWhatsNew: new(false)}))
	sends("no general setting", `POST /api/settings/general? {}`)(c.PostSettingsGeneral(ctx, PostSettingsGeneralRequest{}))
	sends("a user's email and display name", `PUT /api/users/2? {"displayName":"","email":""}`)(c.PutUsersById(ctx, 2, PutUsersByIdRequest{Email: new(""), DisplayName: new("")}))
	sends("a session that never ends", `PUT /api/auth/settings? {"sessionTimeout":0}`)(c.PutAuthSettings(ctx, PutAuthSettingsRequest{SessionTimeout: new(0)}))
	sends("a provider's administrator claim and value", `PUT /api/auth/oidc/2? {"adminClaim":"","adminValue":""}`)(c.PutAuthOidcById(ctx, 2, PutAuthOidcByIdRequest{AdminClaim: new(""), AdminValue: new("")}))
	sends("a tag's icon", `PUT /api/tags/7? {"icon":""}`)(c.PutTagsById(ctx, 7, PutTagsByIdRequest{Icon: new("")}))
	sends("a config set's description", `PUT /api/config-sets/4? {"description":""}`)(c.PutConfigSetsById(ctx, 4, PutConfigSetsByIdRequest{Description: new("")}))
	sends("the landing page, for everyone", `PUT /api/settings/navigation?scope=global {"landingPage":null}`)(c.PutSettingsNavigation(ctx, PutSettingsNavigationRequest{LandingPage: client.Null[string]()}, PutSettingsNavigationOptions{Scope: "global"}))
	sends("log favourites, names and groups in one list", `POST /api/preferences/favorites? {"action":"reorder","environmentId":1,"favorites":["loose",{"containers":["web-1"],"name":"front"}]}`)(c.PostPreferencesFavorites(ctx, PostPreferencesFavoritesRequest{Action: "reorder", EnvironmentId: 1, Favorites: []any{"loose", map[string]any{"name": "front", "containers": []string{"web-1"}}}}))
	sends("no log favourites", `POST /api/preferences/favorites? {"action":"reorder","environmentId":1,"favorites":[]}`)(c.PostPreferencesFavorites(ctx, PostPreferencesFavoritesRequest{Action: "reorder", EnvironmentId: 1, Favorites: []any{}}))
	sends("a stack's secret provider, with the file Dockhand will not save a stack without", `PUT /api/stacks/a%20web/compose?env=2 {"content":"services: {}\n","secretProviderId":null}`)(c.PutStacksByNameCompose(ctx, "a web", PutStacksByNameComposeRequest{Content: "services: {}\n", SecretProviderId: client.Null[SecretProviderID]()}, PutStacksByNameComposeOptions{Env: 2}))
	sends("a git stack's branch and provider", `PUT /api/git/stacks/4? {"branch":null,"secretProviderId":null}`)(c.PutGitStacksById(ctx, 4, PutGitStacksByIdRequest{Branch: client.Null[string](), SecretProviderId: client.Null[SecretProviderID]()}))
	sends("a git stack's two paths", `PUT /api/git/stacks/4? {"contextDir":null,"envFilePath":null}`)(c.PutGitStacksById(ctx, 4, PutGitStacksByIdRequest{EnvFilePath: client.Null[string](), ContextDir: client.Null[string]()}))
	sends("a git stack's webhook secret, with the webhook switched off", `PUT /api/git/stacks/4? {"webhookEnabled":false,"webhookSecret":null}`)(c.PutGitStacksById(ctx, 4, PutGitStacksByIdRequest{WebhookEnabled: new(false), WebhookSecret: client.Null[string]()}))
	sends("a repository's credential", `PUT /api/git/repositories/2? {"credentialId":null}`)(c.PutGitRepositoriesById(ctx, 2, PutGitRepositoriesByIdRequest{CredentialId: client.Null[GitCredentialID]()}))
	sends("a backup's schedule, with what it keeps", `PUT /api/backup/configs/4? {"retention":{"keepLast":3},"schedule":""}`)(c.PutBackupConfigsById(ctx, 4, PutBackupConfigsByIdRequest{Schedule: new(""), Retention: client.NullableOf(PutBackupConfigsByIdRequestRetention{KeepLast: 3})}))
	sends("a backup's schedule and what it keeps", `PUT /api/backup/configs/4? {"retention":null,"schedule":""}`)(c.PutBackupConfigsById(ctx, 4, PutBackupConfigsByIdRequest{Schedule: new(""), Retention: client.Null[PutBackupConfigsByIdRequestRetention]()}))
	sends("a destination's backup flags", `PUT /api/backup/destinations/2? {"backupFlags":""}`)(c.PutBackupDestinationsById(ctx, 2, PutBackupDestinationsByIdRequest{BackupFlags: new("")}))
}
