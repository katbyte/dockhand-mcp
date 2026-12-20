//go:build acceptance

package dockhand_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/katbyte/dockhand-mcp/sdk/dockhand"
	"github.com/katbyte/pandorest/client"
)

// The general settings are saved a key at a time and read back: what the server takes as given, what it changes or passes over without a word, a
// schedule it cannot read and a time zone it does not know, both of which it saves; and the settings for newer versions, which it replaces whole.
// Each is put back as it was.
func TestSettingsSavedMangledAndPutBack(t *testing.T) {
	c := dock(t)
	ctx := t.Context()

	before, err := c.GetSettingsGeneral(ctx)
	if err != nil {
		t.Fatal(err)
	}
	was := before.Answer
	if was.EventRetentionDays == 0 || was.EventCleanupCron == "" || was.DefaultTimezone == "" || was.LogMaxLines == 0 || len(was.StackLogOperations) == 0 {
		t.Fatalf("the general settings as they are = %+v", was)
	}
	// put back whatever happens: each key this test touches, as it was
	back := dockhand.PostSettingsGeneralRequest{EventRetentionDays: new(was.EventRetentionDays), ScanRetentionGraceDays: new(was.ScanRetentionGraceDays), ScanRetentionKeep: new(was.ScanRetentionKeep), ExternalStackPaths: slices.Clone(was.ExternalStackPaths), PrimaryStackLocation: new(was.PrimaryStackLocation), LogMaxLines: new(was.LogMaxLines), DownloadFormat: new(was.DownloadFormat), StackLogOperations: slices.Clone(was.StackLogOperations), EventCleanupCron: new(was.EventCleanupCron), DefaultTimezone: new(was.DefaultTimezone)}
	if was.ExternalStackPaths == nil {
		back.ExternalStackPaths = []string{}
	}
	t.Cleanup(func() { _, _ = c.PostSettingsGeneral(noCancel(t), back) })
	read := func() *dockhand.GetSettingsGeneralAnswer {
		now, failed := c.GetSettingsGeneral(ctx)
		if failed != nil {
			t.Fatal(failed)
		}

		return now.Answer
	}

	// taken as given: only the keys sent change, a number that is 0 and a text that is empty among them, and the answer is every setting
	saved, err := c.PostSettingsGeneral(ctx, dockhand.PostSettingsGeneralRequest{EventRetentionDays: new(was.EventRetentionDays + 1), ScanRetentionGraceDays: new(0), ExternalStackPaths: []string{"/srv/one", "/srv/two"}, PrimaryStackLocation: new("/srv/stacks")})
	if err != nil || saved.Answer.EventRetentionDays != was.EventRetentionDays+1 || saved.Answer.ScanRetentionGraceDays != 0 || !slices.Equal(saved.Answer.ExternalStackPaths, []string{"/srv/one", "/srv/two"}) || saved.Answer.PrimaryStackLocation != "/srv/stacks" || saved.Answer.EventCleanupCron != was.EventCleanupCron || saved.Answer.DefaultTimezone != was.DefaultTimezone {
		t.Fatalf("settings saved = %+v, %v", saved.Answer, err)
	}
	if now := read(); now.EventRetentionDays != was.EventRetentionDays+1 || now.ScanRetentionGraceDays != 0 || len(now.ExternalStackPaths) != 2 || now.PrimaryStackLocation != "/srv/stacks" || now.LogMaxLines != was.LogMaxLines {
		t.Errorf("the settings read back = %+v", now)
	}
	// the paths are sent as the list they are, and the place is forgotten by an empty text
	if listed, err := c.PostSettingsGeneral(ctx, dockhand.PostSettingsGeneralRequest{ExternalStackPaths: []string{"/srv/three"}}); err != nil || !slices.Equal(listed.Answer.ExternalStackPaths, []string{"/srv/three"}) {
		t.Errorf("the paths saved = %+v, %v", listed.Answer.ExternalStackPaths, err)
	}
	if forgot, err := c.PostSettingsGeneral(ctx, dockhand.PostSettingsGeneralRequest{PrimaryStackLocation: new(""), ExternalStackPaths: []string{}}); err != nil || forgot.Answer.PrimaryStackLocation != "" || len(forgot.Answer.ExternalStackPaths) != 0 {
		t.Errorf("a place and the paths forgotten = %q and %v, %v", forgot.Answer.PrimaryStackLocation, forgot.Answer.ExternalStackPaths, err)
	}

	// changed or passed over without a word, each answered 200: a number too small raised, one too big brought down, a word it does not know left,
	// and the entries of a list it does not know dropped
	for what, tc := range map[string]struct {
		sent dockhand.PostSettingsGeneralRequest
		ok   func(now *dockhand.GetSettingsGeneralAnswer) bool
	}{
		"a number too small":      {dockhand.PostSettingsGeneralRequest{ScanRetentionKeep: new(0)}, func(now *dockhand.GetSettingsGeneralAnswer) bool { return now.ScanRetentionKeep == 1 }},
		"a number too big":        {dockhand.PostSettingsGeneralRequest{LogMaxLines: new(5000)}, func(now *dockhand.GetSettingsGeneralAnswer) bool { return now.LogMaxLines == 2000 }},
		"a word it does not know": {dockhand.PostSettingsGeneralRequest{DownloadFormat: new("no-such-format")}, func(now *dockhand.GetSettingsGeneralAnswer) bool { return now.DownloadFormat == was.DownloadFormat }},
		"a list with an unknown entry": {dockhand.PostSettingsGeneralRequest{StackLogOperations: []string{"deploy", "no-such-operation"}}, func(now *dockhand.GetSettingsGeneralAnswer) bool {
			return slices.Equal(now.StackLogOperations, []string{"deploy"})
		}},
	} {
		if _, err := c.PostSettingsGeneral(ctx, tc.sent); err != nil {
			t.Errorf("%s was refused, and Dockhand refuses nothing here: %v", what, err)

			continue
		}
		if now := read(); !tc.ok(now) {
			t.Errorf("%s left scanRetentionKeep %d, logMaxLines %d, downloadFormat %q, stackLogOperations %v", what, now.ScanRetentionKeep, now.LogMaxLines, now.DownloadFormat, now.StackLogOperations)
		}
	}

	// a schedule it cannot read is saved as it is
	if _, err := c.PostSettingsGeneral(ctx, dockhand.PostSettingsGeneralRequest{EventCleanupCron: new("not a cron")}); err != nil || read().EventCleanupCron != "not a cron" {
		t.Errorf("a schedule that is none = %q, %v: Dockhand saves it", read().EventCleanupCron, err)
	}
	if _, err := c.PostSettingsGeneral(ctx, dockhand.PostSettingsGeneralRequest{EventCleanupCron: new(was.EventCleanupCron)}); err != nil || read().EventCleanupCron != was.EventCleanupCron {
		t.Fatalf("the schedule put back = %q, %v", read().EventCleanupCron, err)
	}
	// a time zone it does not know is answered as a failure and saved all the same
	if _, err := c.PostSettingsGeneral(ctx, dockhand.PostSettingsGeneralRequest{DefaultTimezone: new("Nowhere/Atall")}); client.StatusCode(err) != http.StatusInternalServerError || !strings.Contains(err.Error(), "Failed to save general settings") {
		t.Errorf("a time zone there is none of = %v, want a 500 that says the save failed", err)
	}
	if now := read(); now.DefaultTimezone != "Nowhere/Atall" {
		t.Errorf("the time zone after a save that was said to fail = %q: Dockhand saves it all the same. If it no longer does, the tools need not put it back", now.DefaultTimezone)
	}

	// put back, and read back as it was
	if _, err := c.PostSettingsGeneral(ctx, back); err != nil {
		t.Fatal(err)
	}
	if now := read(); now.EventRetentionDays != was.EventRetentionDays || now.ScanRetentionGraceDays != was.ScanRetentionGraceDays || now.ScanRetentionKeep != was.ScanRetentionKeep || !slices.Equal(now.ExternalStackPaths, was.ExternalStackPaths) || now.PrimaryStackLocation != was.PrimaryStackLocation || now.LogMaxLines != was.LogMaxLines || now.DownloadFormat != was.DownloadFormat || !slices.Equal(now.StackLogOperations, was.StackLogOperations) || now.EventCleanupCron != was.EventCleanupCron || now.DefaultTimezone != was.DefaultTimezone {
		t.Errorf("the settings put back = %+v, want them as they were: %+v", now, was)
	}
}

// The settings for newer versions are read and saved: every one is set by each save, one left out going to what it is by default, and a step it does
// not know made the biggest.
func TestNewerVersionSettingsAreReplacedWhole(t *testing.T) {
	c := dock(t)
	ctx := t.Context()

	before, err := c.GetSettingsSemver(ctx)
	if err != nil {
		t.Fatal(err)
	}
	was := before.Answer
	t.Cleanup(func() {
		_, _ = c.PostSettingsSemver(noCancel(t), dockhand.PostSettingsSemverRequest{Enabled: new(was.Enabled), MaxBump: was.MaxBump, MatchFlavor: new(was.MatchFlavor), IncludePrerelease: new(was.IncludePrerelease)})
	})
	save := func(request dockhand.PostSettingsSemverRequest) *dockhand.GetSettingsSemverAnswer {
		if answered, err := c.PostSettingsSemver(ctx, request); err != nil || !answered.Answer.Success {
			t.Fatalf("saving %+v = %+v, %v", request, answered.Answer, err)
		}
		now, err := c.GetSettingsSemver(ctx)
		if err != nil {
			t.Fatal(err)
		}

		return now.Answer
	}

	// all four as given, each step it knows
	for _, step := range []string{"minor", "patch", "major"} {
		if now := save(dockhand.PostSettingsSemverRequest{Enabled: new(true), MaxBump: step, MatchFlavor: new(false), IncludePrerelease: new(true)}); !now.Enabled || now.MaxBump != step || now.MatchFlavor || !now.IncludePrerelease {
			t.Errorf("newer versions looked for a %s step at most = %+v", step, now)
		}
	}
	// a step it does not know is made the biggest, and the save is answered as a success
	if now := save(dockhand.PostSettingsSemverRequest{Enabled: new(true), MaxBump: "no-such-step", MatchFlavor: new(false), IncludePrerelease: new(true)}); now.MaxBump != "major" {
		t.Errorf("a step there is none of = %+v, want it made major", now)
	}
	// one alone: the rest go to what they are by default, which switches the looking off
	if now := save(dockhand.PostSettingsSemverRequest{MaxBump: "minor"}); now.Enabled || now.MaxBump != "minor" || !now.MatchFlavor || now.IncludePrerelease {
		t.Errorf("one setting saved alone = %+v, want the others at their defaults: off, flavours matched, no pre-releases", now)
	}

	if now := save(dockhand.PostSettingsSemverRequest{Enabled: new(was.Enabled), MaxBump: was.MaxBump, MatchFlavor: new(was.MatchFlavor), IncludePrerelease: new(was.IncludePrerelease)}); now.Enabled != was.Enabled || now.MaxBump != was.MaxBump || now.MatchFlavor != was.MatchFlavor || now.IncludePrerelease != was.IncludePrerelease {
		t.Errorf("the settings for newer versions put back = %+v, want %+v", now, was)
	}
}
