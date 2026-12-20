package workarounds

import (
	"fmt"
	"net/http"

	"github.com/katbyte/pandorest/openapi"
)

// clearedByNull marks the fields Dockhand forgets only when a change sends them null, so the client can send one null (SendNull).
type clearedByNull struct{}

func (clearedByNull) Name() string    { return Service + "-cleared-by-null" }
func (clearedByNull) Service() string { return Service }

func (clearedByNull) Bug() string {
	return "a change leaves alone what it is not sent, and the document says none of these may be null, which is the one way Dockhand forgets them: the pages Dockhand opens on, a stack's secret provider, a git stack's branch, extra .env file, copied folder, secret provider and webhook secret, a git repository's credential, and what a backup keeps"
}

// nulled is each body's fields that a null clears.
var nulled = []struct {
	method, path string
	fields       []string
}{
	{http.MethodPut, "/api/settings/navigation", []string{"landingPage", "envClickPage"}},
	{http.MethodPut, "/api/stacks/{name}/compose", []string{"secretProviderId"}},
	{http.MethodPut, "/api/git/stacks/{id}", []string{"branch", "envFilePath", "contextDir", "secretProviderId", "webhookSecret"}},
	{http.MethodPut, "/api/git/repositories/{id}", []string{"credentialId"}},
	{http.MethodPut, "/api/backup/configs/{id}", []string{"retention"}},
}

func (clearedByNull) Apply(spec *openapi.Spec) error {
	for _, body := range nulled {
		sent, err := jsonBody(spec, body.method, body.path)
		if err != nil {
			return err
		}
		for _, name := range body.fields {
			field := sent.Properties[name]
			if field == nil || field.Nullable {
				return fmt.Errorf("%s %s no longer declares %s, or now says it may be null", body.method, body.path, name)
			}
			field.Nullable = true
		}
	}

	return nil
}
