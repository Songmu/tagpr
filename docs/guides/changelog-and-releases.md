# Changelog and GitHub Releases

tagpr delegates release-note generation to GitHub. It uses the
[Generate release notes API][github-generate-release-notes-api] rather than
implementing its own pull request categorization rules.

This provides a more useful starting point than copying raw Git history: pull request
titles describe user-visible changes, labels can group them, and maintainers can review
the result before release. tagpr converts the generated Markdown into a
[Keep a Changelog][keep-a-changelog]-style entry for the changelog file.

## Generation flow

When generated notes are needed while tagpr prepares a release pull request, it calls
GitHub with:

- the proposed next tag;
- the previous release tag, when one exists;
- the configured release branch; and
- the release-note configuration path.

GitHub returns generated release notes for the pull requests and contributors between
the two versions. tagpr converts those notes into the changelog entry and includes the
generated notes in the release pull request body where the template references
`.Changelog`.

After the release pull request is merged, tagpr generates the notes again for the final
tag when GitHub Release creation is enabled, and uses the returned title and body for
the release. Generating the notes before creating the release also prevents the release
pull request itself from being included as a released change.

## Add your own notes

Generated notes list what changed, but not what users have to do about it. To add upgrade
notes or other text of your own, edit the changelog in the release PR branch and write it
between these markers in the new version section:

```markdown
## [v1.3.0](https://github.com/...) - 2026-01-02

<!-- tagpr:notes -->
### Upgrade notes

- The `--old` option has been removed. Use `--new` instead.
<!-- /tagpr:notes -->

- Add the new option by @someone in https://github.com/...
```

tagpr keeps the notes when it updates the release pull request, and shows them in its
body. After the merge, it reads them from the merged commit and puts them before the
generated notes in the GitHub Release. Other edits to the new version section are not
kept, because tagpr generates it again on each update. Notes are not available with
`tagpr.changelog = false`.

## Customize generated notes

GitHub reads `.github/release.yml` or `.github/release.yaml` by default. The file can
define:

- changelog categories and the labels that place pull requests in them;
- labels and authors to exclude from release notes; and
- the label used for uncategorized changes.

See GitHub's
[automatically generated release notes documentation][github-generated-release-notes]
for the complete schema.

If neither default file exists, tagpr creates this minimal configuration on its first
run:

```yaml
changelog:
  exclude:
    labels:
      - tagpr
```

The exclusion keeps tagpr's own release pull request out of the generated change list.

## Use a different configuration path

Set `tagpr.releaseYAMLPath` when each project in a monorepo needs its own release-note
rules:

```ini
# tools/.tagpr
[tagpr]
    tagPrefix = tools
    changelogFile = tools/CHANGELOG.md
    releaseYAMLPath = .github/tools-release.yml
```

The path is relative to the repository root, not to the `.tagpr` file. If the configured
file does not exist on the release branch, create and commit it before setting
`tagpr.releaseYAMLPath`. Unlike the default `.github/release.yml`, a missing custom
configuration path cannot be bootstrapped by the release pull request.

### Monorepo tip: filter notes by module

Label the pull requests containing changes for each module, not just the generated
release pull requests. You can automate this with `actions/labeler`, running it from
a pull request workflow with a configuration such as:

```yaml
# .github/labeler.yml
tools:
  - changed-files:
      - any-glob-to-any-file:
          - "tools/**"
          - ".github/tools-release.yml"
```

Then configure `.github/tools-release.yml`, selected by the `.tagpr` example above,
to include only pull requests with that label:

```yaml
changelog:
  exclude:
    labels:
      - tagpr
  categories:
    - title: Changes
      labels:
        - tools
```

Without a `*` catch-all category, pull requests that do not match the module label
are omitted. The `tagpr` exclusion keeps generated release pull requests out even
if they also have the module label.

Filtering is per pull request, not per file: a pull request touching multiple modules
can appear in each module's notes. Existing pull requests need the corresponding
labels to be included. A root release-note configuration can remain repository-wide.
If a module's tagpr workflow uses path filters, include its release-note configuration
path as well so changes to those rules also trigger the workflow.

## Control file and release creation

The generated notes are used in several places, while these settings control which
artifacts tagpr writes:

- `tagpr.changelog = false` stops tagpr from creating or updating the changelog file.
- `tagpr.changelogFile` changes the changelog path from its default,
  `CHANGELOG.md`.
- `tagpr.release = true` creates a published GitHub Release.
- `tagpr.release = draft` creates a draft GitHub Release.
- `tagpr.release = false` creates the tag without creating a GitHub Release.

Release-note generation is demand-driven:

| Phase | Generated when |
| --- | --- |
| Preparing the release pull request | `tagpr.changelog` is enabled, or rendering the effective pull request template evaluates `.Changelog` |
| After merge | `tagpr.release` is `true` or `draft` |

Therefore, setting `tagpr.changelog = false` and using a pull request template without
`.Changelog` skips the Generate Release Notes API while preparing the pull request.
Because `.Changelog` is evaluated lazily, references in unused definitions or
conditional branches that are not executed do not call the API.
Setting `tagpr.release = false` skips that API after merge as well. A parse or render
failure in a configured template falls back to the built-in template, which references
`.Changelog` and therefore still generates notes.

If release assets must be built after tagging, see
[Coordinating Immutable Releases](immutable-releases.md) before enabling immutable releases.
It explains when to let tagpr prepare a draft and when to delegate release creation to
another workflow.

[github-generated-release-notes]: https://docs.github.com/en/repositories/releasing-projects-on-github/automatically-generated-release-notes
[github-generate-release-notes-api]: https://docs.github.com/en/rest/releases/releases#generate-release-notes-content-for-a-release
[keep-a-changelog]: https://keepachangelog.com/
