# Changelog

## [v1.22.1](https://github.com/Songmu/tagpr/compare/v1.22.0...v1.22.1) - 2026-12-18

### Other Changes
- refactor: separate release PR pagination from retry policy by @Songmu in https://github.com/Songmu/tagpr/pull/471
- refactor: separate historical release version-file discovery by @Songmu in https://github.com/Songmu/tagpr/pull/470
- refactor: separate SemVer and CalVer tag selection policies by @Songmu in https://github.com/Songmu/tagpr/pull/472
- test: verify release label scope and final publication SHA by @Songmu in https://github.com/Songmu/tagpr/pull/473
- test: characterize changelog filtering and failure behavior by @Songmu in https://github.com/Songmu/tagpr/pull/474
- docs: add security policy by @Songmu in https://github.com/Songmu/tagpr/pull/488
- ci: add a stable aggregate check for required status checks by @Songmu in https://github.com/Songmu/tagpr/pull/489
- ci: remove default GITHUB_TOKEN permissions from tagpr and release workflows by @Songmu in https://github.com/Songmu/tagpr/pull/487
### Dependency Updates
- chore(deps): update go toolchain directive to v1.27.5 by @renovate[bot] in https://github.com/Songmu/tagpr/pull/477
- build(deps): bump actions/create-github-app-token from 3.3.0 to 3.4.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/485
- build(deps): bump reviewdog/action-staticcheck from 1.33.0 to 1.34.1 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/484
- build(deps): bump peaceiris/actions-hugo from 3.2.1 to 3.3.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/483
- build(deps): bump tcnksm/ghr from 0.18.5 to 0.18.6 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/478
- build(deps): bump github.com/k1LoW/calver from 1.0.2 to 1.1.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/481
- build(deps): bump golang.org/x/oauth2 from 0.37.0 to 0.38.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/479
- chore(deps): update dependency gohugoio/hugo to v0.172.4 by @renovate[bot] in https://github.com/Songmu/tagpr/pull/482
- build(deps): bump Songmu/tagpr from 1.21.4 to 1.22.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/476

## [v1.22.0](https://github.com/Songmu/tagpr/compare/v1.21.4...v1.22.0) - 2026-11-03

### Features
- Add experimental plan/apply flow for testing and approval before tagging by @Songmu in https://github.com/Songmu/tagpr/pull/416
### Other Changes
- Make release notes easier to scan with label-based categories by @Songmu in https://github.com/Songmu/tagpr/pull/461
- refactor: separate release tag and publication stages by @Songmu in https://github.com/Songmu/tagpr/pull/464
- refactor: separate release workflow input transformations by @Songmu in https://github.com/Songmu/tagpr/pull/466
- refactor: clarify version file precedence and consolidate test setup by @Songmu in https://github.com/Songmu/tagpr/pull/463
- refactor: isolate release PR inputs with behavioral coverage by @Songmu in https://github.com/Songmu/tagpr/pull/465
- refactor: organize release orchestration into named stages by @Songmu in https://github.com/Songmu/tagpr/pull/467
### Dependency Updates
- Update dependency gohugoio/hugo to v0.169.0 by @renovate[bot] in https://github.com/Songmu/tagpr/pull/460
- build(deps): bump Songmu/tagpr from 1.21.2 to 1.21.4 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/459

## [v1.21.4](https://github.com/Songmu/tagpr/compare/v1.21.3...v1.21.4) - 2026-10-22

- Update go toolchain directive to v1.27.3 by @renovate[bot] in https://github.com/Songmu/tagpr/pull/451
- Add attestation-token input for GHES/GHEC attestation verification by @kjmkznr in https://github.com/Songmu/tagpr/pull/452

## [v1.21.3](https://github.com/Songmu/tagpr/compare/v1.21.2...v1.21.3) - 2026-10-16

- Update go toolchain directive to v1.27.2 by @renovate[bot] in https://github.com/Songmu/tagpr/pull/437
- Update module github.com/google/go-github/v92 to v93 by @renovate[bot] in https://github.com/Songmu/tagpr/pull/440
- build(deps): bump Songmu/goxz from 0.12.0 to 0.13.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/432
- specify checksum: true in goxz action by @Songmu in https://github.com/Songmu/tagpr/pull/446
- Introduce actions-lock for workflow dependencies by @Songmu in https://github.com/Songmu/tagpr/pull/447
- Configure module labels and scoped release notes by @Songmu in https://github.com/Songmu/tagpr/pull/448
- Update dependency gohugoio/hugo to v0.168.0 by @renovate[bot] in https://github.com/Songmu/tagpr/pull/433

## [v1.21.2](https://github.com/Songmu/tagpr/compare/v1.21.1...v1.21.2) - 2026-10-07

- fix: verify release attestations on github.com by @Songmu in https://github.com/Songmu/tagpr/pull/435

## [v1.21.1](https://github.com/Songmu/tagpr/compare/v1.21.0...v1.21.1) - 2026-09-29

- Group go-github major updates by @Songmu in https://github.com/Songmu/tagpr/pull/422
- Fix Renovate Go major detection by @Songmu in https://github.com/Songmu/tagpr/pull/425
- Update module github.com/google/go-github/v83 to v92 by @renovate[bot] in https://github.com/Songmu/tagpr/pull/427
- build(deps): bump codecov/codecov-action from 7.1.0 to 7.1.1 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/424
- build(deps): bump reviewdog/action-staticcheck from 1.32.0 to 1.32.1 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/423
- Update module github.com/gofri/go-github-ratelimit to v2 by @renovate[bot] in https://github.com/Songmu/tagpr/pull/426
- Remove duplicate go-github Renovate rule by @Songmu in https://github.com/Songmu/tagpr/pull/428
- update go.mod with toolchain go1.27.1 by @Songmu in https://github.com/Songmu/tagpr/pull/429
- udpate gh2changelog version on go.mod by @Songmu in https://github.com/Songmu/tagpr/pull/430

## [v1.21.0](https://github.com/Songmu/tagpr/compare/v1.20.4...v1.21.0) - 2026-09-23

- Skip unused release note generation by @Songmu in https://github.com/Songmu/tagpr/pull/417
- [incompatible] Report release command failures by @Songmu in https://github.com/Songmu/tagpr/pull/419
- Support signed release tags by @Songmu in https://github.com/Songmu/tagpr/pull/420

## [v1.20.4](https://github.com/Songmu/tagpr/compare/v1.20.3...v1.20.4) - 2026-09-22

- build(deps): bump reviewdog/action-staticcheck from 1.31.0 to 1.32.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/411
- build(deps): bump codecov/codecov-action from 7.0.0 to 7.1.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/410
- Update dependency gohugoio/hugo to v0.166.0 by @renovate[bot] in https://github.com/Songmu/tagpr/pull/409
- build(deps): bump Songmu/tagpr from 1.20.2 to 1.20.3 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/408
- build(deps): bump golang.org/x/oauth2 from 0.36.0 to 0.37.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/407
- build(deps): bump actions/deploy-pages from 5.0.0 to 5.0.1 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/406
- Modernize release workflow by @Songmu in https://github.com/Songmu/tagpr/pull/414
- update install.sh with insmith by @Songmu in https://github.com/Songmu/tagpr/pull/415

## [v1.20.3](https://github.com/Songmu/tagpr/compare/v1.20.2...v1.20.3) - 2026-09-03

- docs: add Japanese documentation site by @Songmu in https://github.com/Songmu/tagpr/pull/390
- build(deps): bump Songmu/tagpr from 1.20.1 to 1.20.2 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/400
- fix: ensure base URL for GitHub Enterprise Cloud has a trailing slash by @kjmkznr in https://github.com/Songmu/tagpr/pull/405

## [v1.20.2](https://github.com/Songmu/tagpr/compare/v1.20.1...v1.20.2) - 2026-08-25

- docs: clarify tagpr.versionFile behavior by @tokuhirom in https://github.com/Songmu/tagpr/pull/370
- build(deps): bump actions/setup-go from 6.5.0 to 7.0.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/369
- build(deps): bump actions/checkout from 7.0.0 to 7.0.1 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/373
- build(deps): bump Songmu/tagpr from 1.20.0 to 1.20.1 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/368
- Improve README and add documentation guides by @Songmu in https://github.com/Songmu/tagpr/pull/375
- docs: add CalVer release workflow by @Songmu in https://github.com/Songmu/tagpr/pull/376
- configure version file docs/VERSION to invoke tagpr on merged commit by @Songmu in https://github.com/Songmu/tagpr/pull/378
- use client-id instead of using app-id on create-github-app-token by @Songmu in https://github.com/Songmu/tagpr/pull/380
- docs: explain token workflow options by @Songmu in https://github.com/Songmu/tagpr/pull/381
- docs: explain immutable release workflows by @Songmu in https://github.com/Songmu/tagpr/pull/382
- docs: deploy site with Hugo by @Songmu in https://github.com/Songmu/tagpr/pull/383
- docs: deploy Pages from docs tags by @Songmu in https://github.com/Songmu/tagpr/pull/384
- docs: show release flow on site home by @Songmu in https://github.com/Songmu/tagpr/pull/385
- ci: set up Hugo with actions-hugo by @Songmu in https://github.com/Songmu/tagpr/pull/386
- build(deps): bump reviewdog/action-staticcheck from 1.29.0 to 1.30.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/391
- Formally support Rebase and merge for release pull requests by @Songmu with @Copilot in https://github.com/Songmu/tagpr/pull/392
- Configure Renovate for Go major module updates by @Songmu with @Copilot in https://github.com/Songmu/tagpr/pull/394
- tagpr: Refactor version file detection logic by @12ya in https://github.com/Songmu/tagpr/pull/254
- build(deps): bump reviewdog/action-staticcheck from 1.30.0 to 1.31.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/398
- Migrate Renovate config by @renovate[bot] in https://github.com/Songmu/tagpr/pull/399

## [v1.20.1](https://github.com/Songmu/tagpr/compare/v1.20.0...v1.20.1) - 2026-07-14

- fix: preserve CalVer zero-padding when tagging from a version file by @usadamasa in https://github.com/Songmu/tagpr/pull/363
- build(deps): bump actions/setup-go from 6.4.0 to 6.5.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/366
- build(deps): bump Songmu/tagpr from 1.19.0 to 1.20.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/360
- build(deps): bump codecov/codecov-action from 6.0.1 to 7.0.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/362
- build(deps): bump reviewdog/action-staticcheck from 1.28.0 to 1.29.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/364
- build(deps): bump actions/checkout from 6.0.2 to 7.0.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/365

## [v1.20.0](https://github.com/Songmu/tagpr/compare/v1.19.0...v1.20.0) - 2026-06-01

- docs: update README configuration and checkout examples by @shamaton in https://github.com/Songmu/tagpr/pull/353
- Add blank line after changelog heading to be markdownlint-safe by @gfx in https://github.com/Songmu/tagpr/pull/358
- build(deps): bump github.com/k1LoW/calver from 1.0.1 to 1.0.2 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/357
- build(deps): bump codecov/codecov-action from 6.0.0 to 6.0.1 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/356
- build(deps): bump actions/create-github-app-token from 3.1.1 to 3.2.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/355
- build(deps): bump Songmu/tagpr from 1.18.3 to 1.19.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/352

## [v1.19.0](https://github.com/Songmu/tagpr/compare/v1.18.3...v1.19.0) - 2026-05-09
- build(deps): bump github.com/Masterminds/semver/v3 from 3.4.0 to 3.5.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/349
- build(deps): bump Songmu/tagpr from 1.18.2 to 1.18.3 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/348
- feat: support Cargo.toml as a version file for Rust projects by @gfx in https://github.com/Songmu/tagpr/pull/350

## [v1.18.3](https://github.com/Songmu/tagpr/compare/v1.18.2...v1.18.3) - 2026-04-17
- Fix previous tag detection after switching from semver to calver by @katutoshi in https://github.com/Songmu/tagpr/pull/342
- build(deps): bump Songmu/tagpr from 1.17.1 to 1.18.2 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/343
- build(deps): bump actions/create-github-app-token from 3.0.0 to 3.1.1 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/344

## [v1.18.2](https://github.com/Songmu/tagpr/compare/v1.18.1...v1.18.2) - 2026-04-12
- fix: respect version labels in monorepo using --first-parent by @Ito-Ryu in https://github.com/Songmu/tagpr/pull/340

## [v1.18.1](https://github.com/Songmu/tagpr/compare/v1.18.0...v1.18.1) - 2026-04-05
- Clear PR Base before Edit to avoid duplicate synchronize webhooks by @178inaba in https://github.com/Songmu/tagpr/pull/336

## [v1.18.0](https://github.com/Songmu/tagpr/compare/v1.17.1...v1.18.0) - 2026-04-05
- build(deps): bump actions/setup-go from 6.2.0 to 6.3.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/322
- build(deps): bump Songmu/tagpr from 1.17.0 to 1.17.1 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/323
- build(deps): bump golang.org/x/oauth2 from 0.35.0 to 0.36.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/325
- build(deps): bump actions/create-github-app-token from 2.2.1 to 3.0.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/327
- Add retry to latestPullRequest for commit-to-PR index race condition by @babarot in https://github.com/Songmu/tagpr/pull/333
- fix: CalVer not working correctly with zero-padded formats (fixes #320) by @oharo3109 in https://github.com/Songmu/tagpr/pull/321
- Ignore labels from Dependabot PRs in version determination by @Songmu in https://github.com/Songmu/tagpr/pull/334
- build(deps): bump actions/setup-go from 6.3.0 to 6.4.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/331
- build(deps): bump codecov/codecov-action from 5.5.2 to 6.0.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/332

## [v1.17.1](https://github.com/Songmu/tagpr/compare/v1.17.0...v1.17.1) - 2026-02-25
- add gh2changelog/LICENSE by @Songmu in https://github.com/Songmu/tagpr/pull/313
- Fix PR description including already shipped PRs when using fixedMajorVersion by @Konboi in https://github.com/Songmu/tagpr/pull/317
- build(deps): bump Songmu/tagpr from 1.15.0 to 1.17.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/316
- update google/go-github from v82 to v83 by @Songmu in https://github.com/Songmu/tagpr/pull/319

## [v1.17.0](https://github.com/Songmu/tagpr/compare/v1.16.0...v1.17.0) - 2026-02-14
- Add fixedMajorVersion option for multiple major version support by @Konboi in https://github.com/Songmu/tagpr/pull/296

## [v1.16.0](https://github.com/Songmu/tagpr/compare/v1.15.0...v1.16.0) - 2026-02-14
- docs: improve README for labels and env vars by @tokuhirom in https://github.com/Songmu/tagpr/pull/300
- Use scoped release yaml path in github releases by @wreulicke in https://github.com/Songmu/tagpr/pull/304
- fix: latestSemverTag returns empty for zero-padded calver tags by @k1LoW in https://github.com/Songmu/tagpr/pull/303
- build(deps): bump golang.org/x/oauth2 from 0.34.0 to 0.35.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/305
- build(deps): bump github.com/Songmu/gitconfig from 0.2.1 to 0.2.2 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/299
- Migrate gh2changelog to monorepo as local submodule by @Copilot in https://github.com/Songmu/tagpr/pull/307
- Fix: validate tagPrefix in isTagPR for monorepo isolation by @Copilot in https://github.com/Songmu/tagpr/pull/311

## [v1.15.0](https://github.com/Songmu/tagpr/compare/v1.14.0...v1.15.0) - 2026-02-01
- feat: allow `tagpr.calendarVersioning` to accept format string directly by @k1LoW in https://github.com/Songmu/tagpr/pull/295

## [v1.14.0](https://github.com/Songmu/tagpr/compare/v1.13.0...v1.14.0) - 2026-01-29
- feat: scoped release configuration by @wreulicke in https://github.com/Songmu/tagpr/pull/291
- [fix] care nil ReleaseYAML by @Songmu in https://github.com/Songmu/tagpr/pull/293

## [v1.13.0](https://github.com/Songmu/tagpr/compare/v1.12.1...v1.13.0) - 2026-01-29
- Add Calendar Versioning (CalVer) support by @fujiwara in https://github.com/Songmu/tagpr/pull/288
- build(deps): bump actions/checkout from 6.0.1 to 6.0.2 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/289

## [v1.12.1](https://github.com/Songmu/tagpr/compare/v1.12.0...v1.12.1) - 2026-01-21
- fix: pass changelog file path to gh2changelog by @wreulicke in https://github.com/Songmu/tagpr/pull/286

## [v1.12.0](https://github.com/Songmu/tagpr/compare/v1.11.1...v1.12.0) - 2026-01-21
- feat: add changelogFile for monorepo support by @wreulicke in https://github.com/Songmu/tagpr/pull/283
- build(deps): bump actions/setup-go from 6.1.0 to 6.2.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/281

## [v1.11.1](https://github.com/Songmu/tagpr/compare/v1.11.0...v1.11.1) - 2026-01-13
- fix: add check for both release.yml and release.yaml files by @nnnkkk7 in https://github.com/Songmu/tagpr/pull/275
- feat: add base_tag output for GitHub Actions by @178inaba in https://github.com/Songmu/tagpr/pull/277
- fix: scope git log to tagPrefix path in monorepo mode by @biosugar0 in https://github.com/Songmu/tagpr/pull/274

## [v1.11.0](https://github.com/Songmu/tagpr/compare/v1.10.0...v1.11.0) - 2026-01-06
- build(deps): bump golang.org/x/oauth2 from 0.33.0 to 0.34.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/265
- build(deps): bump codecov/codecov-action from 5.5.1 to 5.5.2 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/266
- build(deps): bump github.com/Songmu/gitsemvers from 0.0.3 to 0.1.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/269
- Add tagPrefix configuration for monorepo support by @biosugar0 in https://github.com/Songmu/tagpr/pull/268
- build(deps): bump github.com/Songmu/gh2changelog from 0.3.0 to 0.4.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/270

## [v1.10.0](https://github.com/Songmu/tagpr/compare/v1.9.2...v1.10.0) - 2025-12-14
- Preserve file modes by @hekki in https://github.com/Songmu/tagpr/pull/263

## [v1.9.2](https://github.com/Songmu/tagpr/compare/v1.9.1...v1.9.2) - 2025-12-13
- config: introduce setFromGitconfig, reloadField, reloadBoolField meth… by @12ya in https://github.com/Songmu/tagpr/pull/251

## [v1.9.1](https://github.com/Songmu/tagpr/compare/v1.9.0...v1.9.1) - 2025-12-13
- build(deps): bump actions/create-github-app-token from 2.1.1 to 2.1.4 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/244
- build(deps): bump haya14busa/action-update-semver from 1.5.0 to 1.5.1 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/245
- build(deps): bump golang.org/x/oauth2 from 0.31.0 to 0.32.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/247
- tagpr: Refactor label addition logic in Run method by @12ya in https://github.com/Songmu/tagpr/pull/252
- util.go: remove unnecessary middle man by @12ya in https://github.com/Songmu/tagpr/pull/250
- build(deps): bump golang.org/x/oauth2 from 0.32.0 to 0.33.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/256
- build(deps): bump actions/create-github-app-token from 2.1.4 to 2.2.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/259
- build(deps): bump actions/setup-go from 6.0.0 to 6.1.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/258
- build(deps): bump actions/checkout from 5.0.0 to 6.0.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/257
- build(deps): bump actions/create-github-app-token from 2.2.0 to 2.2.1 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/261
- build(deps): bump actions/checkout from 6.0.0 to 6.0.1 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/260
- tagpr: Refactor version file and command execution logic by @12ya in https://github.com/Songmu/tagpr/pull/253
- tagpr: add *tag pr method getNextLabels and debloat Run func by @12ya in https://github.com/Songmu/tagpr/pull/249

## [v1.9.0](https://github.com/Songmu/tagpr/compare/v1.8.4...v1.9.0) - 2025-09-08
- build(deps): bump haya14busa/action-update-semver from 1.3.0 to 1.5.0 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/240
- chore: replace github.Bool to github.Str by @Songmu in https://github.com/Songmu/tagpr/pull/241
- feat: replace compare link in pull request body by @Songmu in https://github.com/Songmu/tagpr/pull/243

## [v1.8.4](https://github.com/Songmu/tagpr/compare/v1.8.3...v1.8.4) - 2025-09-08
- fix: specify releaseBranch when creating changelog by @Songmu in https://github.com/Songmu/tagpr/pull/238

## [v1.8.3](https://github.com/Songmu/tagpr/compare/v1.8.2...v1.8.3) - 2025-09-08
- disable cache on release by @Songmu in https://github.com/Songmu/tagpr/pull/236

## [v1.8.2](https://github.com/Songmu/tagpr/compare/v1.8.1...v1.8.2) - 2025-09-08
- fix: set token to git remote show origin by @Songmu in https://github.com/Songmu/tagpr/pull/234

## [v1.8.1](https://github.com/Songmu/tagpr/compare/v1.8.0...v1.8.1) - 2025-09-08
- update go-github from v66 to v74 by @Songmu in https://github.com/Songmu/tagpr/pull/229
- fix: check exsisting extraheader before set token by @Songmu in https://github.com/Songmu/tagpr/pull/232

## [v1.8.0](https://github.com/Songmu/tagpr/compare/v1.7.2...v1.8.0) - 2025-09-07
- set proper settings for github actions by @Songmu in https://github.com/Songmu/tagpr/pull/223
- feat: using a token for remote access with git commands by @Songmu in https://github.com/Songmu/tagpr/pull/225
- doc: support persist-credentials: false on checkout by @Songmu in https://github.com/Songmu/tagpr/pull/226
- fix: care GitHub Enterprise Cloud by @Songmu in https://github.com/Songmu/tagpr/pull/227
- chore: use new syntaxes by @Songmu in https://github.com/Songmu/tagpr/pull/228

## [v1.7.2](https://github.com/Songmu/tagpr/compare/v1.7.1...v1.7.2) - 2025-09-05
- introduce immutable action with ghr by @Songmu in https://github.com/Songmu/tagpr/pull/221

## [v1.7.1](https://github.com/Songmu/tagpr/compare/v1.7.0...v1.7.1) - 2025-09-05
- chore: to introduce immutable action adjust actions by @Songmu in https://github.com/Songmu/tagpr/pull/213
- update go version and deps by @Songmu in https://github.com/Songmu/tagpr/pull/220
- build(deps): bump actions/create-github-app-token from 1.12.0 to 2.1.1 by @dependabot[bot] in https://github.com/Songmu/tagpr/pull/215

## [v1.7.0](https://github.com/Songmu/tagpr/compare/v1.6.1...v1.7.0) - 2025-06-14
- Improve the composite action security by @5ouma in https://github.com/Songmu/tagpr/pull/207
- tagpr.go: cleanup by @12ya in https://github.com/Songmu/tagpr/pull/209
- feat: add-post-version-command by @kiyo-matsu in https://github.com/Songmu/tagpr/pull/212

## [v1.6.1](https://github.com/Songmu/tagpr/compare/v1.6.0...v1.6.1) - 2025-05-15
- using action version for tagpr installer of action by @kenchan0130 in https://github.com/Songmu/tagpr/pull/204
- udpate version 2 times in action.yml by @Songmu in https://github.com/Songmu/tagpr/pull/206

## [v1.6.0](https://github.com/Songmu/tagpr/compare/v1.5.2...v1.6.0) - 2025-05-15
- Reducing supply chain risk at actions by @kenchan0130 in https://github.com/Songmu/tagpr/pull/201
- Add docs about persist-credentials of actions/checkout by @kenchan0130 in https://github.com/Songmu/tagpr/pull/200
- use versioned install.sh with variables in action.yml by @Songmu in https://github.com/Songmu/tagpr/pull/203
- Support signed commit by @yasu89 in https://github.com/Songmu/tagpr/pull/199

## [v1.5.2](https://github.com/Songmu/tagpr/compare/v1.5.1...v1.5.2) - 2025-04-18
- Fix 403 error by adding 'issues: write' permission to GitHub Actions. by @monochromegane in https://github.com/Songmu/tagpr/pull/194
- resolves #197 by @12ya in https://github.com/Songmu/tagpr/pull/198

## [v1.5.1](https://github.com/Songmu/tagpr/compare/v1.5.0...v1.5.1) - 2025-01-07
- versionfile.go: omit .github directory from processing by @fujiwara in https://github.com/Songmu/tagpr/pull/191
- Use `releaseBranch` variable instead of the hard-coded "main" in `git log` command by @mmizutani in https://github.com/Songmu/tagpr/pull/190

## [v1.5.0](https://github.com/Songmu/tagpr/compare/v1.4.3...v1.5.0) - 2024-10-27
- Get the config file path from the environment variable by @5ouma in https://github.com/Songmu/tagpr/pull/186
- Specify a template text directly in the config file by @5ouma in https://github.com/Songmu/tagpr/pull/187
- Change the commit message prefix by @5ouma in https://github.com/Songmu/tagpr/pull/188

## [v1.4.3](https://github.com/Songmu/tagpr/compare/v1.4.2...v1.4.3) - 2024-10-22
- update deps and Go version by @Songmu in https://github.com/Songmu/tagpr/pull/184

## [v1.4.2](https://github.com/Songmu/tagpr/compare/v1.4.1...v1.4.2) - 2024-09-21
- Update README. by @monochromegane in https://github.com/Songmu/tagpr/pull/181
- Retry when "Secondary rate limit" error occurs in GitHub API by @snaka in https://github.com/Songmu/tagpr/pull/183

## [v1.4.1](https://github.com/Songmu/tagpr/compare/v1.4.0...v1.4.1) - 2024-09-09
- use static option to build tagpr binaries by @vvakame in https://github.com/Songmu/tagpr/pull/179

## [v1.4.0](https://github.com/Songmu/tagpr/compare/v1.3.0...v1.4.0) - 2024-08-11
- fix typo by @mocyuto in https://github.com/Songmu/tagpr/pull/175
- fix: Unstable search issue behavior by @snaka in https://github.com/Songmu/tagpr/pull/178

## [v1.3.0](https://github.com/Songmu/tagpr/compare/v1.2.0...v1.3.0) - 2024-05-15
- fix: Typo in README by @tgeorg-ethz in https://github.com/Songmu/tagpr/pull/172
- Add showGHError() by @fujiwara in https://github.com/Songmu/tagpr/pull/173

## [v1.2.0](https://github.com/Songmu/tagpr/compare/v1.1.4...v1.2.0) - 2023-12-31
- update: added configuration of Github Enteprise by @ponkio-o in https://github.com/Songmu/tagpr/pull/162
- Refer to the next version with command by @k2tzumi in https://github.com/Songmu/tagpr/pull/165
- update deps by @Songmu in https://github.com/Songmu/tagpr/pull/166

## [v1.1.4](https://github.com/Songmu/tagpr/compare/v1.1.3...v1.1.4) - 2023-10-31
- Fix latest semver tag retrieval for first time setup by @stefafafan in https://github.com/Songmu/tagpr/pull/160

## [v1.1.3](https://github.com/Songmu/tagpr/compare/v1.1.2...v1.1.3) - 2023-10-18
- Fix syntax errors on docs. by @kyo-ago in https://github.com/Songmu/tagpr/pull/150
- Use the official actions/create-github-app-token Action instead of tibdex/github-app-token by @stefafafan in https://github.com/Songmu/tagpr/pull/158
- Consider vPrefix when retrieving the latest semver tag. by @k1LoW in https://github.com/Songmu/tagpr/pull/159

## [v1.1.2](https://github.com/Songmu/tagpr/compare/v1.1.1...v1.1.2) - 2023-01-20
- fix: Bug fixes related to #144 by @toritori0318 in https://github.com/Songmu/tagpr/pull/148

## [v1.1.1](https://github.com/Songmu/tagpr/compare/v1.1.0...v1.1.1) - 2023-01-18
- fix: skip version file detection by @toritori0318 in https://github.com/Songmu/tagpr/pull/145

## [v1.1.0](https://github.com/Songmu/tagpr/compare/v1.0.8...v1.1.0) - 2023-01-15
- Fixing typo in config's `tagpr.tmplate` by @k2tzumi in https://github.com/Songmu/tagpr/pull/140
- feat: Alternative labels for minor and major labels can be specified by @k2tzumi in https://github.com/Songmu/tagpr/pull/142
- update deps by @Songmu in https://github.com/Songmu/tagpr/pull/143

## [v1.0.8](https://github.com/Songmu/tagpr/compare/v1.0.7...v1.0.8) - 2022-12-17
- Fix a typo by @T-Toshiya in https://github.com/Songmu/tagpr/pull/137

## [v1.0.7](https://github.com/Songmu/tagpr/compare/v1.0.6...v1.0.7) - 2022-10-15
- SetOutput in GitHub Actions with new way by @Songmu in https://github.com/Songmu/tagpr/pull/134

## [v1.0.6](https://github.com/Songmu/tagpr/compare/v1.0.5...v1.0.6) - 2022-10-09
- [bugfix] Care the case if you do not use a version file by @Songmu in https://github.com/Songmu/tagpr/pull/131

## [v1.0.5](https://github.com/Songmu/tagpr/compare/v1.0.4...v1.0.5) - 2022-10-09
- don't update versionFile configuration if .tagpr file already exists by @Songmu in https://github.com/Songmu/tagpr/pull/127

## [v1.0.4](https://github.com/Songmu/tagpr/compare/v1.0.3...v1.0.4) - 2022-10-07
- SearchIssues related testing and refactoring by @k2tzumi in https://github.com/Songmu/tagpr/pull/121
- Add manifest.json as a priority item in the version file search. by @Songmu in https://github.com/Songmu/tagpr/pull/126

## [v1.0.3](https://github.com/Songmu/tagpr/compare/v1.0.2...v1.0.3) - 2022-10-02
- [fix] reset query variable after requesting while fetching squashed issues by @Songmu in https://github.com/Songmu/tagpr/pull/122

## [v1.0.2](https://github.com/Songmu/tagpr/compare/v1.0.1...v1.0.2) - 2022-09-29
- Correction of version number detection over 2 digits by @Songmu in https://github.com/Songmu/tagpr/pull/119

## [v1.0.1](https://github.com/Songmu/tagpr/compare/v1.0.0...v1.0.1) - 2022-09-25
- declare outputs properly in action.yml by @Songmu in https://github.com/Songmu/tagpr/pull/116

## [v1.0.0](https://github.com/Songmu/tagpr/compare/v0.3.5...v1.0.0) - 2022-09-23
- ready for v1 by @Songmu in https://github.com/Songmu/tagpr/pull/112
- add Versioning Rules section into README.md by @Songmu in https://github.com/Songmu/tagpr/pull/114

## [v0.3.5](https://github.com/Songmu/tagpr/compare/v0.3.4...v0.3.5) - 2022-09-22
- introduce tibdex/github-app-token by @Songmu in https://github.com/Songmu/tagpr/pull/110

## [v0.3.4](https://github.com/Songmu/tagpr/compare/v0.3.3...v0.3.4) - 2022-09-18
- fix retrievingVersionFromFile by @Songmu in https://github.com/Songmu/tagpr/pull/108

## [v0.3.3](https://github.com/Songmu/tagpr/compare/v0.3.2...v0.3.3) - 2022-09-17
- use install.sh in action.yml by @Songmu in https://github.com/Songmu/tagpr/pull/106

## [v0.3.2](https://github.com/Songmu/tagpr/compare/v0.3.1...v0.3.2) - 2022-09-17
- add vN tag after uploading artifacts by @Songmu in https://github.com/Songmu/tagpr/pull/103
- update dependencies by @Songmu in https://github.com/Songmu/tagpr/pull/105

## [v0.3.1](https://github.com/Songmu/tagpr/compare/v0.3.0...v0.3.1) - 2022-09-17
- update docs by @Songmu in https://github.com/Songmu/tagpr/pull/99
- adjust label convention by @Songmu in https://github.com/Songmu/tagpr/pull/101
- fix label convention by @Songmu in https://github.com/Songmu/tagpr/pull/102

## [v0.3.0](https://github.com/Songmu/tagpr/compare/v0.2.0...v0.3.0) - 2022-09-17
- add convention labels from labels of existing pull requests by @Songmu in https://github.com/Songmu/tagpr/pull/93
- refine around type config by @Songmu in https://github.com/Songmu/tagpr/pull/94
- add tagpr.release setting to adjust creating GitHub Release behavior by @Songmu in https://github.com/Songmu/tagpr/pull/95
- true/false/draft for tapgr.release config by @Songmu in https://github.com/Songmu/tagpr/pull/96
- GitHub Actions friendly outputs by @Songmu in https://github.com/Songmu/tagpr/pull/97

## [v0.2.0](https://github.com/Songmu/tagpr/compare/v0.1.3...v0.2.0) - 2022-09-06
- feat: Add flag to turn on or off creating/modifying CHANGELOG.md by @siketyan in https://github.com/Songmu/tagpr/pull/86

## [v0.1.3](https://github.com/Songmu/tagpr/compare/v0.1.2...v0.1.3) - 2022-09-05
- Fix a typo by @nghialv in https://github.com/Songmu/tagpr/pull/84

## [v0.1.2](https://github.com/Songmu/tagpr/compare/v0.1.1...v0.1.2) - 2022-09-05
- strict commit detection logic for tagging targets, just in case by @Songmu in https://github.com/Songmu/tagpr/pull/82

## [v0.1.1](https://github.com/Songmu/tagpr/compare/v0.1.0...v0.1.1) - 2022-09-04
- adjust internal interfaces of commander by @Songmu in https://github.com/Songmu/tagpr/pull/79
- fix version file detection in perl by @Songmu in https://github.com/Songmu/tagpr/pull/81

## [v0.1.0](https://github.com/Songmu/tagpr/compare/v0.0.15...v0.1.0) - 2022-09-03
- update dependency by @Songmu in https://github.com/Songmu/tagpr/pull/76
- update README.md by @Songmu in https://github.com/Songmu/tagpr/pull/78

## [v0.0.15](https://github.com/Songmu/tagpr/compare/v0.0.14...v0.0.15) - 2022-08-31
- enhance docs by @Songmu in https://github.com/Songmu/tagpr/pull/72
- adjust template args by @Songmu in https://github.com/Songmu/tagpr/pull/74
- introduce github.com/Songmu/gh2changelog by @Songmu in https://github.com/Songmu/tagpr/pull/75

## [v0.0.14](https://github.com/Songmu/tagpr/compare/v0.0.13...v0.0.14) - 2022-08-28
- fix version file detection in releasing by @Songmu in https://github.com/Songmu/tagpr/pull/70

## [v0.0.13](https://github.com/Songmu/tagpr/compare/v0.0.12...v0.0.13) - 2022-08-28
- add actions.yml to support GitHub Actions by @Songmu in https://github.com/Songmu/tagpr/pull/63
- support to specify multiple version files by comma separated string in conf by @Songmu in https://github.com/Songmu/tagpr/pull/65
- adjust bumping version file behavior by @Songmu in https://github.com/Songmu/tagpr/pull/66
- remove generated comment in CHANGELOG.md by @Songmu in https://github.com/Songmu/tagpr/pull/67
- rename tool name to tagpr from rcpr by @Songmu in https://github.com/Songmu/tagpr/pull/68

## [v0.0.12](https://github.com/Songmu/tagpr/compare/v0.0.11...v0.0.12) - 2022-08-27
- adjust default pull request body by @Songmu in https://github.com/Songmu/tagpr/pull/52
- fix remote name detection by @Songmu in https://github.com/Songmu/tagpr/pull/54
- change rc branch naming by @Songmu in https://github.com/Songmu/tagpr/pull/55
- separate out tagging function by @Songmu in https://github.com/Songmu/tagpr/pull/57
- add convention label variations by @Songmu in https://github.com/Songmu/tagpr/pull/58
- define semv.GuessNext to clarify access scope by @Songmu in https://github.com/Songmu/tagpr/pull/59
- add .github/release.yml automatically when it doesn't exist by @Songmu in https://github.com/Songmu/tagpr/pull/60
- specify a command to change files just before release by config by @Songmu in https://github.com/Songmu/tagpr/pull/61
- configurable pull request template by @Songmu in https://github.com/Songmu/tagpr/pull/62

## [v0.0.11](https://github.com/Songmu/tagpr/compare/v0.0.10...v0.0.11) - 2022-08-21
- fix config key to tagpr.vPrefix from tagpr.v-prefix by @Songmu in https://github.com/Songmu/tagpr/pull/50
- reload version file after cherry-picking process by @Songmu in https://github.com/Songmu/tagpr/pull/51

## [v0.0.10](https://github.com/Songmu/tagpr/compare/v0.0.9...v0.0.10) - 2022-08-20
- config tagpr.v-prefix by @Songmu in https://github.com/Songmu/tagpr/pull/45

## [v0.0.9](https://github.com/Songmu/tagpr/compare/v0.0.8...v0.0.9) - 2022-08-20
- implement configuration file by @Songmu in https://github.com/Songmu/tagpr/pull/41
- skip version file detection with document files by @Songmu in https://github.com/Songmu/tagpr/pull/43

## [v0.0.8](https://github.com/Songmu/tagpr/compare/v0.0.7...v0.0.8) - 2022-08-18
- refine version file detection by @Songmu in https://github.com/Songmu/tagpr/pull/39

## [v0.0.7](https://github.com/Songmu/tagpr/compare/v0.0.6...v0.0.7) - 2022-08-18
- fix process around date when updating changelog by @Songmu in https://github.com/Songmu/tagpr/pull/37

## [v0.0.6](https://github.com/Songmu/tagpr/compare/v0.0.5...v0.0.6) - 2022-08-18
- create as many changelogs as possible if missing by @Songmu in https://github.com/Songmu/tagpr/pull/35

## [v0.0.5](https://github.com/Songmu/tagpr/compare/v0.0.4...v0.0.5) - 2022-08-17
- use fi.Mode().IsRegular() by @Songmu in https://github.com/Songmu/tagpr/pull/32
- implement updating CHANGELOG.md process by @Songmu in https://github.com/Songmu/tagpr/pull/34

## [v0.0.4](https://github.com/Songmu/tagpr/compare/v0.0.3...v0.0.4) - 2022-08-17
- create a normal release instead of a draft when tagging by @Songmu in https://github.com/Songmu/tagpr/pull/30

## [v0.0.3](https://github.com/Songmu/tagpr/compare/v0.0.2...v0.0.3) - 2022-08-17
- use personal access token in tagpr by @Songmu in https://github.com/Songmu/tagpr/pull/28
- introduce softprops/aciton-gh-release by @Songmu in https://github.com/Songmu/tagpr/pull/29

## [v0.0.2](https://github.com/Songmu/tagpr/compare/v0.0.1...v0.0.2) - 2022-08-17
- guess the next version from the label name convention by @Songmu in https://github.com/Songmu/tagpr/pull/20
- unshallow in initialize by @Songmu in https://github.com/Songmu/tagpr/pull/22
- retrieve next version after pushing changes into rc branch by @Songmu in https://github.com/Songmu/tagpr/pull/24
- introduce semv struct for representing semver by @Songmu in https://github.com/Songmu/tagpr/pull/25
- create a draft release at the same time it tags by @Songmu in https://github.com/Songmu/tagpr/pull/26

## [v0.0.1](https://github.com/Songmu/tagpr/commits/v0.0.1) - 2022-08-17
- add github.go for github client by @Songmu in https://github.com/Songmu/tagpr/pull/1
- create rc pull request when the default branch proceeded by @Songmu in https://github.com/Songmu/tagpr/pull/2
- dogfooding by @Songmu in https://github.com/Songmu/tagpr/pull/3
- set label to the pull request by @Songmu in https://github.com/Songmu/tagpr/pull/5
- change rc branch naming convention by @Songmu in https://github.com/Songmu/tagpr/pull/6
- adjust auto commit message by @Songmu in https://github.com/Songmu/tagpr/pull/8
- apply the commits added on the RC branch with cherry-pick by @Songmu in https://github.com/Songmu/tagpr/pull/9
- unshallow if a shallow repository by @Songmu in https://github.com/Songmu/tagpr/pull/10
- fix git log by @Songmu in https://github.com/Songmu/tagpr/pull/11
- parse git URL more precise by @Songmu in https://github.com/Songmu/tagpr/pull/12
- fix parseGitURL by @Songmu in https://github.com/Songmu/tagpr/pull/13
- refactor git.go by @Songmu in https://github.com/Songmu/tagpr/pull/14
- set user.email and user.name only if they aren't set by @Songmu in https://github.com/Songmu/tagpr/pull/15
- fix api base handling by @Songmu in https://github.com/Songmu/tagpr/pull/16
- take care of v-prefix or not in tags by @Songmu in https://github.com/Songmu/tagpr/pull/17
- Detect version file and update by @Songmu in https://github.com/Songmu/tagpr/pull/18
- tagging semver to merged tagpr by @Songmu in https://github.com/Songmu/tagpr/pull/19
