package workarounds

import (
	"net/http"

	pandorest "github.com/katbyte/pandorest/importer/workarounds"
	"github.com/katbyte/pandorest/openapi"
)

// channelConfig is how a notification channel sends, as a server sends it: for mail the server it goes through, and for the rest the addresses.
func channelConfig() *openapi.Schema {
	return record(map[string]*openapi.Schema{
		"host":       text(),
		"port":       integer(),
		"secure":     flag(),
		"username":   text(),
		"password":   said(text(), "for mail: eight asterisks where a password is kept, never the password"),
		"from_email": text(),
		"from_name":  text(),
		"to_emails":  listOf(text()),
		"urls":       said(listOf(text()), "for a channel that is not mail: the addresses it sends to, in full, with whatever token or login each carries"),
	})
}

// notificationAnswers gives the calls about notification channels the fields a server sends: a channel's whole configuration and when it was made,
// what an event type is for, and which channel a link to an environment is of.
type notificationAnswers struct{}

func (notificationAnswers) Name() string    { return Service + "-notification-answers" }
func (notificationAnswers) Service() string { return Service }

func (notificationAnswers) Bug() string {
	return "a notification channel's configuration is declared with six fields where it is read and none where it is made or changed, and a 1.0.51 server sends nine, with when the channel was made and changed beside them; an event type is declared with its id and label and is sent with what it means, its group and whether it is an environment's or the system's; and a channel's link to an environment is declared without the environment, the channel's name and kind, or whether the channel itself is switched on"
}

func (notificationAnswers) Apply(spec *openapi.Spec) error {
	added := map[string]map[string]*openapi.Schema{
		"GET /api/notifications/trigger-test eventTypes[]": {
			"description": text(),
			"group":       said(text(), "container, auto_update, git_stack, stack, security or system"),
			"scope":       said(text(), "environment for what happens on a host, which a channel is told of through its link to that environment, or system"),
		},
	}
	for _, channel := range []string{"GET /api/notifications []", "POST /api/notifications", "GET /api/notifications/{id}", "PUT /api/notifications/{id}"} {
		added[channel] = map[string]*openapi.Schema{"createdAt": text(), "updatedAt": text()}
	}
	for _, link := range []string{"GET /api/environments/{id}/notifications []", "POST /api/environments/{id}/notifications", "GET /api/environments/{id}/notifications/{notificationId}", "PUT /api/environments/{id}/notifications/{notificationId}"} {
		added[link] = map[string]*openapi.Schema{
			"environmentId":  integer(),
			"channelName":    text(),
			"channelType":    text(),
			"channelEnabled": said(flag(), "whether the channel itself is switched on: a link that is on sends nothing through a channel that is off"),
			"createdAt":      text(),
			"updatedAt":      text(),
		}
	}
	// making a link alone leaves out what it is told of
	added["POST /api/environments/{id}/notifications"]["eventTypes"] = listOf(text())
	if err := pandorest.AddProperties(spec, added); err != nil {
		return err
	}

	// a channel's settings, which the document declares by the fields of one kind of channel
	for _, call := range []struct{ method, path string }{{http.MethodGet, "/api/notifications"}, {http.MethodPost, "/api/notifications"}, {http.MethodGet, "/api/notifications/{id}"}, {http.MethodPut, "/api/notifications/{id}"}} {
		channel, err := answerTo(spec, call.method, call.path)
		if err != nil {
			return err
		}
		if channel.Items != nil {
			channel = channel.Items
		}
		channel.Properties["config"] = channelConfig()
	}

	return nil
}
