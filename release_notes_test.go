package tagpr

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-github/v93/github"
)

const (
	testOlderSection = "## [v0.1.0](https://example.com) - 2026-01-01\n\n- An old feature\n"
	testNotes        = notesBegin + "\n## Upgrade notes\n\n- Read this\n" + notesEnd + "\n"
)

// newReleaseNotesTagpr prepares a release pull request branch as an earlier run left it.
func newReleaseNotesTagpr(t *testing.T, r *testRepo, changelog string) (*tagpr, *releasePRRequests, string) {
	t.Helper()
	tp, requests := newReleasePRTagpr(t, r)
	requests.existing = true
	requests.mergeWithGit = true
	if err := tp.cfg.set(configChangelog, "true"); err != nil {
		t.Fatal(err)
	}
	r.git("config", "-f", ".tagpr", "--unset", configTemplateText)
	r.git("add", ".tagpr")
	r.git("commit", "-m", "enable changelog")
	if changelog != "" {
		r.commit("CHANGELOG.md", changelog, "add changelog")
	}
	r.git("push", "origin", "main")
	var err error
	if tp.cfg, err = newConfig("git"); err != nil {
		t.Fatal(err)
	}
	r.git("checkout", "-B", "tagpr-from-v0.1.0", "main")
	r.commit("version.go", "package test\nconst Version = \"0.2.0\"\n", "[tagpr] prepare for the next release")
	before, after := "# Changelog\n\n", ""
	if changelog != "" {
		before, after, _ = strings.Cut(changelog, "## ")
		after = "\n## " + after
	}
	generated := before + "## [v0.2.0](https://example.com) - 2026-01-02\n\n- A feature\n- Another feature\n" + after
	r.commit("CHANGELOG.md", generated, "[tagpr] update CHANGELOG.md")
	return tp, requests, generated
}

func (r *testRepo) write(fname, content string) {
	r.t.Helper()
	if err := os.WriteFile(filepath.Join(r.dir, fname), []byte(content), 0644); err != nil {
		r.t.Fatal(err)
	}
	r.git("add", fname)
}

// publishAndAdvance pushes the release pull request branch, and a feature to main.
func (r *testRepo) publishAndAdvance(feature string) {
	r.t.Helper()
	r.git("push", "--force", "origin", "tagpr-from-v0.1.0")
	r.git("fetch", "origin")
	r.git("checkout", "main")
	r.commit(feature, "feature\n", "add "+feature)
	r.git("push", "origin", "main")
}

func releasePRFileAt(r *testRepo, requests *releasePRRequests, path string) string {
	return r.git("show", requests.changelogSHA+":"+path)
}

func TestRunKeepsReleaseNotes(t *testing.T) {
	for name, changelog := range map[string]string{
		"existing changelog": "# Changelog\n\n" + testOlderSection,
		"new changelog":      "",
	} {
		t.Run(name, func(t *testing.T) {
			r := newTestRepo(t, "package test\nconst Version = \"0.1.0\"\n")
			tp, requests, generated := newReleaseNotesTagpr(t, r, changelog)
			// One commit writes the notes, edits another section and changes another file
			edited := strings.Replace(generated, "\n\n- A feature", "\n\n"+testNotes+"\n- A feature", 1)
			edited = strings.Replace(edited, "An old feature", "A corrected old feature", 1)
			r.write("CHANGELOG.md", edited)
			r.commit("MANUAL.md", "manual\n", "write notes")
			r.publishAndAdvance("FIRST.md")

			if err := tp.Run(context.Background()); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(requests.stderrAtPR, "::warning") {
				t.Errorf("unexpected warning: %s", requests.stderrAtPR)
			}
			got := releasePRFileAt(r, requests, "CHANGELOG.md") + "\n"
			if !strings.Contains(got, "\n\n"+testNotes+"\n- A feature\n") {
				t.Errorf("changelog lost the notes: %s", got)
			}
			for _, heading := range []string{"# Changelog\n", "## [v0.2.0]", "## Upgrade notes"} {
				if strings.Count("\n"+got, "\n"+heading) != 1 {
					t.Errorf("changelog must have %q once: %s", heading, got)
				}
			}
			if strings.Contains(got, "Another feature") {
				t.Errorf("changelog keeps the generated list of the earlier run: %s", got)
			}
			if changelog != "" && !strings.Contains(got, "## [v0.1.0](https://example.com) - 2026-01-01\n\n- A corrected old feature\n") {
				t.Errorf("changelog lost an edit outside the section: %s", got)
			}
			if got := releasePRFileAt(r, requests, "MANUAL.md"); got != "manual" {
				t.Errorf("manual file = %q", got)
			}
			body := pullRequestField(t, requests, "body")
			if !strings.Contains(body, "---\n## Upgrade notes\n\n- Read this\n\n## What's Changed") {
				t.Errorf("PR body = %s", body)
			}
			if !strings.Contains(body, "/Songmu/tagpr/edit/tagpr-from-v0.1.0/CHANGELOG.md)") {
				t.Errorf("PR body does not link to the changelog: %s", body)
			}

			// The next run starts from what this one published
			r.git("reset", "--hard")
			r.git("fetch", "origin")
			r.git("checkout", "--force", "-B", "tagpr-from-v0.1.0", "origin/tagpr-from-v0.1.0")
			r.commit("CHANGELOG.md", strings.Replace(got, "Read this", "Read this first", 1), "edit notes")
			r.git("branch", "-D", "tagpr-temp")
			r.publishAndAdvance("SECOND.md")
			if changelog != "" {
				// The heading of the latest release differs from the one the manual commits are based on
				r.commit("CHANGELOG.md", strings.Replace(changelog, "2026-01-01", "2026-01-02", 1), "correct the date")
				r.git("push", "origin", "main")
			}
			if err := tp.Run(context.Background()); err != nil {
				t.Fatal(err)
			}
			got = releasePRFileAt(r, requests, "CHANGELOG.md")
			if strings.Count(got, "Read this") != 1 || !strings.Contains(got, "- Read this first\n") {
				t.Errorf("edited notes = %s", got)
			}
			if strings.Contains(requests.stderrAtPR, "::warning") {
				t.Errorf("unexpected warning in the second run: %s", requests.stderrAtPR)
			}
			if changelog != "" && (strings.Count(got, "## [v0.1.0]") != 1 ||
				!strings.Contains(got, "## [v0.1.0](https://example.com) - 2026-01-02\n\n- A corrected old feature")) {
				t.Errorf("older section = %s", got)
			}
			if got := releasePRFileAt(r, requests, "MANUAL.md"); got != "manual" {
				t.Errorf("manual file after the second run = %q", got)
			}
		})
	}
}

func TestRunKeepsSectionsOfCommand(t *testing.T) {
	r := newTestRepo(t, "package test\nconst Version = \"0.1.0\"\n")
	tp, requests, generated := newReleaseNotesTagpr(t, r, "# Changelog\n\n"+testOlderSection)
	if err := tp.cfg.set(configCommand, `printf '# Changelog\n\n## Highlights\n\n- By a command\n\n' > new.md; sed 1,2d CHANGELOG.md >> new.md; mv new.md CHANGELOG.md`); err != nil {
		t.Fatal(err)
	}
	r.commit(".tagpr", readReleasePRFile(t, ".tagpr"), "configure a command")
	if err := tp.cfg.Reload(); err != nil {
		t.Fatal(err)
	}
	r.commit("CHANGELOG.md", strings.Replace(generated, "\n\n- A feature", "\n\n"+testNotes+"\n- A feature", 1), "write notes")
	r.publishAndAdvance("FIRST.md")
	if err := tp.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	got := releasePRFileAt(r, requests, "CHANGELOG.md")
	if strings.Count(got, "## Highlights\n\n- By a command\n") != 1 || strings.Count(got, testNotes) != 1 ||
		strings.Count(got, "## [v0.2.0]") != 1 || strings.Count(got, "## [v0.1.0]") != 1 {
		t.Errorf("changelog = %s", got)
	}
}

func TestRunMovesReleaseNotesToNewChangelogFile(t *testing.T) {
	r := newTestRepo(t, "package test\nconst Version = \"0.1.0\"\n")
	changelog := "# Changelog\n\n" + testOlderSection
	tp, requests, generated := newReleaseNotesTagpr(t, r, changelog)
	r.commit("CHANGELOG.md", strings.Replace(generated, "\n\n- A feature", "\n\n"+testNotes+"\n- A feature", 1), "write notes")
	r.git("config", "-f", ".tagpr", configChangelogFile, "NEWS.md")
	r.commit("NEWS.md", "# News\n", "start another changelog")
	r.git("commit", "-am", "use another changelog")
	r.publishAndAdvance("FIRST.md")
	if err := tp.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := releasePRFileAt(r, requests, "CHANGELOG.md"); got != strings.TrimSpace(changelog) {
		t.Errorf("former changelog = %s", got)
	}
	if got := releasePRFileAt(r, requests, "NEWS.md"); !strings.Contains(got, testNotes) {
		t.Errorf("new changelog = %s", got)
	}
}

func TestRunWarnsOfEditsOutsideReleaseNotes(t *testing.T) {
	r := newTestRepo(t, "package test\nconst Version = \"0.1.0\"\n")
	tp, requests, generated := newReleaseNotesTagpr(t, r, "# Changelog\n\n"+testOlderSection)
	r.commit("CHANGELOG.md", strings.Replace(generated, "- A feature", "- A reworded feature", 1), "reword the list")
	r.publishAndAdvance("FIRST.md")
	if err := tp.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if strings.Count(requests.stderrAtPR, "::warning ") != 1 ||
		!strings.Contains(requests.stderrAtPR, "::warning title=changelog edit not kept::") {
		t.Errorf("stderr = %q, want one warning of the lost edit", requests.stderrAtPR)
	}
	if got := releasePRFileAt(r, requests, "CHANGELOG.md"); strings.Contains(got, "reworded") || strings.Contains(got, notesBegin) {
		t.Errorf("changelog = %s", got)
	}
}

func TestRunRejectsInvalidReleaseNotes(t *testing.T) {
	r := newTestRepo(t, "package test\nconst Version = \"0.1.0\"\n")
	tp, requests, generated := newReleaseNotesTagpr(t, r, "# Changelog\n\n"+testOlderSection)
	r.commit("CHANGELOG.md", strings.Replace(generated, "- A feature", notesBegin+"\n- A feature", 1), "write notes")
	r.publishAndAdvance("FIRST.md")
	if err := tp.Run(context.Background()); !errors.Is(err, errInvalidNotes) {
		t.Fatalf("Run error = %v, want errInvalidNotes", err)
	}
	if requests.pullMethod != "" || strings.Contains(strings.Join(requests.refPaths, " "), "tagpr-from-") {
		t.Error("the release pull request was updated, which loses the notes")
	}
}

func TestCompleteReleasePutsNotesFirst(t *testing.T) {
	generated := "<!-- generated -->\n\n## What's Changed\n* A feature"
	section := func(notes string) string {
		return "# Changelog\n\n## [v0.1.1](https://example.com) - 2026-01-02\n\n" + notes + "\n- A feature\n\n"
	}
	released := "## [v0.1.0](https://example.com) - 2026-01-01\n\n" + strings.Replace(testNotes, "Read this", "Old notes", 1)
	for name, tt := range map[string]struct {
		changelog, want string
		warning         bool
	}{
		"notes":            {changelog: section(testNotes) + released, want: "## Upgrade notes\n\n- Read this\n\n" + generated},
		"released again":   {changelog: "# Changelog\n\n" + strings.Replace(released, "Old notes", "New notes", 1) + "\n" + released, want: "## Upgrade notes\n\n- New notes\n\n" + generated},
		"no notes":         {changelog: section("") + released, want: generated},
		"no new section":   {changelog: "# Changelog\n\n" + released, want: generated},
		"unclosed markers": {changelog: section(notesBegin+"\nlost") + "## [v0.1.0](https://example.com) - 2026-01-01\n", want: generated, warning: true},
	} {
		t.Run(name, func(t *testing.T) {
			r := newTestRepo(t, "")
			r.commit("CHANGELOG.md", "# Changelog\n\n"+released, "released")
			baseSHA := r.git("rev-parse", "HEAD")
			r.write("CHANGELOG.md", tt.changelog)
			r.commit("other", "x", "release")
			targetSHA := r.git("rev-parse", "HEAD")
			r.git("tag", "v0.1.1", targetSHA)
			r.git("push", "origin", "refs/tags/v0.1.1:refs/tags/v0.1.1")
			// Only what was merged counts
			r.write("CHANGELOG.md", "# Changelog\n")

			var body string
			mux := http.NewServeMux()
			mux.HandleFunc("/repos/Songmu/tagpr/releases/generate-notes", func(w http.ResponseWriter, _ *http.Request) {
				json.NewEncoder(w).Encode(map[string]string{"name": "v0.1.1", "body": generated})
			})
			mux.HandleFunc("/repos/Songmu/tagpr/releases", func(w http.ResponseWriter, req *http.Request) {
				if req.Method == http.MethodGet {
					io.WriteString(w, "[]")
					return
				}
				var release github.CreateReleaseRequest
				if err := json.NewDecoder(req.Body).Decode(&release); err != nil {
					t.Error(err)
				}
				body = *release.Body
				w.WriteHeader(http.StatusCreated)
				io.WriteString(w, "{}")
			})
			srv := httptest.NewServer(mux)
			t.Cleanup(srv.Close)
			cli, err := github.NewClient(github.WithURLs(new(srv.URL+"/"), nil))
			if err != nil {
				t.Fatal(err)
			}
			var stderr strings.Builder
			cfg := newTestConfig("-")
			cfg.release = new("true")
			tp := &tagpr{
				c:  &commander{gitPath: "git", dir: r.dir, outStream: io.Discard, errStream: &stderr},
				gh: cli, cfg: cfg, owner: "Songmu", repo: "tagpr",
			}
			plan := releasePlan{
				Tag: "v0.1.1", CommitSHA: targetSHA, ReleaseNotesBoundarySHA: baseSHA,
				PullRequestNumber: 1, BaseTag: "v0.1.0",
			}
			if err := tp.completeRelease(context.Background(), plan, &github.PullRequest{Number: new(1)}, true); err != nil {
				t.Fatal(err)
			}
			if body != tt.want {
				t.Errorf("release body = %q, want %q", body, tt.want)
			}
			if got := strings.Contains(stderr.String(), "::warning title=release notes left out::"); got != tt.warning {
				t.Errorf("warning = %t, want %t: %s", got, tt.warning, stderr.String())
			}
		})
	}
}
