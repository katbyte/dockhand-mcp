package workarounds

import (
	pandorest "github.com/katbyte/pandorest/importer/workarounds"
	"github.com/katbyte/pandorest/openapi"
)

// userAnswers gives the calls about users and about how they sign in the fields a server sends, where the document leaves out when a user last signed
// in and how long a session lasts.
type userAnswers struct{}

func (userAnswers) Name() string    { return Service + "-user-answers" }
func (userAnswers) Service() string { return Service }

func (userAnswers) Bug() string {
	return "GET /api/users declares eight fields of a user and a 1.0.51 server sends whether MFA is set up, when the user last signed in and when it was made as well; POST /api/users declares four fields of the user it made and is answered with its display name, whether it is switched on, when it was made and whether the caller was signed in as it; and GET and PUT /api/auth/settings declare whether the login is on and its default provider, and are answered with how long a session lasts as well, which the request can set and nothing declared can read back"
}

func (userAnswers) Apply(spec *openapi.Spec) error {
	settings := func() map[string]*openapi.Schema {
		return map[string]*openapi.Schema{
			"id":             integer(),
			"sessionTimeout": said(integer(), "how long a session lasts, in seconds: from 3600 to 604800 whatever was asked for, or 0 for one that never ends"),
			"createdAt":      text(),
			"updatedAt":      text(),
		}
	}

	return pandorest.AddProperties(spec, map[string]map[string]*openapi.Schema{
		"GET /api/users []": {
			"mfaEnabled": flag(),
			"lastLogin":  said(text(), "when the user last signed in; null for one who never has"),
			"createdAt":  text(),
		},
		"POST /api/users": {
			"displayName":  text(),
			"isActive":     flag(),
			"createdAt":    text(),
			"autoLoggedIn": said(flag(), "sent false for a user made by a caller that was already let in"),
		},
		"GET /api/auth/settings": settings(),
		"PUT /api/auth/settings": settings(),
	})
}
