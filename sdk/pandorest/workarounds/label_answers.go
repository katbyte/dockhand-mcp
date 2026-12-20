package workarounds

import (
	pandorest "github.com/katbyte/pandorest/importer/workarounds"
	"github.com/katbyte/pandorest/openapi"
)

// labelAnswers gives the colours of the labels of environments the shape a server sends them in, where the document declares an object of nothing.
type labelAnswers struct{}

func (labelAnswers) Name() string    { return Service + "-label-answers" }
func (labelAnswers) Service() string { return Service }

func (labelAnswers) Bug() string {
	return "GET /api/labels declares the colours it answers as an object with no fields, and a 1.0.51 server answers the colour of each label that has one, as #rrggbb, by the label's name: a label no environment has any more is there too, with the colour it kept"
}

func (labelAnswers) Apply(spec *openapi.Spec) error {
	return pandorest.AddShapes(spec, map[string]*openapi.Schema{"GET /api/labels colors": said(byName(text()), "the colour of each label that has one, by the label's name")})
}
