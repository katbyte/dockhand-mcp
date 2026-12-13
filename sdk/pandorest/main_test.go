package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/katbyte/pandorest"
	"github.com/katbyte/pandorest/generator"
)

// repoRoot is where the service's paths resolve from.
const repoRoot = "../.."

// runCmd runs one of the generator's commands as make does, and returns what it reported and what it logged.
func runCmd(t *testing.T, args ...string) (stdout, logged string, err error) {
	t.Helper()

	var out, log bytes.Buffer
	err = pandorest.Run(config(), args, &out, &log)

	return out.String(), log.String(), err
}

// documented fails a test that reads the API document when it is not on disk, saying how to get it: it is fetched, not kept in the repository.
func documented(t *testing.T) {
	t.Helper()

	for i, services := 0, config().Services; i < len(services); i++ {
		listed := &services[i]
		if _, err := listed.In(repoRoot).Resolve(); err != nil {
			t.Fatalf("%v: the API document is fetched, not kept in the repository; run api-defs/get.sh, or make test, which runs it first", err)
		}
	}
}

// The checked-in definitions match the fetched document and the generated package has every method: make apicheck, as a test.
func TestCheckRepository(t *testing.T) {
	t.Parallel()
	documented(t)

	stdout, _, err := runCmd(t, "check", "-root", repoRoot, "-quiet")
	if err != nil {
		t.Fatal(err)
	}
	for _, svc := range config().Services {
		if !strings.Contains(stdout, svc.Name+": ") || !strings.Contains(stdout, "every one has a method in "+filepath.Join(repoRoot, svc.Output)) {
			t.Errorf("check output lacks %s:\n%s", svc.Name, stdout)
		}
	}
	stdout, _, err = runCmd(t, "diff", "-root", repoRoot, "-quiet", "-exit-code")
	if err != nil || strings.Count(stdout, ": no changes") != len(config().Services) {
		t.Errorf("diff against the document = %v:\n%s", err, stdout)
	}
}

// import then generate in a scratch copy of the repository reproduces the checked-in definitions and package byte for byte: make gencheck, as a test.
func TestImportGenerateReproduces(t *testing.T) {
	t.Parallel()
	documented(t)

	root := t.TempDir()
	for i, services := 0, config().Services; i < len(services); i++ {
		listed := &services[i]
		svc, err := listed.In(repoRoot).Resolve()
		if err != nil {
			t.Fatal(err)
		}
		// the document, and what the live suite heard the server answer, which types the answers the document leaves untyped
		for _, file := range []string{svc.Spec, svc.AnswersPath(svc.Version)} {
			src, err := os.ReadFile(svc.Path(file))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(filepath.Join(root, file)), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, file), src, 0o600); err != nil { //nolint:gosec // the service's own paths under the test's temp dir
				t.Fatal(err)
			}
		}
	}

	if _, logged, err := runCmd(t, "import", "-root", root); err != nil {
		t.Fatal(err)
	} else if !strings.Contains(logged, "applied workaround dockhand-undeclared-responses") {
		t.Errorf("import did not log its workarounds:\n%s", logged)
	}
	if _, _, err := runCmd(t, "generate", "-root", root); err != nil {
		t.Fatal(err)
	}

	var definitions string
	for i, services := 0, config().Services; i < len(services); i++ {
		listed := &services[i]
		svc, err := listed.In(repoRoot).Resolve()
		if err != nil {
			t.Fatal(err)
		}
		definitions = svc.Definitions
		for _, dir := range []string{svc.Definitions, svc.Output} {
			// (hand-written files beside the generated code are not regenerated)
			want := listFiles(t, filepath.Join(repoRoot, dir), dir == svc.Output)
			got := listFiles(t, filepath.Join(root, dir), false)
			if len(got) != len(want) {
				t.Errorf("%s: %d files regenerated, %d checked in", dir, len(got), len(want))
			}
			for name, content := range want {
				if got[name] != content {
					t.Errorf("%s/%s differs from a fresh generation; run make generate", dir, name)
				}
			}
		}
	}

	// the diff between two copies of the same definitions is empty
	stdout, _, err := runCmd(t, "diff", "-old", filepath.Join(repoRoot, definitions), "-new", filepath.Join(root, definitions), "-exit-code")
	if err != nil || !strings.Contains(stdout, "no changes") {
		t.Errorf("diff -old -new = %v:\n%s", err, stdout)
	}
	// and one with a group gone says what went, and that a caller would break
	if err := os.Remove(filepath.Join(root, definitions, "Changelog.json")); err != nil {
		t.Fatal(err)
	}
	stdout, _, err = runCmd(t, "diff", "-old", filepath.Join(repoRoot, definitions), "-new", filepath.Join(root, definitions), "-exit-code")
	if !errors.Is(err, pandorest.ErrChanges) || !strings.Contains(stdout, "- operation GetChangelog (GET /api/changelog) [breaking]") {
		t.Errorf("diff with a group gone = %v:\n%s", err, stdout)
	}
}

// listFiles reads a directory's files; generatedOnly skips the hand-written ones that live beside generated code.
func listFiles(t *testing.T, dir string, generatedOnly bool) map[string]string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name())) //nolint:gosec // a directory under test
		if err != nil {
			t.Fatal(err)
		}
		if generatedOnly && !generator.Generated(b) {
			continue
		}
		out[e.Name()] = string(b)
	}

	return out
}
