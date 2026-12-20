package workarounds

import (
	pandorest "github.com/katbyte/pandorest/importer/workarounds"
	"github.com/katbyte/pandorest/openapi"
)

// ssoAnswers gives a single sign-on provider the fields a server sends, where the document declares the five that name it.
type ssoAnswers struct{}

func (ssoAnswers) Name() string    { return Service + "-sso-answers" }
func (ssoAnswers) Service() string { return Service }

func (ssoAnswers) Bug() string {
	return "an OIDC provider is declared with its number, name, whether it is switched on, its issuer and its client id, wherever one is answered, and a 1.0.51 server sends the rest of what was saved as well: where it sends a user back to, its scopes, the claims it names for a user's name, email and display name, for an administrator and for roles, when it was made and changed, and a mask in place of its client secret"
}

func (ssoAnswers) Apply(spec *openapi.Spec) error {
	added := map[string]map[string]*openapi.Schema{}
	for _, provider := range []string{"GET /api/auth/oidc []", "POST /api/auth/oidc", "GET /api/auth/oidc/{id}", "PUT /api/auth/oidc/{id}"} {
		added[provider] = map[string]*openapi.Schema{
			"clientSecret":      said(text(), "eight asterisks, never the secret"),
			"redirectUri":       text(),
			"scopes":            said(text(), "the scopes named, with spaces between: openid profile email unless given"),
			"usernameClaim":     text(),
			"emailClaim":        text(),
			"displayNameClaim":  text(),
			"adminClaim":        said(text(), "the claim named for an administrator, with adminValue; null when none is set"),
			"adminValue":        text(),
			"roleMappingsClaim": text(),
			"createdAt":         text(),
			"updatedAt":         text(),
		}
	}

	return pandorest.AddProperties(spec, added)
}
