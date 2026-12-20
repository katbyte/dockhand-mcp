package workarounds

import (
	pandorest "github.com/katbyte/pandorest/importer/workarounds"
	"github.com/katbyte/pandorest/openapi"
)

// stackActionAnswers says what starting, stopping, restarting, deploying and taking down a stack answer a caller that asks for JSON, which is how
// this client asks for everything.
type stackActionAnswers struct{}

func (stackActionAnswers) Name() string    { return Service + "-stack-action-answers" }
func (stackActionAnswers) Service() string { return Service }

func (stackActionAnswers) Bug() string {
	return "the five calls that act on a stack answer a job's id to a caller that will take anything, and to one that asks for JSON alone they do the work first and answer how it went: success, with what was done in output or why not in error, all with HTTP 200. Starting, stopping and taking down declare the job's id alone; restarting and deploying declare nothing and describe a stream of events"
}

func (stackActionAnswers) Apply(spec *openapi.Spec) error {
	answer := func() pandorest.Answer {
		return pandorest.Shape(record(map[string]*openapi.Schema{
			"success": said(flag(), "whether the action did what was asked; false comes with HTTP 200 all the same"),
			"output":  said(text(), "what was done, when it succeeded"),
			"error":   said(text(), "why not, when it did not"),
			"jobId":   said(text(), "the job the action runs as, for a caller that did not ask for JSON alone and so was not made to wait: GET /api/jobs/{id} says how it went"),
		}))
	}

	// starting, stopping and taking down declare the job's id alone
	jobID := pandorest.Shape(&openapi.Schema{Type: openapi.TypeObject, Properties: map[string]*openapi.Schema{"jobId": text()}, Required: []string{"jobId"}})
	corrections := map[string]pandorest.Correction{}
	for _, action := range []string{"start", "stop", "down"} {
		corrections["POST /api/stacks/{name}/"+action] = pandorest.Correction{Declared: jobID, Answers: answer()}
	}
	if err := pandorest.WrongAnswers(pandorest.About{Service: Service}, corrections).Apply(spec); err != nil {
		return err
	}

	return pandorest.AddAnswers(spec, map[string]pandorest.Answer{
		"POST /api/stacks/{name}/restart": answer(),
		"POST /api/stacks/{name}/deploy":  answer(),
	})
}
