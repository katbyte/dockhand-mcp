package dockhand

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/katbyte/go-kt/version"
	"github.com/katbyte/pandorest/client"
)

// service is what is Dockhand's own about being talked to. This file is written by hand, beside the generated ones.
var service = client.Service{
	Name:           "Dockhand",
	UserAgent:      "dockhand-mcp/" + version.Version,
	Example:        "dockhand:3000",
	RedirectAdvice: "set the server url to the address Dockhand itself answers on",
	// what Dockhand is sent that a trace would otherwise show: the keys it is given to reach a host and a repository with. Its tokens, passwords and
	// secrets are named as such, and hidden unasked
	SecretNames: []string{"tlsKey", "sshPrivateKey", "sshPassphrase"},
	Messages:    errorMessages,
	Note:        note,
}

// NewWithoutLogin returns a client that sends no credentials: for a Dockhand run with its login switched off, and, made with client.WithCookies, for
// logging in to one that has it on, which is how a token is first come by. New, which is generated, wants a token.
func NewWithoutLogin(baseURL string, opts ...client.Option) (*Client, error) {
	return Connect(baseURL, "", opts...)
}

// Connect returns a client for a Dockhand as it is run: one that sends the API token it is given, or nothing for a Dockhand whose login is switched
// off and so has no token to give.
func Connect(baseURL, token string, opts ...client.Option) (*Client, error) {
	c, err := service.New(baseURL, client.Bearer(strings.TrimSpace(token)), opts...)
	if err != nil {
		return nil, err
	}

	return &Client{Client: c}, nil
}

// AcceptJob is what a call Dockhand can run in the background is given as its Accept option to be answered with the id of a job at once, where it
// otherwise does all of the work before it answers. The answer then holds JobId alone, and GetJobsById says how the job goes and how it went.
const AcceptJob = "*/*"

// refusal is how Dockhand says a call went wrong: why in error, sometimes with more in message or details.
type refusal struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Details string `json:"details"`
}

// errorMessages reads what Dockhand said went wrong out of a refusal's body, each thing it said once, or nothing when the body is not one of its
// refusals.
func errorMessages(body []byte) []string {
	var said refusal
	if err := json.Unmarshal(body, &said); err != nil {
		return nil
	}

	var out []string
	for _, part := range []string{said.Error, said.Message, said.Details} {
		if part = strings.TrimSpace(part); part != "" && !containsFold(out, part) {
			out = append(out, part)
		}
	}

	return out
}

// containsFold reports whether a list already holds a text, whatever its case: Dockhand says "Unauthorized" in one field and more in the next.
func containsFold(list []string, text string) bool {
	for _, have := range list {
		if strings.EqualFold(have, text) {
			return true
		}
	}

	return false
}

// enterpriseOnly is what Dockhand says of a call its free edition does not have.
const enterpriseOnly = "Enterprise license required"

// sessionOnly is what Dockhand says to a token, good or not, on the calls it keeps for a session: a token it does not take at all is told
// "Authentication required" instead.
const sessionOnly = "Not authenticated"

// note says what is known of a refusal on a Dockhand: who is being turned away, and what a path it does not have looks like beside a thing that is
// not there.
func note(f client.Failure) string {
	switch {
	case f.StatusCode == http.StatusUnauthorized && f.Credentialed && bytes.Contains(f.Body, []byte(sessionOnly)):
		return "this call answers a logged-in session and no API token, however good the token: it is about whoever is logged in to the web console"
	case f.StatusCode == http.StatusUnauthorized && f.Credentialed:
		return "the API token was refused: it is wrong, expired or revoked"
	case f.StatusCode == http.StatusUnauthorized:
		return "this Dockhand has its login switched on and was sent no API token: make one in the web console under Profile, API tokens"
	case f.StatusCode == http.StatusForbidden && bytes.Contains(f.Body, []byte(enterpriseOnly)):
		return "this is part of Dockhand's Enterprise edition, which this server has no licence for"
	case f.StatusCode == http.StatusForbidden:
		return "the account the API token belongs to may not do this"
	case f.StatusCode == http.StatusNotFound && !looksLikeJSON(f.Body):
		return "this server does not answer this call: it may be an older Dockhand than this client was written against, the call may be for something this server has switched off, or the server url may not be a Dockhand"
	default:
		return ""
	}
}

// looksLikeJSON reports whether a body starts as a JSON object or list does, which is how Dockhand's own refusals are told from a path it does not
// answer: its API says "not found" in JSON, and a path with no handler, or one for a feature that is switched off, in text.
func looksLikeJSON(body []byte) bool {
	trimmed := bytes.TrimSpace(body)

	return len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[')
}
