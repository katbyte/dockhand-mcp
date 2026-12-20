package workarounds

import (
	pandorest "github.com/katbyte/pandorest/importer/workarounds"
	"github.com/katbyte/pandorest/openapi"
)

// registryAnswers gives the calls about registries the fields a server sends, where the document leaves the name a registry is signed in to with out
// of its record, and declares a push answered with a job and nothing else.
type registryAnswers struct{}

func (registryAnswers) Name() string    { return Service + "-registry-answers" }
func (registryAnswers) Service() string { return Service }

func (registryAnswers) Bug() string {
	return "a registry is declared with its number, name, address, whether it is the default and whether it has credentials, and a 1.0.51 server sends the user name it signs in with and when it was made and changed as well, wherever it sends one; POST /api/images/push declares its answer a jobId, and to a caller that asks for JSON alone it answers how the push went, with the name pushed under, or why it failed"
}

func (registryAnswers) Apply(spec *openapi.Spec) error {
	added := map[string]map[string]*openapi.Schema{
		"POST /api/images/push": {
			"status":    said(text(), "complete, or error with why"),
			"message":   text(),
			"targetTag": said(text(), "the whole name the image was pushed under, its registry first"),
			"error":     text(),
		},
	}
	for _, registry := range []string{"GET /api/registries []", "POST /api/registries", "GET /api/registries/{id}", "PUT /api/registries/{id}"} {
		added[registry] = map[string]*openapi.Schema{
			"username":  said(text(), "the user name it signs in to the registry with; null for one with no credentials"),
			"createdAt": text(),
			"updatedAt": text(),
		}
	}

	return pandorest.AddProperties(spec, added)
}
