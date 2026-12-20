package workarounds

import (
	"fmt"

	pandorest "github.com/katbyte/pandorest/importer/workarounds"
)

// The kinds of file a call answers, which are left unread for the caller: a file to save, or events to read as they come.
const (
	answersJSON   = "application/json"
	answersEvents = "text/event-stream"
	answersTar    = "application/x-tar"
	answersImage  = "image/*"
	answersText   = "text/plain"
	// answersFile is a download whose format the request picks: an export as JSON, CSV or a report
	answersFile = "application/octet-stream"
)

// undeclared is every GET the document declares a 200 for and says nothing of what it holds, with what the server answers there, but for the ones a
// fix of their own gives a shape as well (the stack list, a stack's compose file, where each stack's files are kept, the git stacks, and the backups).
// api-defs/README.md says which of these were seen on a real server and which could not be.
var undeclared = map[string]pandorest.Answer{
	// lists and records, answered as JSON
	"GET /api/docs":                    pandorest.JSON(),
	"GET /api/containers/{id}":         pandorest.JSON(),
	"GET /api/containers/{id}/inspect": pandorest.JSON(),
	"GET /api/profile/preferences":     pandorest.JSON(),
	"GET /api/settings/theme":          pandorest.JSON(),

	// what is happening, sent as it happens until the caller hangs up
	"GET /api/activity/events":             pandorest.File(answersEvents),
	"GET /api/audit/events":                pandorest.File(answersEvents),
	"GET /api/containers/stats/stream":     pandorest.File(answersEvents),
	"GET /api/containers/{id}/logs/stream": pandorest.File(answersEvents),
	"GET /api/dashboard/stats/stream":      pandorest.File(answersEvents),
	"GET /api/events":                      pandorest.File(answersEvents),
	"GET /api/logs/merged":                 pandorest.File(answersEvents),
	"GET /api/schedules/stream":            pandorest.File(answersEvents),

	// archives
	"GET /api/containers/{id}/files/download": pandorest.File(answersTar),
	"GET /api/images/{id}/export":             pandorest.File(answersTar),
	"GET /api/volumes/{name}/export":          pandorest.File(answersTar),

	// pictures
	"GET /api/container-icons/{name}": pandorest.File(answersImage),
	"GET /api/environments/{id}/icon": pandorest.File(answersImage),
	"GET /api/icons/selfhst/{ref}":    pandorest.File(answersImage),
	"GET /api/stacks/{name}/icon":     pandorest.File(answersImage),

	// downloads in the format asked for
	"GET /api/audit/export":               pandorest.File(answersFile),
	"GET /api/backup/snapshots/{id}/dump": pandorest.File(answersFile),
	"GET /api/images/scan/export":         pandorest.File(answersFile),
	"GET /api/vulnerabilities/export":     pandorest.File(answersFile),

	// text as it was written, which can be long: what a deploy printed, and what a metrics scraper reads
	"GET /api/stacks/{name}/deploys/{runId}/log": pandorest.File(answersText),
	"GET /metrics": pandorest.File(answersText),
}

// undeclaredResponses says what the GETs that declare no answer do answer.
var undeclaredResponses = pandorest.UndeclaredAnswers(pandorest.About{
	Name:    Service + "-undeclared-responses",
	Service: Service,
	Bug:     fmt.Sprintf("%d GETs declare a 200 and nothing of what it holds, because the handler has no example to draw one from; each answers JSON, a file or a stream of events", len(undeclared)),
}, undeclared)
