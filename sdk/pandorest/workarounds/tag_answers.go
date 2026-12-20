package workarounds

import (
	pandorest "github.com/katbyte/pandorest/importer/workarounds"
	"github.com/katbyte/pandorest/openapi"
)

// tagAnswers gives a tag the icon a server sends with it, and the two calls that say what every container and every stack of an environment is tagged
// with an answer, where the document declares none.
type tagAnswers struct{}

func (tagAnswers) Name() string    { return Service + "-tag-answers" }
func (tagAnswers) Service() string { return Service }

func (tagAnswers) Bug() string {
	return "GET /api/tags declares a tag by its number, name and colour, and a 1.0.51 server sends its icon as well, which the calls that make and change one take; GET /api/container-tags and GET /api/stack-tags declare no answer, and each answers the numbers of the tags every container, or every stack, of the environment is given, by the container's or the stack's name"
}

func (tagAnswers) Apply(spec *openapi.Spec) error {
	if err := pandorest.AddProperties(spec, map[string]map[string]*openapi.Schema{"GET /api/tags tags[]": {"icon": said(text(), "null for a tag given none")}}); err != nil {
		return err
	}

	return pandorest.AddAnswers(spec, map[string]pandorest.Answer{
		"GET /api/container-tags": pandorest.Shape(byName(listOf(integer()))),
		"GET /api/stack-tags":     pandorest.Shape(byName(listOf(integer()))),
	})
}
