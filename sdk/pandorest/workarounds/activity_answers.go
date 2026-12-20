package workarounds

import (
	pandorest "github.com/katbyte/pandorest/importer/workarounds"
	"github.com/katbyte/pandorest/openapi"
)

// activityAnswers gives what the activity log answers the fields a server sends, where the document declares a few of an event's and none of the
// counts by action.
type activityAnswers struct{}

func (activityAnswers) Name() string    { return Service + "-activity-answers" }
func (activityAnswers) Service() string { return Service }

func (activityAnswers) Bug() string {
	return "GET /api/activity declares four fields of an event, its number, the container's name, the action and when, and a 1.0.51 server sends the environment's number and name, the container's id, its image and what Docker said of the event as well, the exit code of a death and the signal of a kill among it; GET /api/activity/stats declares its counts by action an object with nothing in it, and answers a number for each action"
}

func (activityAnswers) Apply(spec *openapi.Spec) error {
	if err := pandorest.AddProperties(spec, map[string]map[string]*openapi.Schema{"GET /api/activity events[]": {
		"environmentId":   integer(),
		"environmentName": text(),
		"environmentIcon": text(),
		"containerId":     text(),
		"image":           text(),
		"createdAt":       text(),
		"actorAttributes": said(byName(text()), "what Docker said of the event: the container's labels, and by kind exitCode for a death, signal for a kill and oldName for a rename, each as text"),
	}}); err != nil {
		return err
	}
	log, err := answerOf(spec, "/api/activity")
	if err != nil {
		return err
	}
	said(log.Properties["events"].Items.Properties["action"], "what the container did, in Docker's word: create, start, die, kill, stop, restart, destroy, pause, unpause, rename, update, oom, or health_status: healthy and health_status: unhealthy")

	return pandorest.AddShapes(spec, map[string]*openapi.Schema{"GET /api/activity/stats byAction": said(byName(integer()), "how many events of each action the log holds")})
}
