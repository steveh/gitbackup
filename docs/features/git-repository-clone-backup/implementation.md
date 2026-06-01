# Git Repository Clone Backup - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

The primary user-facing feature of `gitbackup`. Given a service, credentials, and a backup directory, it lists all repositories accessible to the authenticated user (across GitHub, GitLab, Bitbucket, or Forgejo), then clones any that are not yet present locally and updates those that are. Supports bare/mirror clones, SSH and HTTPS (with token injection), fork and private repo filtering, concurrent cloning, and automatic backup directory naming derived from the git host URL.

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Clone all user-accessible repositories from any supported service to a local directory
- Update (pull/remote update) already-cloned repositories on repeated runs
- Support bare/mirror clones for space-efficient storage
- Support HTTPS cloning for environments without SSH keys
- Filter forks and private repos by flag
- Work concurrently without overloading the system or the remote API

### Success Criteria
- [x] All four services implemented: GitHub, GitLab, Bitbucket, Forgejo
- [x] Clone and update paths implemented for both bare and normal modes
- [x] HTTPS with token injection implemented
- [x] Fork exclusion implemented for all four services
- [x] Private repo exclusion implemented (at clone time)
- [x] Concurrent cloning with semaphore (capped at 20)
- [x] Backup directory auto-named from git host URL
- [x] Comprehensive unit tests and integration test script
- [ ] Fix `ignorePrivate` to filter at list time, not clone time
- [ ] Fix Bitbucket missing pagination loop
- [ ] Fix `gitlab.go` using `WebURL` instead of `HTTPURLToRepo`
- [ ] URL-encode token in HTTPS clone URL (handles `:` and `@` in tokens)
- [ ] Make `MaxConcurrentClones` user-configurable

---

## Current Architecture

### Key Components

| File | Role |
|---|---|
| `main.go:35–57` | Root CLI action — calls `buildConfig`, `validateConfig`, then `handleGitRepositoryClone` |
| `git_repository_clone.go` | Top-level dispatcher: iterates repos, manages concurrency semaphore, goroutines |
| `repositories.go` | `getRepositories` — service dispatcher, returns `[]Repository` |
| `github.go` | GitHub repo listing (owned, starred, namespace-filtered) |
| `gitlab.go` | GitLab repo listing (by visibility + membership type) |
| `bitbucket.go` | Bitbucket repo listing (per workspace slug) |
| `forgejo.go` | Forgejo repo listing (owned + starred, paginated) |
| `backup.go` | Per-repo worker: `backUp`, `cloneNewRepo`, `updateExistingRepo`, `getRepoDir`, `setupBackupDir`, `checkGitAvailability` |
| `helpers.go` | `getCloneURL`, `getUsername`, `contains`, `validGitlabProjectMembership` |
| `backup_test.go` | Unit tests for `backUp`, `cloneNewRepo`, `updateExistingRepo`, `setupBackupDir`, `checkGitAvailability` |
| `repositories_test.go` | Unit tests for all four service listing functions |
| `test/integration-test.sh` | Manual end-to-end integration test (6 scenarios × 4 services) |

### Shared `Repository` Struct

All four service listing functions return `[]Repository` (defined in `repositories.go`). Fields used:
- `Name` — repository name (used in `getRepoDir`)
- `Namespace` — owner/org name (used in `getRepoDir` for path construction)
- `CloneURL` — SSH clone URL
- `Private` — boolean, used for `ignorePrivate` filter in `cloneNewRepo`
- `Fork` — boolean, used for `ignoreFork` filter in each service's listing loop

### Data Flow

```
main.go root action
  ├─ buildConfig (options.go:115) → appConfig
  ├─ validateConfig (options.go:212) → service + membership type check
  └─ handleGitRepositoryClone (git_repository_clone.go:15)
       ├─ checkGitAvailability (backup.go:136) → confirms `git` binary exists
       ├─ setupBackupDir (backup.go:104) → creates/verifies base backup directory
       ├─ getRepositories (repositories.go) → []Repository
       │     └─ dispatches to: getGithubRepositories / getGitlabRepositories /
       │                       getBitbucketRepositories / getForgejoRepositories
       └─ for each repo → goroutine (semaphore: MaxConcurrentClones=20)
             └─ backUp (backup.go:33)
                  ├─ getRepoDir → local path: <backupDir>/<host>/<namespace>/<name>[.git]
                  ├─ repo exists locally?
                  │     yes → updateExistingRepo: bare → git remote update --prune
                  │                               normal → git pull
                  └─ no → cloneNewRepo
                           ├─ ignorePrivate && repo.Private → skip
                           ├─ useHTTPSClone → inject username:token@ into URL
                           └─ bare → git clone --mirror
                              normal → git clone
```

### Backup Directory Naming (`setupBackupDir`, `backup.go:104`)

Base path: `<backupDir>/<parsed-host>/`. Examples:
- `github.com` service → `<backupDir>/github.com/`
- Custom `--githost.url https://github.example.com` → `<backupDir>/github.example.com/`
- Forgejo with no URL (default `codeberg.org`) → `<backupDir>/codeberg.org/`

Per-repo path: `<base>/<Namespace>/<Name>` or `<base>/<Namespace>/<Name>.git` (bare mode).

---

## Implementation Details

### Phase 1: Core Clone/Update (COMPLETED)

**`cloneNewRepo` (`backup.go:73–99`):**
- Skips if `ignorePrivate && repo.Private` (`backup.go:77–80`)
- Selects clone URL: `getCloneURL(repo, useHTTPSClone)` (`helpers.go:77`) — returns `repo.CloneURL` (SSH) or the HTTPS URL if available
- For HTTPS: injects `username:token@` into the URL at `backup.go:90` using global vars `gitHostUsername` and `gitHostToken`
- For bare: `git clone --mirror <url> <dir>`; for normal: `git clone <url> <dir>`

**`updateExistingRepo` (`backup.go:61–70`):**
- For bare: `git remote update --prune`
- For normal: `git pull`
- No `ignorePrivate` check — already-cloned private repos continue to be updated even when `--ignore-private` is set

**`getRepoDir` (`backup.go:50–58`):**
- Returns `filepath.Join(backupDir, repo.Namespace, repo.Name)` or `+ ".git"` for bare

### Phase 2: Service Listing (COMPLETED)

**GitHub (`github.go`):**
- `repoType="all"`: calls `client.Repositories.List(ctx, "", opts)` with pagination loop
- `repoType="starred"`: calls `client.Activity.ListStarred` with pagination
- `repoType="owner"` / `"member"`: passes as `Type` to `List` options
- Fork filter: skips if `repo.Fork != nil && *repo.Fork && ignoreFork` (`github.go:32–34`)
- Namespace whitelist: skips if `githubNamespaceWhitelist` non-empty and owner not in list (`github.go:37–39`)

**GitLab (`gitlab.go`):**
- Lists projects via `client.Projects.ListProjects` with `Visibility` and `MinAccessLevel` options
- Paginated with `NextPage` loop
- Fork filter: skips if `repo.ForkedFromProject != nil && ignoreFork` (`gitlab.go:55–57`)
- HTTPS clone URL: uses `repo.WebURL` (`gitlab.go:59`) — **bug**: should use `repo.HTTPURLToRepo`
- Namespace: only first segment of namespace path taken (`gitlab.go:58`) — subgroup projects with matching names collide

**Bitbucket (`bitbucket.go`):**
- Reads `BITBUCKET_WORKSPACES` env var (comma-separated workspace slugs) — **required** since Atlassian removed workspace enumeration API (April 2026, `bitbucket.go:16–21`)
- For each workspace: `client.Repositories.ListForAccount(opts)` — **no pagination loop** (`bitbucket.go:37`) — silently drops repos beyond first page
- Fork filter: skips if `repo.Parent != nil && ignoreFork` (`bitbucket.go:43–44`)
- Clone URL: takes first HTTPS URL from `repo.Links.Clone` array (`bitbucket.go:48–49`)

**Forgejo (`forgejo.go`):**
- `repoType="user"`: lists user's own repos via `client.ListMyRepos` with pagination (`forgejo.go:46–81`)
- `repoType="starred"`: fetches user ID first, then `client.SearchRepos` with `StarredByUserID` (`forgejo.go:16–35`)
- Fork filter: skips if `repo.Parent != nil && ignoreFork` (`forgejo.go:63–64`)
- HTTPS URL: `repo.CloneURL` (already HTTPS for Forgejo)

### Phase 3: Concurrency (COMPLETED)

`handleGitRepositoryClone` (`git_repository_clone.go:15`):
- `tokens := make(chan bool, MaxConcurrentClones)` — buffered channel semaphore (`git_repository_clone.go:25`)
- For each repo: goroutine acquires token before calling `backUp`, releases after
- `wg.Wait()` after all goroutines dispatched
- Clone errors are logged but not aggregated; function returns `nil` even on total failure (`git_repository_clone.go:55–57`)

`MaxConcurrentClones = 20` is a package-level constant in `main.go:13` — not configurable.

### Phase 4: Potential Improvements (NOT STARTED)

See Known Issues and Future Enhancements sections.

---

## Key Technical Decisions

### Decision 1: Single `Repository` struct across all services
All four service listing functions return `[]Repository`, normalising service-specific structs. Allows `backUp` to be service-agnostic.
**Trade-off:** Not all services provide the same fields (e.g., Forgejo's `CloneURL` is always HTTPS; Bitbucket's clone URL requires picking from an array). Each service listing function handles the normalisation.

### Decision 2: Token injection into git CLI arguments
HTTPS cloning injects `username:token@` directly into the URL passed to `git clone` (`backup.go:90`).
**Trade-off:** Works without requiring git credential helpers; however the token is visible in the OS process table and is not URL-encoded (breaks if the token contains `:` or `@`).

### Decision 3: `ignorePrivate` checked at clone time, not list time
Private repos are fetched from the API even when `--ignore-private` is set; they are skipped only in `cloneNewRepo` (`backup.go:77`).
**Trade-off:** Wasteful API calls; already-cloned private repos continue to be updated. The correct fix is to filter at the listing stage in each service's function.

### Decision 4: Semaphore via buffered channel
`tokens := make(chan bool, MaxConcurrentClones)` with goroutine-per-repo dispatch.
**Trade-off:** Simple and idiomatic Go. `MaxConcurrentClones=20` is hardcoded; no adaptive rate limiting.

---

## Current State

### What's Working
- All four services clone and update correctly in normal operation
- Bare/mirror mode works end-to-end
- HTTPS cloning works for tokens without special characters
- Fork exclusion works correctly at list time for all four services
- Concurrent cloning works with the 20-goroutine cap
- Integration test script covers 6 scenarios × 4 services

### Known Issues

**Functional bugs:**
1. **`ignorePrivate` not applied at list time** (`backup.go:77–80`): private repos are fetched from the API, and already-cloned private repos continue to be updated on repeat runs even with `--ignore-private` set
2. **`ignorePrivate && useHTTPSClone` guard has inverted condition** (`git_repository_clone.go:28`): the username requirement check fires when private repos are being ignored rather than when they need to be cloned
3. **Bitbucket pagination missing** (`bitbucket.go:35–58`): no pagination loop for workspace repositories; workspaces with more than the API page size silently drop repos beyond the first page

**Security:**
4. **Token visible in process table** (`backup.go:90`): token is injected into `git clone` arguments; visible to other processes via `ps`
5. **Token not URL-encoded** (`backup.go:90`): breaks if token contains `:` or `@`

**Correctness:**
6. **GitLab uses `WebURL` for HTTPS** (`gitlab.go:59`): should use `repo.HTTPURLToRepo`
7. **GitLab subgroup namespace collision** (`gitlab.go:58`): only first namespace segment used; projects in different subgroups with matching names collide in backup directory
8. **Clone errors not aggregated** (`git_repository_clone.go:55–57`): errors are logged but `handleGitRepositoryClone` always returns `nil`; the process exits 0 even on total failure
9. **Corrupt backup directory causes confusing error** (`backup.go:38`): an existing but corrupt directory produces an error rather than triggering a re-clone
10. **`getUsername` called unconditionally** (`helpers.go:14–53`): API call to fetch username even when HTTPS clone is not being used
11. **`buildRepoPaths` test in wrong file** (`bitbucket_test.go:74–96`): function lives in `user_data.go`; test file name misleads readers

### Technical Debt
- `MaxConcurrentClones=20` not user-configurable (`main.go:13`)
- `BITBUCKET_WORKSPACES` env var not documented in `test/.env.example` (Atlassian removed the enumeration API April 2026)

---

## Future Enhancements

### High Priority
- [ ] Filter private repos at list time in each service's listing function, not in `cloneNewRepo`
- [ ] Fix Bitbucket pagination loop in `getBitbucketRepositories` (`bitbucket.go:35–58`)
- [ ] Fix `gitlab.go:59`: use `repo.HTTPURLToRepo` instead of `repo.WebURL` for HTTPS clone URL
- [ ] URL-encode token in HTTPS clone URL to handle tokens with `:` or `@` (`backup.go:90`)
- [ ] Add `BITBUCKET_WORKSPACES` to `test/.env.example`

### Medium Priority
- [ ] Fix `git_repository_clone.go:28` inverted `ignorePrivate && useHTTPSClone` guard
- [ ] Aggregate clone errors and return non-zero exit code on any failure
- [ ] Make `MaxConcurrentClones` configurable via flag/config file
- [ ] Fix GitLab subgroup namespace collision (`gitlab.go:58`)

### Low Priority / Nice to Have
- [ ] Re-clone on corrupt backup directory instead of erroring (`backup.go:38`)
- [ ] Skip `getUsername` API call when not using HTTPS clone (`helpers.go:14–53`)
- [ ] Move `buildRepoPaths` tests to `user_data_test.go` (or create it) from `bitbucket_test.go`
- [ ] Expose clone errors per-repo in structured output (JSON flag)

---

## Testing

### Current Coverage

**Unit tests (`backup_test.go`):**
- `TestBackup` — verifies `cloneNewRepo` and `updateExistingRepo` are called correctly
- `TestBareBackup` — verifies bare clone and `remote update` paths
- `TestSetupBackupDir` — 12 table-driven cases covering GitHub, GitLab, Forgejo, custom URLs
- `TestCheckGitAvailability` — verifies `git` binary detection

**Unit tests (`repositories_test.go`):**
- GitHub: public repos, private repos, starred repos, namespace whitelist
- GitLab: all projects, private projects, starred projects
- Bitbucket: two-workspace listing
- Forgejo: user repos, starred repos

**Integration tests (`test/integration-test.sh`):**
- 6 scenarios per service (where applicable): fresh clone, re-run update, bare clone, ignore-private, fork present, ignore-fork
- Requires real API tokens; manual-only (not run in CI)

### Testing Gaps
- No test for `ignorePrivate` filter (should skip clone of new private repos)
- No test for HTTPS token injection path in `cloneNewRepo`
- No test for Bitbucket pagination (single-page only tested)
- No test for GitLab HTTPS URL selection bug (`WebURL` vs `HTTPURLToRepo`)
- No test for clone error aggregation / process exit code on failure
- No test for concurrent behaviour (`MaxConcurrentClones`)
- Integration tests not in CI

---

## Documentation

### Current Documentation
- `README.md` covers all flags, examples per service, Docker usage, and security note on HTTPS credential storage
- `test/INTEGRATION_TESTING.md` documents how to run integration tests locally

### Documentation Needs
- Document `BITBUCKET_WORKSPACES` env var requirement in `test/.env.example`
- Document that `ignorePrivate` does not filter already-cloned repos on repeat runs (current behaviour vs expectation)

---

## Dependencies

### External Dependencies
- `github.com/google/go-github/v34` — GitHub API client
- `github.com/xanzy/go-gitlab` — GitLab API client
- `github.com/ktrysmt/go-bitbucket` — Bitbucket API client
- `codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2` — Forgejo API client
- `github.com/spf13/afero` — filesystem abstraction used in tests

### Internal Dependencies
- `appConfig` (`config.go`) — all backup options from `buildConfig`
- `newClient` (`client.go`) — constructs service API client, called from each service listing function
- `getOrCreateGitHubToken` (`client.go:129`) — provides GitHub token for HTTPS URL injection

---

## Notes

**Discovered Information:**
- `buildRepoPaths` (`user_data.go:41`) is tested in `bitbucket_test.go` — an organisational accident since both files are in `package main`
- The `gitHostUsername` and `gitHostToken` globals (`git_repository_clone.go:22–23`) are set as side effects in service client constructors; `backUp` reads them directly rather than receiving them as parameters — creates implicit coupling
- Bitbucket workspace API removal (Atlassian CHANGE-2770/CHANGE-3022, April 2026) is documented in a code comment at `bitbucket.go:16–21` but not in user-facing docs or `test/.env.example`

**Retrospective Assessment:**
- The multi-service abstraction via `[]Repository` works well; the service listing functions are independently testable
- The concurrency model is correct but the hardcoded limit and suppressed errors reduce operational visibility
- The `ignorePrivate`-at-clone-time bug is the highest-impact correctness issue for users who rely on that flag

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature git-repository-clone-backup` to begin making improvements.*
