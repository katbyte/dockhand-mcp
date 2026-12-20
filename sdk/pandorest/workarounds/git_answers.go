package workarounds

import (
	"errors"
	"maps"
	"net/http"

	pandorest "github.com/katbyte/pandorest/importer/workarounds"
	"github.com/katbyte/pandorest/openapi"
)

// gitRepositoryLeftovers are the fields a server sends with a git repository beyond the five the document declares: when it was saved and changed,
// and what is left of the days a repository was itself what was deployed, which nothing in the API sets any more.
func gitRepositoryLeftovers() map[string]*openapi.Schema {
	return map[string]*openapi.Schema{
		"composePath":        said(text(), "left from when a repository was itself deployed: always compose.yaml, and nothing sets it"),
		"environmentId":      said(integer(), "left from when a repository was itself deployed: always null, and nothing sets it"),
		"autoUpdate":         flag(),
		"autoUpdateSchedule": text(),
		"autoUpdateCron":     text(),
		"webhookEnabled":     said(flag(), "always false: nothing in the API switches a repository's own webhook on"),
		"webhookSecret":      text(),
		"lastSync":           said(text(), "when the repository's own copy was last fetched, which no git stack uses"),
		"lastCommit":         said(text(), "the commit the repository's own copy is at, shortened"),
		"syncStatus":         said(text(), "pending for a copy never fetched, then synced or error"),
		"syncError":          text(),
		"createdAt":          text(),
		"updatedAt":          text(),
	}
}

// gitStack is a git stack as a server sends one wherever it sends one.
func gitStack() *openapi.Schema {
	return record(map[string]*openapi.Schema{
		"id":                 integer(),
		"stackName":          text(),
		"environmentId":      said(integer(), "the environment the stack is deployed on; null for one made with none"),
		"repositoryId":       integer(),
		"branch":             said(text(), "the branch this stack follows; null for the repository's own"),
		"composePath":        said(text(), "the compose file's path in the repository"),
		"envFilePath":        said(text(), "one more .env file in the repository to fill the compose file in from; null for none"),
		"autoUpdate":         said(flag(), "whether the stack is fetched and, when something changed, deployed on a schedule"),
		"autoUpdateSchedule": said(text(), "a word for the schedule, as the web interface offers them: the cron beside it is what the schedule goes by"),
		"autoUpdateCron":     text(),
		"webhookEnabled":     flag(),
		"webhookSecret":      said(text(), "the webhook's secret, sent back whole as it was given; null for none"),
		"contextDir":         said(text(), "the folder of the repository that is copied beside the compose file; null for the folder the compose file is in"),
		"buildOnDeploy":      flag(),
		"noBuildCache":       flag(),
		"repullImages":       flag(),
		"forceRedeploy":      flag(),
		"lastSync":           text(),
		"lastCommit":         said(text(), "the commit last fetched, shortened"),
		"syncStatus":         said(text(), "pending for a stack never fetched, then synced or error"),
		"syncError":          text(),
		"syncedFiles":        said(text(), "the files last copied from the repository, each with a hash, as JSON in a text; absent in the list"),
		"createdAt":          text(),
		"updatedAt":          text(),
		"repository": said(record(map[string]*openapi.Schema{
			"id":           integer(),
			"name":         text(),
			"url":          text(),
			"branch":       text(),
			"credentialId": integer(),
		}), "the repository the stack is deployed from"),
	})
}

// gitStackVariables is the variables Dockhand keeps for a git stack as they are sent with one being made or changed.
func gitStackVariables() *openapi.Schema {
	return said(listOf(record(map[string]*openapi.Schema{
		"key":      text(),
		"value":    said(text(), "the value; *** for a secret keeps the one it has"),
		"isSecret": flag(),
	})), "the variables Dockhand keeps for the stack, whole: the ones left out are removed, and an empty list removes them all")
}

// gitStackSettings is what making a git stack and changing one both take, beyond the fields the document declares.
func gitStackSettings() map[string]*openapi.Schema {
	return map[string]*openapi.Schema{
		"branch":             said(text(), "the branch this stack follows instead of the repository's own"),
		"composePath":        said(text(), "the compose file's path in the repository; compose.yaml unless said"),
		"envFilePath":        said(text(), "one more .env file in the repository to fill the compose file in from"),
		"autoUpdate":         flag(),
		"autoUpdateSchedule": said(text(), "a word for the schedule: the cron beside it is what the schedule goes by"),
		"autoUpdateCron":     text(),
		"contextDir":         said(text(), "the folder of the repository that is copied beside the compose file"),
		"buildOnDeploy":      flag(),
		"noBuildCache":       flag(),
		"repullImages":       flag(),
		"forceRedeploy":      flag(),
		"envVars":            gitStackVariables(),
		"deployNow":          said(flag(), "deploy it at once, and answer the stack with how that went as deployResult"),
	}
}

// gitAnswers gives the git calls the answers and the bodies a server takes and sends, where the document declares a handful of fields or none.
type gitAnswers struct{}

func (gitAnswers) Name() string    { return Service + "-git-answers" }
func (gitAnswers) Service() string { return Service }

func (gitAnswers) Bug() string {
	return "a git repository is declared with five fields and a 1.0.51 server sends thirteen more, and in the list the name and kind of its credential as well; trying a repository or a git stack also answers the branch and its newest commit; POST /api/git/branches declares each branch as an object of nothing, and answers its name and commit; asking a repository whether it is behind also answers the two commits, and fetching or deploying it what was fetched and what compose printed; POST /api/git/preview-env and POST /api/git/stacks/{id}/env-files declare their variables as objects of nothing, which are texts by name; the five calls that list, make, read, change and remove a git stack declare no answer at all; making and changing a git stack declare six and four fields of a body the server reads twenty-two and seventeen of; fetching a git stack answers what changed, and deploying one what compose printed, where the document declares success and an error. Deploying one also answers resolvedSecrets, the values of the stack's secrets, which is left undeclared on purpose so that no client holds them"
}

//nolint:gocyclo // one check and one fix for each of the calls the bug names
func (gitAnswers) Apply(spec *openapi.Spec) error {
	// what each answers that the document leaves out
	added := map[string]map[string]*openapi.Schema{
		"GET /api/git/repositories/{id}/sync": {
			"currentCommit": said(text(), "the commit the repository's own copy is at; none for one never fetched"),
			"latestCommit":  said(text(), "the newest commit on the branch; unknown for a copy never fetched"),
		},
		"POST /api/git/repositories/{id}/sync": {
			"commit":         text(),
			"composeContent": said(text(), "the compose file at that commit"),
			"updated":        said(flag(), "whether the commit is a new one"),
		},
		"POST /api/git/repositories/{id}/deploy": {
			"output":   text(),
			"command":  said(text(), "the compose command that was run"),
			"exitCode": integer(),
		},
		"POST /api/git/stacks/{id}/sync": {
			"commit":          said(text(), "the commit fetched, shortened"),
			"newCommitFull":   text(),
			"updated":         said(flag(), "whether anything differs from what was last fetched"),
			"changedFiles":    said(listOf(text()), "the files that differ; one line in brackets for a first fetch"),
			"composeContent":  said(text(), "the compose file at that commit"),
			"composeDir":      said(text(), "where Dockhand keeps its copy of the repository"),
			"composeFileName": text(),
			"newFiles":        said(byName(text()), "a hash of each file at that commit, by its path"),
			"deletionPlan": said(record(map[string]*openapi.Schema{
				"toDelete": said(listOf(record(map[string]*openapi.Schema{"path": text(), "hash": text()})), "the files the next deploy removes from the stack's folder, for having gone from the repository"),
				"skipped":  said(listOf(&openapi.Schema{Type: openapi.TypeObject}), "the files it would leave though they are gone from the repository"),
			}), "what the next deploy would take out of the stack's folder"),
			"previousManifest": said(record(map[string]*openapi.Schema{"commit": text(), "files": byName(text())}), "what was fetched the time before"),
		},
		"POST /api/git/stacks/{id}/deploy": {
			"success":  flag(),
			"output":   said(text(), "what compose printed"),
			"error":    text(),
			"command":  said(text(), "the compose command that was run"),
			"exitCode": integer(),
		},
		"GET /api/git/stacks/{id}/webhook":  {"output": said(text(), "what compose printed, or that nothing had changed and nothing was deployed")},
		"POST /api/git/stacks/{id}/webhook": {"output": said(text(), "what compose printed, or that nothing had changed and nothing was deployed")},
	}
	for _, repository := range []string{"GET /api/git/repositories []", "POST /api/git/repositories", "GET /api/git/repositories/{id}", "PUT /api/git/repositories/{id}"} {
		added[repository] = gitRepositoryLeftovers()
	}
	maps.Copy(added["GET /api/git/repositories []"], map[string]*openapi.Schema{
		"credentialName":     said(text(), "the name of the credential it is fetched with; null for none"),
		"credentialAuthType": said(text(), "that credential's kind: none, password or ssh"),
	})
	// trying a repository, saved or not, and a git stack
	for _, tried := range []string{"POST /api/git/repositories/test", "POST /api/git/repositories/{id}/test", "POST /api/git/stacks/{id}/test"} {
		added[tried] = map[string]*openapi.Schema{
			"branch":     said(text(), "the branch that was looked for"),
			"lastCommit": said(text(), "the newest commit on it, shortened"),
		}
	}
	if err := pandorest.AddProperties(spec, added); err != nil {
		return err
	}

	// a branch, and the variables read out of a repository
	if err := pandorest.AddShapes(spec, map[string]*openapi.Schema{
		"POST /api/git/branches branches[]":        record(map[string]*openapi.Schema{"name": text(), "sha": said(text(), "its newest commit, shortened")}),
		"POST /api/git/preview-env vars":           said(byName(text()), "each variable's value, by its name"),
		"POST /api/git/preview-env sources":        said(byName(text()), "which file each variable came from, by its name: .env for the one beside the compose file, envFile for the one named"),
		"POST /api/git/stacks/{id}/env-files vars": said(byName(text()), "each variable's value, by its name"),
	}); err != nil {
		return err
	}

	// a git stack, wherever one is answered
	if err := pandorest.AddAnswers(spec, map[string]pandorest.Answer{
		"GET /api/git/stacks":         pandorest.Shape(listOf(gitStack())),
		"POST /api/git/stacks":        pandorest.Shape(gitStack()),
		"GET /api/git/stacks/{id}":    pandorest.Shape(gitStack()),
		"PUT /api/git/stacks/{id}":    pandorest.Shape(gitStack()),
		"DELETE /api/git/stacks/{id}": pandorest.Shape(record(map[string]*openapi.Schema{"success": flag()})),
	}); err != nil {
		return err
	}

	// what making and changing a git stack take
	making, err := jsonBody(spec, http.MethodPost, "/api/git/stacks")
	if err != nil {
		return err
	}
	changing, err := jsonBody(spec, http.MethodPut, "/api/git/stacks/{id}")
	if err != nil {
		return err
	}
	if making.Properties["repositoryId"] == nil || making.Properties["composePath"] != nil || changing.Properties["stackName"] == nil || changing.Properties["composePath"] != nil {
		return errors.New("making and changing a git stack no longer declare a body without the compose file's path")
	}
	making.Properties = withFields(making.Properties, gitStackSettings())
	making.Properties["url"] = said(text(), "in place of repositoryId: the address of a repository to save with the stack")
	making.Properties["credentialId"] = said(integer(), "with url: the credential to fetch it with")
	making.Properties["repoName"] = said(text(), "with url: what to call the repository; the stack's name unless said")
	changing.Properties = withFields(changing.Properties, gitStackSettings())

	return nil
}
