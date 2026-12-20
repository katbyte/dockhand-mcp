package workarounds

import (
	"errors"
	"net/http"

	"github.com/katbyte/pandorest/openapi"
)

// favoriteGroupsSent lets saving the favourites of the log view send its groups, as reading them answers them.
type favoriteGroupsSent struct{}

func (favoriteGroupsSent) Name() string    { return Service + "-favorite-groups-sent" }
func (favoriteGroupsSent) Service() string { return Service }

func (favoriteGroupsSent) Bug() string {
	return "POST /api/preferences/favorites declares favorites a list of names, and a 1.0.51 server keeps a group in it as well, a record of its name and its containers, in the one list it answers: sent names alone, every group is lost"
}

func (favoriteGroupsSent) Apply(spec *openapi.Spec) error {
	sent, err := jsonBody(spec, http.MethodPost, "/api/preferences/favorites")
	if err != nil {
		return err
	}
	list := sent.Properties["favorites"]
	if list == nil || list.Items == nil || list.Items.Type != openapi.TypeString {
		return errors.New("POST /api/preferences/favorites no longer declares favorites a list of names")
	}
	sent.Properties["favorites"] = said(listOf(&openapi.Schema{}), "everything to keep for the environment's log view, in order: a container's name as a text, and a group as a record of its name and its containers")

	return nil
}
