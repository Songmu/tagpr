package tagpr

import (
	"bytes"
	"context"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/google/go-github/v93/github"
)

// fileAt returns the content of a file committed in rev, or an empty string if rev does not have it.
func (tp *tagpr) fileAt(rev, file string) (string, error) {
	var content bytes.Buffer
	c := *tp.c
	c.outStream = &content
	found, _, err := c.Git("--literal-pathspecs", "ls-tree", "--full-tree", "--name-only", rev, "--", file)
	if err != nil || found == "" {
		return "", err
	}
	content.Reset()
	if _, _, err := c.Git("show", rev+":"+file); err != nil {
		return "", err
	}
	return content.String(), nil
}

// splitPendingSection splits a changelog around the topmost section, which is the one of the release
// being prepared unless base, the changelog without it, already starts with it.
func splitPendingSection(changelog, base string) (before, section, after string) {
	before, section, after = splitLatestSection(changelog)
	_, baseSection, _ := splitLatestSection(base)
	_, next, _ := splitLatestSection(after)
	heading, baseHeading := sectionHeading(section), sectionHeading(baseSection)
	// The headings are equal if a release failed after the merge and is prepared again on the same day
	if heading == baseHeading && sectionHeading(next) != baseHeading {
		return before, "", section + after
	}
	return before, section, after
}

// releaseNotesAt returns the notes that maintainers wrote in the changelog of rev for the release
// that follows releasedRev.
func (tp *tagpr) releaseNotesAt(rev, releasedRev, file string) (string, error) {
	changelog, err := tp.fileAt(rev, file)
	if err != nil {
		return "", err
	}
	base, err := tp.fileAt(releasedRev, file)
	if err != nil {
		return "", err
	}
	_, section, _ := splitPendingSection(changelog, base)
	notes, err := sectionNotes(section)
	if err != nil {
		return "", fmt.Errorf("invalid release notes in %s of %s: %w", file, rev, err)
	}
	return notes, nil
}

// mergedReleaseNotes returns the notes in the changelog of the merged release pull request.
func (tp *tagpr) mergedReleaseNotes(plan releasePlan) (string, error) {
	if !tp.cfg.Changelog() {
		return "", nil
	}
	return tp.releaseNotesAt(plan.CommitSHA, plan.ReleaseNotesBoundarySHA,
		path.Clean(filepath.ToSlash(tp.cfg.ChangelogFile())))
}

// pendingChangelog is the changelog in the current release pull request branch. It is identified by
// the commit that added the section of the release, as the configuration may have changed since.
type pendingChangelog struct {
	commit, file string
	notes        string
}

// pendingReleaseChangelog returns nil if the release pull request branch has no changelog commit.
func (tp *tagpr) pendingReleaseChangelog(releaseBranch, rcBranch, changelogMessage string) (*pendingChangelog, error) {
	rcRef := tp.remoteName + "/" + rcBranch
	log, _, err := tp.c.Git("log", "--no-merges", "--pretty=format:%H %s", releaseBranch+".."+rcRef)
	if err != nil {
		return nil, nil // The branch does not exist yet
	}
	for line := range strings.Lines(log) {
		commit, subject, _ := strings.Cut(strings.TrimSpace(line), " ")
		if subject != changelogMessage {
			continue
		}
		file, _, err := tp.c.Git("-c", "core.quotePath=false", "diff-tree", "--no-commit-id", "--name-only", "-r", commit)
		if err != nil || file == "" {
			return nil, err
		}
		notes, err := tp.releaseNotesAt(rcRef, commit+"^", file)
		if err != nil {
			return nil, err
		}
		return &pendingChangelog{commit: commit, file: file, notes: notes}, nil
	}
	return nil, nil
}

// changelogReplay replays a commit that changes a changelog with a pending section. The section is
// generated anew afterward, so the commit is merged into a tree that has the section as well, and
// the section is removed from the result. That way, it cannot conflict in there, and the other
// changes of the commit are kept.
type changelogReplay struct {
	file          string
	current       string // the changelog that the commit is replayed onto
	parentSection string
	parentRest    string
}

// newChangelogReplay returns nil if commitish can be replayed as it is.
func (tp *tagpr) newChangelogReplay(commitish, tempRef string, pending *pendingChangelog, newCommit *github.Commit) (*changelogReplay, error) {
	if pending == nil {
		return nil, nil
	}
	if _, _, err := tp.c.Git("merge-base", "--is-ancestor", pending.commit, commitish); err != nil {
		return nil, nil // The commit precedes the section
	}
	parent, err := tp.fileAt(commitish+"^", pending.file)
	if err != nil {
		return nil, err
	}
	changed, err := tp.fileAt(commitish, pending.file)
	if err != nil {
		return nil, err
	}
	base, err := tp.fileAt(pending.commit+"^", pending.file)
	if err != nil {
		return nil, err
	}
	before, parentSection, after := splitPendingSection(parent, base)
	if parent == changed || parentSection == "" {
		return nil, nil
	}
	_, changedSection, _ := splitPendingSection(changed, base)
	if !slices.Equal(
		strings.Fields(withoutNotes(parentSection)),
		strings.Fields(withoutNotes(changedSection)),
	) {
		showWarningAnnotation(tp.c.errStream, "changelog edit not kept", fmt.Sprintf(
			"%s changes the section of the new version in %s, which is generated again on each update. "+
				"Only text between %s and %s is kept there.",
			commitish, pending.file, notesBegin, notesEnd))
	}
	// newCommit, which the temporary branch points to, exists only in the remote so far
	if _, _, err := tp.c.Git("fetch", tp.remoteName, tempRef); err != nil {
		return nil, err
	}
	current, err := tp.fileAt(newCommit.GetSHA(), pending.file)
	if err != nil {
		return nil, err
	}
	return &changelogReplay{
		file: pending.file, current: current, parentSection: parentSection, parentRest: before + after,
	}, nil
}

func (cr *changelogReplay) withSection() string {
	before, section, after := splitLatestSection(cr.current)
	if cr.current == "" {
		before, section, after = splitLatestSection(cr.parentRest)
	}
	return before + cr.parentSection + section + after
}

// withoutSection returns the changelog without the pending section, or an empty string if the file
// was only there for the replay.
func (cr *changelogReplay) withoutSection(merged string) string {
	before, _, after := splitPendingSection(merged, cr.parentRest)
	rest := before + after
	if cr.current == "" && rest == cr.parentRest {
		return ""
	}
	return rest
}

func (tp *tagpr) treeWithFile(ctx context.Context, baseTree, file, content string) (*github.Tree, error) {
	entry := &github.TreeEntry{Path: new(file), Type: new("blob"), Mode: new("100644")}
	if content != "" { // An entry without content deletes the file
		entry.Content = new(content)
	}
	tree, resp, err := tp.gh.Git.CreateTree(ctx, tp.owner, tp.repo, baseTree, []*github.TreeEntry{entry})
	if err != nil {
		tp.showGHError(err, resp)
		return nil, err
	}
	return tree, nil
}
