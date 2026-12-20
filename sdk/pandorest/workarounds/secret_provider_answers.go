package workarounds

import (
	pandorest "github.com/katbyte/pandorest/importer/workarounds"
	"github.com/katbyte/pandorest/openapi"
)

// secretProviderAnswers gives a secret provider the two dates a server sends with it, and a stack's variables the provider its secrets come from,
// where the document declares an object of nothing.
type secretProviderAnswers struct{}

func (secretProviderAnswers) Name() string    { return Service + "-secret-provider-answers" }
func (secretProviderAnswers) Service() string { return Service }

func (secretProviderAnswers) Bug() string {
	return "GET and POST /api/secret-providers and GET and PUT /api/secret-providers/{id} declare a provider by its number, name and type, and a 1.0.51 server sends when it was made and when it was last changed as well; GET /api/stacks/{name}/env declares the secret provider of the stack as an object with no fields, and answers its type and its name, or null for a stack that has none"
}

func (secretProviderAnswers) Apply(spec *openapi.Spec) error {
	added := map[string]map[string]*openapi.Schema{}
	for _, provider := range []string{"GET /api/secret-providers []", "POST /api/secret-providers", "GET /api/secret-providers/{id}", "PUT /api/secret-providers/{id}"} {
		added[provider] = map[string]*openapi.Schema{
			"createdAt": said(text(), "when it was made, as the server writes it"),
			"updatedAt": said(text(), "when it was last changed, which is written another way once it has been"),
		}
	}
	if err := pandorest.AddProperties(spec, added); err != nil {
		return err
	}

	return pandorest.AddShapes(spec, map[string]*openapi.Schema{"GET /api/stacks/{name}/env secretProvider": said(record(map[string]*openapi.Schema{
		"type": text(),
		"name": text(),
	}), "the secret provider the stack's secrets are loaded from when it is deployed; null for a stack that has none")})
}
