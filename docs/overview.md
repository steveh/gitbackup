# gitbackup — Project Overview

**Project:** gitbackup
**Repo:** github.com/amitsaha/gitbackup
**Stack:** Go 1.25, urfave/cli/v2, GoReleaser, Docker (ghcr.io/amitsaha/gitbackup)
**Last Updated:** 2026-06-01
**Version:** v1.0

## What this app does

`gitbackup` is a CLI tool that backs up git repositories and data from GitHub (including GitHub Enterprise), GitLab (including self-hosted), Bitbucket, and Forgejo. It has two primary operating modes:

1. **Clone/mirror mode** — lists repos from the configured service and clones or updates them to a local directory tree. Supports SSH and HTTPS clone URLs (with credential injection for HTTPS), bare mirror mode, fork filtering, private-repo filtering, concurrent workers, and GitHub namespace whitelisting.

2. **GitHub Migration API mode** — triggers and downloads full `.tar.gz` archives of user and org data via GitHub's Migration API. Includes retry on creation failure, optional polling until export completes, and automatic org migration for all admin-owned orgs.

Configuration is read from a YAML file (default `~/.config/gitbackup/gitbackup.yml` on Linux/macOS) with CLI flag overrides, or from CLI flags only. The `init` subcommand generates a starter config; `validate` checks field values and required env vars.

## Architecture

| Layer | Key files |
|---|---|
| Entry point / dispatch | `main.go` |
| Config building | `options.go`, `config.go`, `config_file.go` |
| Service clients | `client.go`, `github.go`, `gitlab.go`, `bitbucket.go`, `forgejo.go` |
| Repository listing | `repositories.go` (dispatcher), per-service files |
| Clone / backup | `backup.go`, `git_repository_clone.go` |
| GitHub migration | `github_create_user_migration.go`, `github_list_user_migrations.go`, `user_data.go` |
| Helpers | `helpers.go` |
| Tests | `*_test.go`, `test/integration-test.sh` |
| Release / CI | `.github/workflows/`, `.goreleaser.yml`, `Dockerfile` |

## Feature Documentation

All 44 features have been documented under `docs/features/<name>/`. Each has three files:

- `implementation.md` — precise code walkthrough with file:line references
- `context.md` — bugs, design limitations, and improvement opportunities
- `tasks.md` — concrete actionable tasks

### Tier 1 — Foundations

| Feature | Summary |
|---|---|
| [yaml-config-file](features/yaml-config-file/) | YAML config loading, `init`/`validate` subcommands, `fileConfig` → `appConfig` merge |
| [os-keyring-token-storage](features/os-keyring-token-storage/) | GitHub token persistence in OS keyring via `99designs/keyring` |
| [github-oauth-device-flow](features/github-oauth-device-flow/) | Interactive OAuth device-flow fallback when `GITHUB_TOKEN` is absent |

### Tier 2 — Core Flows

| Feature | Summary |
|---|---|
| [git-repository-clone-backup](features/git-repository-clone-backup/) | Primary clone/mirror flow across all four services |
| [github-user-migration](features/github-user-migration/) | GitHub Migration API — user archive creation, retry, wait, download |
| [github-org-migration](features/github-org-migration/) | GitHub Migration API — org-level archive creation and download |
| [github-migration-wait-and-download](features/github-migration-wait-and-download/) | Async polling state machine; archive download to disk |

### Tier 3 — Secondary

| Feature | Summary |
|---|---|
| [config-init-validate-commands](features/config-init-validate-commands/) | `gitbackup init` and `gitbackup validate` subcommand implementations |
| [multi-service-custom-host](features/multi-service-custom-host/) | GitHub Enterprise / self-hosted GitLab / Forgejo URL override |
| [concurrent-clone-worker-pool](features/concurrent-clone-worker-pool/) | Semaphore-bounded goroutine pool (`MaxConcurrentClones=20`) |
| [gitlab-project-filtering](features/gitlab-project-filtering/) | Visibility and membership-type filtering for GitLab projects |
| [bitbucket-workspace-auth](features/bitbucket-workspace-auth/) | Bitbucket credential resolution and workspace enumeration (`BITBUCKET_WORKSPACES`) |
| [forgejo-repo-backup](features/forgejo-repo-backup/) | Forgejo service integration: token auth, user/starred listing |
| [backup-directory-auto-provisioning](features/backup-directory-auto-provisioning/) | `~/.gitbackup/<githost>` directory derivation and creation |
| [github-starred-repos-backup](features/github-starred-repos-backup/) | `github.repoType=starred` path via `Activity.ListStarred` |
| [github-list-user-migrations](features/github-list-user-migrations/) | List existing GitHub user migration archives with state |
| [github-migration-creation-retry](features/github-migration-creation-retry/) | Configurable retry loop around `StartUserMigration` |
| [github-org-migration-auto-discovery](features/github-org-migration-auto-discovery/) | Chained org discovery → per-org migration after user migration |
| [git-availability-check](features/git-availability-check/) | `exec.LookPath("git")` pre-flight with user-friendly error |
| [repo-namespace-directory-layout](features/repo-namespace-directory-layout/) | `<backupDir>/<namespace>/<repo[.git]>` path construction |
| [existing-repo-update-strategy](features/existing-repo-update-strategy/) | `git pull` vs `git remote update --prune` for bare/non-bare |
| [known-services-default-hostname-registry](features/known-services-default-hostname-registry/) | `knownServices` map: service string → canonical hostname |
| [ssh-https-clone-url-selection](features/ssh-https-clone-url-selection/) | `getCloneURL` — SSH vs HTTPS URL selection via `useHTTPSClone` global |
| [forgejo-repo-pagination](features/forgejo-repo-pagination/) | `paginateForgejoRepositories` generic paginator |
| [github-repo-type-filtering](features/github-repo-type-filtering/) | `--github.repoType` routing to owned/all/member/starred paths |
| [global-command-exec-injection](features/global-command-exec-injection/) | Package-level `execCommand`/`appFS`/`lookPath` vars for test injection |
| [bitbucket-email-token-credential-fallback](features/bitbucket-email-token-credential-fallback/) | `BITBUCKET_EMAIL`/`BITBUCKET_USERNAME` + `BITBUCKET_TOKEN`/`BITBUCKET_PASSWORD` resolution |
| [service-client-dispatch](features/service-client-dispatch/) | `newClient` / `getRepositories` / `getUsername` service-string dispatch |
| [gitlab-api-url-path-append](features/gitlab-api-url-path-append/) | `/api/v4/` auto-append for custom GitLab host URLs |
| [clone-pipeline-orchestration](features/clone-pipeline-orchestration/) | `handleGitRepositoryClone` — full clone operation sequencing |
| [gitlab-starred-repos-backup](features/gitlab-starred-repos-backup/) | GitLab `Starred` membership type via `ListProjectsOptions` |
| [migration-archive-http-download](features/migration-archive-http-download/) | `downloadMigrationArchive` — HTTP GET + `io.Copy` streaming to disk |
| [github-org-repo-listing](features/github-org-repo-listing/) | `getGithubOrgRepositories` — paginated org repo list for migration |
| [cross-service-repository-listing](features/cross-service-repository-listing/) | `getRepositories` dispatcher + unified `Repository` struct |
| [config-file-cli-flag-override-precedence](features/config-file-cli-flag-override-precedence/) | `buildConfig` merge: `cCtx.IsSet()` guards CLI-over-file override |
| [authenticated-username-api-lookup](features/authenticated-username-api-lookup/) | `getUsername` — per-service API call for authenticated user's login |
| [os-specific-config-dir-resolution](features/os-specific-config-dir-resolution/) | `os.UserConfigDir()` for XDG/macOS/Windows config path |
| [backup-error-non-fatal-continuation](features/backup-error-non-fatal-continuation/) | Per-repo errors logged and swallowed; run always exits 0 |
| [config-validate-token-env-check](features/config-validate-token-env-check/) | `handleValidateConfig` token env var presence checks per service |
| [github-admin-org-membership-filter](features/github-admin-org-membership-filter/) | `getGithubUserOwnedOrgs` — filter org memberships to `role=admin` |
| [config-file-defaults-mirroring-cli](features/config-file-defaults-mirroring-cli/) | `defaultFileConfig()` — template defaults that must mirror CLI `Value` fields |
| [backup-operation-mode-dispatch](features/backup-operation-mode-dispatch/) | `main.go:47–55` priority if/else: list-migrations > create-migration > clone |
| [runtime-config-validation](features/runtime-config-validation/) | `validateConfig` — service name and GitLab membership check on every run |

### Tier 4 — Platform & Integrations

| Feature | Summary |
|---|---|
| [ci-cd-release-pipeline](features/ci-cd-release-pipeline/) | GitHub Actions workflows, GoReleaser config, Dockerfile, Dependabot |

## Feature Status

All 44 documented features are **Live** (existing implemented code). The task counts below reflect improvement items in each feature's `tasks.md`. Features with 0 open checkbox tasks may still have prose improvement items in their `tasks.md`; see `docs/feature-status.md` for the full flat index.

| Feature | Tasks (done/total) | Open | Notes |
|---------|-------------------|------|-------|
| authenticated-username-api-lookup | — | 11 prose | Inverted guard, nil-deref, global username |
| backup-directory-auto-provisioning | 7/7 (100%) | 0 | Complete |
| backup-error-non-fatal-continuation | — | 10 prose | Exit-0 on failure, no error summary |
| backup-operation-mode-dispatch | — | 4 prose | Return values discarded in main.go |
| bitbucket-email-token-credential-fallback | 4/10 (40%) | 6 | Validate false-positive, no tests |
| bitbucket-workspace-auth | 7/13 (53%) | 6 | Missing validate check, no workspace tests |
| ci-cd-release-pipeline | — | 7 prose | Go version mismatch, CodeQL@v1 deprecated |
| clone-pipeline-orchestration | 7/10 (70%) | 3 | Inverted username guard, no handler test |
| concurrent-clone-worker-pool | 3/3 (100%) | 0 | Complete |
| config-file-cli-flag-override-precedence | 3/3 (100%) | 0 | Complete |
| config-file-defaults-mirroring-cli | — | 4 prose | loadConfigFile ignores defaultFileConfig |
| config-init-validate-commands | 4/11 (36%) | 7 | Silent fallback, double error output |
| config-validate-token-env-check | — | prose | BITBUCKET_EMAIL false-positive, dead var |
| cross-service-repository-listing | 3/3 (100%) | 0 | 18 improvements in context.md |
| existing-repo-update-strategy | 4/4 (100%) | 0 | Complete |
| forgejo-repo-backup | 3/3 (100%) | 0 | Complete |
| forgejo-repo-pagination | 6/11 (54%) | 5 | nil guard, no tests |
| git-availability-check | 3/3 (100%) | 0 | Complete |
| git-repository-clone-backup | 5/18 (27%) | 13 | Largest open backlog; HTTPS URL bug |
| github-admin-org-membership-filter | — | 16 prose | No pagination, nil Role deref |
| github-list-user-migrations | 3/3 (100%) | 0 | Complete |
| github-migration-creation-retry | 4/4 (100%) | 0 | Complete |
| github-migration-wait-and-download | 5/8 (62%) | 3 | Infinite poll, discarded errors |
| github-oauth-device-flow | 3/12 (25%) | 9 | No tests, hardcoded OAuth URLs |
| github-org-migration | 3/7 (42%) | 4 | Infinite poll, no retry |
| github-org-migration-auto-discovery | 3/3 (100%) | 0 | Complete |
| github-org-repo-listing | 5/8 (62%) | 3 | log.Fatal, no pagination |
| github-repo-type-filtering | 6/10 (60%) | 4 | No runtime validation |
| github-starred-repos-backup | 4/9 (44%) | 5 | Namespace whitelist silently ignored |
| github-user-migration | 5/5 (100%) | 0 | Complete |
| gitlab-api-url-path-append | 5/12 (41%) | 7 | Double-append risk, no sub-path test |
| gitlab-project-filtering | 5/9 (55%) | 4 | Visibility not validated in main flow |
| gitlab-starred-repos-backup | 5/5 (100%) | 0 | Complete |
| global-command-exec-injection | 5/12 (41%) | 7 | Missing test restores, no httpClient injection |
| known-services-default-hostname-registry | 6/6 (100%) | 0 | Complete |
| migration-archive-http-download | 5/5 (100%) | 0 | Complete |
| multi-service-custom-host | 5/9 (55%) | 4 | No Bitbucket custom-host test |
| os-keyring-token-storage | 4/11 (36%) | 7 | Silent error masking, no tests |
| os-specific-config-dir-resolution | — | 7 prose | Silent pathErr swallow, no tilde expansion |
| repo-namespace-directory-layout | 3/3 (100%) | 0 | Complete |
| runtime-config-validation | — | 6 prose | GitLab check not scoped, missing validations |
| service-client-dispatch | 4/4 (100%) | 0 | Complete |
| ssh-https-clone-url-selection | 6/12 (50%) | 6 | Inline duplicate, inverted guard |
| yaml-config-file | 3/10 (30%) | 7 | Missing test coverage for several paths |

## Known Cross-Cutting Issues

- **`useHTTPSClone` / `ignorePrivate` / `gitHostToken` / `gitHostUsername` are package-level globals**, not fields on `appConfig`. This makes the codebase non-reentrant and untestable without direct global mutation.
- **`log.Fatal` / `log.Fatalf` appear in listing functions, client constructors, and helpers** — all untestable and bypass deferred cleanup.
- **`ignorePrivate` is filtered at clone time** (inside goroutine), not at list time. Private repos are fetched from the API even when ignored.
- **Bitbucket workspace enumeration was removed by Atlassian** (CHANGE-2770/CHANGE-3022, April 2026). Users must set `BITBUCKET_WORKSPACES` manually; README and `.env.example` do not yet document this.
- **GitLab HTTPS clone URL bug**: `gitlab.go:59` passes `repo.WebURL` (web page) instead of `repo.HTTPURLToRepo`. HTTPS GitLab cloning silently fails.
- **Bitbucket pagination not implemented**: `getBitbucketRepositories` returns only the first API page; repos beyond the first 30 are silently lost.
- **GoReleaser Go version mismatch**: `goreleaser.yml` uses `go-version: 1.24`; `go.mod` and all other workflows use `1.25`.
- **`handleGithubListUserMigrations` and `handleGithubCreateUserMigration` return values discarded** in `main.go:48,50`; only the clone path propagates errors.
- **No non-zero exit code on per-repo backup failures**: `handleGitRepositoryClone` always returns `nil`; process exits 0 even if every clone fails.

## Notes

- `MaxConcurrentClones = 20` (`main.go:13`) is hardcoded and not configurable via flag or config file.
- Migration flags are intentionally excluded from the YAML config file (`config_file.go:36–37`).
- `github_list_user_migrations.go:23`: `// FIXME` — per-migration fetch errors silently skipped.
- `user_data.go:268`: `// TODO` — org repo type customisation not implemented.
- `user_data.go:227`: `DeleteGithubUserMigration` — dead code, no CLI wiring.
- No integration tests run in CI; `test/integration-test.sh` is manual-only.

## Changelog

- v1.0 (2026-06-01): **Initial master overview** — documented 44 features across 4 tiers; feature status table added with improvement task counts per feature; bootstrap discovery complete — checklist removed
