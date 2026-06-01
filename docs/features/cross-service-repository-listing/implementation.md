# Cross-Service Repository Listing - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

`cross-service-repository-listing` is the abstraction layer that normalises repository data from four distinct Git hosting services (GitHub, GitLab, Bitbucket, Forgejo) into a single `[]*Repository` slice consumed by both the clone backup path and the GitHub migration creation path.

The layer consists of three pieces: the `Repository` struct (canonical repository model), the `getRepositories` dispatcher (routes to per-service listing functions by service string), and the per-service listing functions themselves (`getGithubRepositories`, `getGitlabRepositories`, `getBitbucketRepositories`, `getForgejoRepositories`).

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Provide a single caller-facing function (`getRepositories`) that returns a uniform `[]*Repository` regardless of service.
- Isolate per-service SDK types and API call patterns behind the dispatcher.
- Supply the `Namespace` field needed for both backup directory layout and GitHub Migrations API repository paths.

### Success Criteria
- [x] `Repository` struct with `CloneURL`, `Name`, `Namespace`, `Private` fields
- [x] Dispatcher routes to all four services
- [x] `ignoreFork` filtering applied per service
- [x] Both clone and migration callers use the same dispatcher
- [ ] Missing `default` case in dispatcher switch
- [ ] Bitbucket pagination implemented
- [ ] GitLab HTTPS clone URL corrected
- [ ] No `log.Fatalf` calls inside listing functions

---

## Current Architecture

### Key Components

| File | Role |
|---|---|
| `repositories.go` | `Repository` struct, `Response` struct (dead code), `getRepositories` dispatcher |
| `github.go` | `getGithubRepositories`, `getGithubStarredRepositories` |
| `gitlab.go` | `getGitlabRepositories` |
| `bitbucket.go` | `getBitbucketRepositories`, `extractBitbucketCloneURLs` |
| `forgejo.go` | `getForgejoRepositories`, `paginateForgejoRepositories` |
| `git_repository_clone.go:32` | Primary caller |
| `github_create_user_migration.go:10` | Secondary caller |
| `user_data.go:41` | `buildRepoPaths` — downstream consumer of `Namespace`/`Name` for migration API |

### Data Flow

```
appConfig fields
    └─► getRepositories(client, service, githubRepoType, namespaceWhitelist,
                         gitlabVisibility, gitlabMembershipType, ignoreFork, forgejoRepoType)
            ├─ "github"    → getGithubRepositories   → []*Repository
            ├─ "gitlab"    → getGitlabRepositories   → []*Repository
            ├─ "bitbucket" → getBitbucketRepositories → []*Repository
            └─ "forgejo"   → getForgejoRepositories  → []*Repository
                                                            │
                            ┌───────────────────────────────┘
                            ▼
              handleGitRepositoryClone  → backUp loop
              handleGithubCreateUserMigration → buildRepoPaths → StartUserMigration
```

`useHTTPSClone` is a package-level `*bool` global read by `getCloneURL` inside per-service functions. It must be set by the caller before invoking `getRepositories`. The clone path sets it; the migration path does not — so migration-path repositories always get SSH clone URLs.

### Integration Points

- **`appConfig`** (`config.go`): all service-specific filter fields are sourced from here by both callers.
- **`getCloneURL`** (`helpers.go:78`): global-state-dependent; reads `useHTTPSClone *bool`.
- **`buildRepoPaths`** (`user_data.go:41`): consumes `Repository.Namespace` and `Repository.Name` to produce paths for the GitHub Migrations API. A wrong `Namespace` produces a failed or misrouted migration.
- **`backUp`** (`backup.go`): consumes `Repository.CloneURL`, `Repository.Name`, `Repository.Namespace`, `Repository.Private`.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

- `Repository` struct defined in `repositories.go:31`.
- `getRepositories` switch dispatcher wiring all four services.
- Per-service functions mapping SDK types to `*Repository`.
- `ignoreFork` filtering delegated to each per-service function.
- `Namespace` extracted per service (string-split for GitHub/GitLab/Bitbucket; direct field for Forgejo).

### Phase 2: Enhancements (COMPLETED)

- Forgejo pagination abstracted into `paginateForgejoRepositories` generic helper.
- GitHub namespace whitelist filtering added inside `getGithubRepositories`.
- Bitbucket workspace-loop added to handle multi-workspace accounts (post-Atlassian CHANGE-2770/CHANGE-3022).
- `repositories_test.go` covering all four services via mock HTTP servers.

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: `interface{}` Client Parameter
**Context:** Four different SDK client types; no common interface.
**Implementation:** `client interface{}` with unchecked type assertions inside each switch case.
**Trade-offs:** No compile-time type safety; a mismatched service/client pair panics at runtime. Avoids the need for a service interface or wrapper type at the cost of safety.

### Decision 2: String-Based Service Dispatch
**Context:** Service is a CLI string flag (`--service`).
**Implementation:** `switch service { case "github": ... }` with no `default` case.
**Trade-offs:** Easy to add cases; no compile-time exhaustiveness. Missing `default` means unknown service returns `(nil, nil)` silently.

### Decision 3: Per-Service `ignoreFork` Application
**Context:** Fork detection fields differ per SDK.
**Implementation:** Each per-service function filters its own results inline.
**Trade-offs:** Correct per-service semantics; however, GitLab and Bitbucket use pointer-presence checks that produce false negatives when a parent repo has been deleted.

### Decision 4: Forgejo Generic Paginator
**Context:** Forgejo has a clean SDK with consistent pagination.
**Implementation:** `paginateForgejoRepositories` accepts a page-fetching closure, reducing boilerplate.
**Trade-offs:** Best pagination design in the codebase; not replicated for GitHub or GitLab which inline their pagination loops.

---

## Current State

### What's Working
- All four services return `[]*Repository` through a single call.
- Fork filtering functions for the common case (non-deleted parents).
- Namespace extraction is correct for GitHub, Bitbucket, and Forgejo.
- Test coverage for basic listing across all four services.
- Forgejo pagination is robust (nil `resp` guard present).

### Known Issues

1. **Missing `default` case** (`repositories.go:53`): Unknown service returns `(nil, nil)` with no error.
2. **GitLab HTTPS clone URL is wrong** (`gitlab.go:59`): `repo.WebURL` is the web page URL, not a clone endpoint. HTTPS cloning of GitLab repos fails silently (wrong URL used). Should be `repo.HTTPURLToRepo`.
3. **Bitbucket pagination unimplemented** (`bitbucket.go:37`): Only the first page of results is returned; repositories beyond page 1 are silently omitted.
4. **`useHTTPSClone` not set in migration path** (`github_create_user_migration.go`): Clone URLs for migration-path repositories are always SSH regardless of user configuration.
5. **Unchecked `.(string)` assertions in `extractBitbucketCloneURLs`** (`bitbucket.go:75, 79`): Panics if `href` is not a string.

### Technical Debt

1. **`log.Fatalf` on nil client** (`repositories.go:46`): Calls `os.Exit(1)`; untestable. Should return `error`.
2. **`log.Fatalf` in `getForgejoRepositories`** (`forgejo.go:20`): Same problem; untestable.
3. **`log.Fatalf` in `getBitbucketRepositories`** (`bitbucket.go:24`): Same problem; also reads `BITBUCKET_WORKSPACES` env var directly, bypassing `appConfig`.
4. **Unchecked type assertions on `client`** (`repositories.go:56–78`): Wrong service/client pair panics.
5. **Signature grows per service** (`repositories.go:40`): Eight parameters; adding a fifth service requires changing the signature and both call sites.
6. **`Response` struct is dead code** (`repositories.go:16`): Defined and documented but never used anywhere.
7. **GitLab nested namespace truncated** (`gitlab.go:58`): `strings.Split(repo.PathWithNamespace, "/")[0]` drops intermediate subgroup levels.
8. **GitLab fork detection weaker** (`gitlab.go:55`): `ForkedFromProject != nil` is false for forks whose parent was deleted.
9. **`buildRepoPaths` test in wrong file** (`bitbucket_test.go:74`): `buildRepoPaths` is in `user_data.go`; tests are in `bitbucket_test.go`.
10. **`interface{}` vs `any` inconsistency** across callers (`git_repository_clone.go:10` uses `any`; `github_create_user_migration.go:9` uses `interface{}`).

---

## Future Enhancements

### High Priority
- [ ] Add `default` case to `getRepositories` switch returning a descriptive error.
- [ ] Fix GitLab HTTPS clone URL: use `repo.HTTPURLToRepo` instead of `repo.WebURL`.
- [ ] Implement Bitbucket pagination loop in `getBitbucketRepositories`.
- [ ] Replace `log.Fatalf` in `repositories.go:46`, `forgejo.go:20`, `bitbucket.go:24` with proper `error` returns.

### Medium Priority
- [ ] Add checked type assertions (or a type-switch with error return) for the `client` parameter.
- [ ] Set `useHTTPSClone` global in `handleGithubCreateUserMigration` before calling `getRepositories`, or thread it through the function rather than using a global.
- [ ] Move `BITBUCKET_WORKSPACES` env-var read into `appConfig` (align with other service config).
- [ ] Add `default` error case and `ignoreFork` tests to `repositories_test.go`.

### Low Priority / Nice to Have
- [ ] Introduce a struct argument (e.g. `getRepositoryOptions`) or accept `*appConfig` directly to stop the per-service signature growth.
- [ ] Remove the dead `Response` struct from `repositories.go`.
- [ ] Define a `RepositoryLister` interface for per-service functions to enable compile-time exhaustiveness checking.
- [ ] Move `buildRepoPaths` tests to `user_data_test.go`.
- [ ] Unify `any` vs `interface{}` usage across callers.
- [ ] Document the false-negative case for GitLab/Bitbucket fork detection (deleted parent).

---

## Testing

### Current Coverage
- `repositories_test.go`: tests all four services through the dispatcher (basic listing, private repos, starred, namespace whitelist, multi-workspace Bitbucket, Forgejo starred).
- Uses mock HTTP servers for GitHub, GitLab, Bitbucket, Forgejo SDKs.

### Testing Gaps
- No test for unknown service string (missing `default` case).
- No test for `ignoreFork = true` for any service.
- No test for multi-page pagination (GitHub, GitLab, Forgejo).
- No test for `nil` client (the `log.Fatalf` path is untestable by design — must fix first).
- No test for GitLab HTTPS clone URL (would catch the `WebURL` bug).
- No test for `BITBUCKET_WORKSPACES` unset (the `log.Fatal` path is untestable by design).
- No test for nested GitLab namespace (subgroup project).

---

## Documentation

### Current Documentation
- No dedicated README or inline package docs beyond function-level comments.

### Documentation Needs
- Document the `useHTTPSClone` global precondition for callers of `getRepositories`.
- Document fork-detection limitations for GitLab and Bitbucket.
- Document that `Response` struct is unused/legacy.

---

## Dependencies

### External Dependencies
- `github.com/google/go-github/v34/github` — GitHub SDK
- `github.com/xanzy/go-gitlab` — GitLab SDK
- `github.com/ktrysmt/go-bitbucket` — Bitbucket SDK
- `codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2` — Forgejo SDK

### Internal Dependencies
- `helpers.go`: `getCloneURL` (reads `useHTTPSClone` global)
- `config.go`: `appConfig` struct (all filter fields sourced from here)
- `backup.go`: `backUp` (downstream consumer of `[]*Repository`)
- `user_data.go`: `buildRepoPaths` (consumes `Namespace`/`Name` for migration API)

---

## Notes

**Discovered Information:**
- The `Response` struct in `repositories.go:16` is dead code — it was likely intended for a unified pagination abstraction that was never implemented. All per-service functions use their own SDK response types for pagination.
- The global `useHTTPSClone *bool` is a significant hidden coupling between `handleGitRepositoryClone` and the per-service listing functions. The migration path's failure to set this global means HTTPS clone configuration is silently ignored for migrations.
- Forgejo has the most defensively written listing implementation (`paginateForgejoRepositories`, nil resp guard, `default` error case in internal switch). The other services predate this pattern.

**Retrospective Assessment:**
- The dispatcher is simple and works for the current four services, but will become unwieldy with more services.
- The GitLab HTTPS clone URL bug (`WebURL` vs `HTTPURLToRepo`) is the most impactful correctness issue — users on GitLab with `--use-https-clone` get wrong URLs silently.
- Bitbucket's missing pagination is the most impactful data-loss issue for large accounts.

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature cross-service-repository-listing` to begin making improvements.*
