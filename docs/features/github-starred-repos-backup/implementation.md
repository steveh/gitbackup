# GitHub Starred Repos Backup - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

When `github.repoType` is set to `"starred"`, gitbackup backs up all repositories starred by the authenticated GitHub user instead of their owned or member repos. The feature uses the GitHub Activity API (`GET /user/starred`) via `client.Activity.ListStarred`, which returns a distinct type (`*github.StarredRepository`) from the standard repo listing endpoint. Pagination, fork filtering, and clone URL selection work identically to the owned/member paths. The namespace whitelist filter is silently not applied to starred repos — a latent bug.

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Provide a way to back up repositories the user has starred on GitHub, not just repos they own or belong to.

### Success Criteria
- [x] `--github.repoType starred` routes to the starred listing path
- [x] `github.repo_type: starred` in YAML config is accepted and validated
- [x] Paginated `Activity.ListStarred` fetches all starred repos
- [x] `--ignore-forks` filtering applies to starred repos
- [ ] Namespace whitelist applied to starred repos
- [ ] `ignoreFork=true` path tested
- [ ] Multi-page pagination tested

---

## Current Architecture

### Key Components

| File | Lines | Role |
|---|---|---|
| `github.go` | 10–22 | `getGithubRepositories`: entry point; dispatches to starred path when `githubRepoType == "starred"` |
| `github.go` | 65–102 | `getGithubStarredRepositories`: paginated `Activity.ListStarred` call |
| `repositories.go` | 40–81 | `getRepositories`: service dispatcher, calls `getGithubRepositories` |
| `git_repository_clone.go` | 32–44 | Passes `githubRepoType` into `getRepositories` |
| `config.go` | 14–15 | `appConfig` fields: `githubRepoType`, `githubNamespaceWhitelist` |
| `options.go` | 51–56 | CLI flag `--github.repoType` (accepts `all`, `owner`, `member`, `starred`) |
| `config_file.go` | 51–54 | `githubConfig.RepoType` YAML field |
| `config_file.go` | 75–78 | Default `RepoType = "all"` |
| `config_file.go` | 127–142 | `fileConfigToAppConfig`: copies YAML value → `appConfig.githubRepoType` |
| `config_file.go` | 186–190 | `handleValidateConfig`: validates `"starred"` as a legal value |
| `repositories_test.go` | 116–133 | `TestGetStarredGitHubRepositories`: sole test for this path |
| `helpers.go` | 67–75 | `contains`: used for namespace whitelist (not currently called for starred) |
| `helpers.go` | 78–83 | `getCloneURL`: SSH vs HTTPS selection, used by both listing paths |

### Data Flow

```
--github.repoType=starred  OR  github.repo_type: starred (YAML)
    |
    v
buildConfig() [options.go:115]  →  appConfig.githubRepoType = "starred"
    |
    v
handleGitRepositoryClone() [git_repository_clone.go:32]
    |
    v
getRepositories(..., "starred", ...) [repositories.go:55]
    |
    v
getGithubRepositories(client, "starred", namespaceWhitelist, ignoreFork) [github.go:10]
    |
    |  githubRepoType == "starred"  →  true [github.go:20]
    v
getGithubStarredRepositories(ctx, client, ignoreFork) [github.go:65]
    |
    v
client.Activity.ListStarred(ctx, "", &options)
    |  paginated: options.ListOptions.Page = resp.NextPage until NextPage == 0
    v
[]*Repository  →  backUp() per repo [backup.go:33]
```

### Integration Points

- **Authentication:** Uses the same GitHub client constructed by `getOrCreateGitHubToken` / `getGithubClient`. No special auth for starred listing.
- **Clone flow:** `[]*Repository` flows into the standard `backUp` → `gitClone`/`gitPull` pipeline identically to owned repos.
- **Config validation:** `handleValidateConfig` accepts `"starred"` as valid at `config_file.go:186–190`.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

The entry-point function `getGithubRepositories` (`github.go:10`) performs an early return at line 20 when `githubRepoType == "starred"`, delegating to `getGithubStarredRepositories`. This avoids modifying the pagination loop for owned/member repos.

`getGithubStarredRepositories` (`github.go:65`) uses `client.Activity.ListStarred` with `github.ActivityListStarredOptions`. The API returns `[]*github.StarredRepository` (a wrapper type with a nested `.Repository` field), unlike `Repositories.List` which returns `[]*github.Repository` directly. The nil-check dereferencing pattern for `CloneURL` and `SSHURL` is duplicated verbatim from the owned path.

### Phase 2: Enhancements (COMPLETED)

- Fork filtering (`ignoreFork`) supported identically to owned path (`github.go:75`).
- HTTPS vs SSH clone URL selection via `getCloneURL` (`helpers.go:78`) applied consistently.
- `"starred"` accepted as a documented value in CLI flag usage string (`options.go:53`) and `handleValidateConfig` (`config_file.go:188`).

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: Early-Return Dispatch
**Context:** `getGithubRepositories` was already the entry point for all GitHub repo listing.
**Implementation:** A single `if githubRepoType == "starred"` at `github.go:20` delegates to the starred function and returns, bypassing the owned/member pagination loop entirely.
**Trade-offs:** Simple and self-contained; does not require changing the function signature. Downside: the two paths share no code, leading to duplication of pagination and URL-extraction logic.

### Decision 2: Separate SDK Method
**Context:** GitHub exposes starred repos through `Activity.ListStarred` (returns `StarredRepository`) rather than `Repositories.List` (returns `Repository`). These are distinct Go types.
**Implementation:** A dedicated function `getGithubStarredRepositories` handles the type differences.
**Trade-offs:** Correct and explicit; no type assertion needed. Duplicates the pagination boilerplate.

---

## Current State

### What's Working
- `--github.repoType starred` correctly routes to `Activity.ListStarred`
- Pagination works correctly (same `NextPage` loop pattern)
- Fork filtering applies correctly
- HTTPS / SSH clone URL selection applies correctly
- Config file (`github.repo_type: starred`) and validation both work

### Known Issues
- **Namespace whitelist silently ignored** (`github.go:78`): `namespace` is extracted but never checked against `githubNamespaceWhitelist`. Users who set both `repoType=starred` and `namespaceWhitelist` will get all starred repos regardless of namespace. Same parameter is passed into `getGithubStarredRepositories` but the function signature does not accept it — the whitelist is dropped at `github.go:21` before delegation.
- **Nil-pointer dereference risk** (`github.go:75`): `*star.Repository.Fork` will panic if the GitHub API returns a null `fork` field. In practice the field is always present, but it is a latent risk.

### Technical Debt
- Pagination boilerplate duplicated between `getGithubRepositories` and `getGithubStarredRepositories`
- URL extraction (nil-check + dereference for `CloneURL`/`SSHURL`) duplicated between the two functions
- Only one test (`TestGetStarredGitHubRepositories`, `repositories_test.go:116`); no fork-filter or pagination tests

---

## Future Enhancements

### High Priority
- [ ] Apply namespace whitelist to starred repos: pass `githubNamespaceWhitelist` into `getGithubStarredRepositories` and add the same `contains` check after extracting `namespace` (`github.go:78`)
- [ ] Add test for `ignoreFork=true` on the starred path
- [ ] Add nil-safety for `star.Repository.Fork` dereference (`github.go:75`)

### Medium Priority
- [ ] Add pagination test (two-page mock) for starred repos
- [ ] Extract shared pagination helper to remove boilerplate duplication
- [ ] Extract `cloneURLsFromRepo` helper to remove duplicated nil-check/dereference pattern

### Low Priority / Nice to Have
- [ ] Support starred repos for GitLab (`gitlab.go:27` already has a `Starred` flag path)

---

## Testing

### Current Coverage
- `repositories_test.go:116–133`: `TestGetStarredGitHubRepositories` — single-page, `ignoreFork=false`, no namespace whitelist

### Testing Gaps
- `ignoreFork=true` for starred repos
- Multi-page pagination for starred repos
- Starred + namespace whitelist (to confirm/surface the silent-ignore bug)
- HTTPS clone URL selection for starred repos

---

## Documentation

### Current Documentation
- CLI flag usage string (`options.go:53`): lists `starred` as a valid value
- `handleValidateConfig` (`config_file.go:188`): validates `starred`
- No README or user-facing docs specifically covering the starred backup mode

### Documentation Needs
- README example showing `github.repo_type: starred` config
- Note that namespace whitelist does not apply to starred repos (until bug is fixed)

---

## Dependencies

### External Dependencies
- `github.com/google/go-github/v34/github` — `Activity.ListStarred`, `ActivityListStarredOptions`, `StarredRepository`

### Internal Dependencies
- `getOrCreateGitHubToken` / GitHub client construction (`client.go`)
- `getCloneURL` (`helpers.go:78`)
- `contains` (`helpers.go:67`) — used for namespace whitelist (currently not called for starred path)
- `backUp` pipeline (`backup.go`)

---

## Notes

**Discovered Information:**
- `getGithubStarredRepositories` does not receive the `namespaceWhitelist` parameter — it is dropped at the dispatch point (`github.go:20–22`). This is the root cause of the silent-ignore bug.
- The `ActivityListStarredOptions` struct embeds `ListOptions` for pagination, same as `RepositoryListOptions`. The pattern is identical.
- GitLab already has a `Starred` membership type (`gitlab.go:27`), suggesting this was a deliberate cross-service feature addition.

**Retrospective Assessment:**
- The dispatch pattern is clean and low-risk.
- The namespace whitelist omission is the most impactful correctness issue.
- Test coverage for the non-default `ignoreFork=true` path is missing across the entire GitHub listing area, not just starred.

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature github-starred-repos-backup` to begin making improvements.*
