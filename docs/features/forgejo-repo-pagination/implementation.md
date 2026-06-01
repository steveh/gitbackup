# Forgejo Repo Pagination - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

`paginateForgejoRepositories` (`forgejo.go:52–81`) is a higher-order paginator that accepts a `fetch(page int)` closure and drives a page loop until `resp.NextPage == 0`. It applies fork-filtering and SSH/HTTPS URL selection via `getCloneURL` before mapping results to the internal `Repository` struct. It is the only service in the codebase to extract pagination into a named, reusable function; the GitHub and GitLab service files inline equivalent loops directly.

**Note:** This is a retrospective implementation plan created by analysing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Eliminate duplicated pagination boilerplate for Forgejo's two repo-type paths (user and starred).
- Provide a clean closure interface so the paginator is agnostic to the specific API endpoint.

### Success Criteria
- [x] Single named paginator handles both `user` and `starred` repo types via closures
- [x] Fork-filtering applied inside the paginator
- [x] SSH/HTTPS URL selection via `getCloneURL`
- [x] `resp == nil` guard prevents nil-dereference on failed responses
- [ ] Unit tests for multi-page, empty, error, nil-resp, and fork-filter cases
- [ ] `repo.Owner` nil guard added
- [ ] Retry on transient errors

---

## Current Architecture

### Key Components

| File | Lines | Role |
|---|---|---|
| `forgejo.go` | 52–81 | `paginateForgejoRepositories` — paginator implementation |
| `forgejo.go` | 10–50 | `getForgejoRepositories` — dispatcher; only caller of the paginator |
| `forgejo.go` | 25–30 | Starred repos closure: `client.SearchRepos` with `StarredByUserID` |
| `forgejo.go` | 37–41 | User repos closure: `client.ListMyRepos` |
| `helpers.go` | 77–83 | `getCloneURL` — SSH/HTTPS URL selector called at `forgejo.go:67` |

### Data Flow

```
getForgejoRepositories(client, forgejoRepoType, ignoreFork)
  │
  ├── case "starred":
  │     client.GetMyUserInfo() → user.ID
  │     paginateForgejoRepositories(func(page) { client.SearchRepos(StarredByUserID=user.ID, Page=page) }, ignoreFork)
  │
  └── case "user"/"":
        paginateForgejoRepositories(func(page) { client.ListMyRepos(Page=page) }, ignoreFork)

paginateForgejoRepositories(fetch, ignoreFork):
  page = 1
  loop:
    results, resp, err = fetch(page)
    if err → return nil, err
    for each repo:
      if repo.Fork && ignoreFork → skip
      append Repository{CloneURL: getCloneURL(repo.CloneURL, repo.SSHURL), ...}
    if resp == nil || resp.NextPage == 0 → break
    page = resp.NextPage
  return repositories, nil
```

### Integration Points

- **`getCloneURL` (`helpers.go:77–83`):** Reads `useHTTPSClone *bool` package global. The paginator implicitly depends on this global being set before it runs (set at `git_repository_clone.go:22`).
- **`forgejo.Repository` SDK type:** Fields accessed: `.Fork` (bool, non-pointer), `.CloneURL`, `.SSHURL`, `.Name`, `.Private` (all strings/bool), `.Owner.UserName` (nested — no nil guard).
- **`Repository` struct:** Shared internal type produced by all four service listing functions.
- **`forgejo.Response`:** Only `.NextPage` is read; `resp == nil` is guarded at `forgejo.go:74`.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

- Extracted page loop into `paginateForgejoRepositories` with a `fetch` closure interface.
- `getForgejoRepositories` dispatches to the correct closure based on `forgejoRepoType`.
- Fork-filtering and struct mapping are consolidated inside the paginator.
- `resp.NextPage` drives termination; `resp == nil` is guarded.

### Phase 2: Enhancements (COMPLETED)

- `starred` path added: calls `client.GetMyUserInfo()` first to obtain user ID for `SearchRepos`.

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: Closure-Parameterised Paginator

**Context:** Forgejo has two distinct listing APIs (`ListMyRepos` and `SearchRepos`) with different option structs but identical response/pagination mechanics. Extracting pagination into a function that accepts a `fetch` closure avoids two separate inlined loops.

**Implementation:** `func paginateForgejoRepositories(fetch func(page int) ([]*forgejo.Repository, *forgejo.Response, error), ignoreFork bool)`.

**Trade-offs:** Clean abstraction, easy to test with mock closures. Differs from GitHub and GitLab which inline their loops — creates an inconsistency in the codebase that could confuse contributors.

### Decision 2: `resp.NextPage` as Termination Condition

**Context:** Forgejo SDK (`forgejo.Response.NextPage`) follows the same convention as GitHub and GitLab SDKs.

**Implementation:** `if resp == nil || resp.NextPage == 0 { break }`. Forgejo is the only service that nil-checks `resp` — the others access `resp.NextPage` directly.

### Decision 3: Extra `GetMyUserInfo` Call for Starred Path

**Context:** `client.SearchRepos` requires a numeric user ID (`StarredByUserID`) rather than accepting the authenticated user implicitly.

**Trade-offs:** One extra API call per starred backup run. No caching; if the same client is used for other calls, the result is fetched again.

---

## Current State

### What's Working
- Pagination is correct for both user and starred paths.
- Fork-filtering works; the Forgejo SDK exposes `.Fork` as a plain bool (not a pointer), so no nil-dereference risk on that field.
- `resp == nil` guard prevents panic if the API returns an error response object before pagination metadata.
- `getCloneURL` correctly selects SSH vs HTTPS.

### Known Issues

1. **`repo.Owner` nil guard missing** — `forgejo.go:69` accesses `repo.Owner.UserName` with no nil check. Orphaned or admin-scope repos could trigger a nil-pointer panic.

2. **No retry on transient errors** — any HTTP error from `fetch` returns immediately; partial results are discarded.

3. **No configurable page size** — `PageSize` is left at SDK default (~20). Large accounts may make many round-trips.

4. **Global dependency on `useHTTPSClone`** — the paginator cannot be unit-tested in isolation without mutating the package global.

5. **Zero test coverage** — `forgejo.go` has no associated `*_test.go`. The closure interface makes mocking straightforward.

### Technical Debt
- Inconsistency with GitHub/GitLab: they inline pagination; Forgejo extracts it. If GitHub gets a second repo-type path (as it already does for starred), the same closure pattern could eliminate its duplication.
- `GetMyUserInfo` for starred path is called on every run with no caching.

---

## Future Enhancements

### High Priority
- [ ] Add nil guard for `repo.Owner` at `forgejo.go:69`
- [ ] Add unit tests: multi-page collection, empty first page, error mid-pagination, nil resp, fork-filter on/off

### Medium Priority
- [ ] Add retry with backoff on transient errors inside the paginator
- [ ] Expose `PageSize` as a configurable option (CLI flag or config key)
- [ ] Consider applying the same closure-paginator pattern to GitHub's two inlined loops to eliminate duplication there

### Low Priority
- [ ] Cache `GetMyUserInfo` result to avoid repeated API calls if starred path is called multiple times

---

## Testing

### Current Coverage
- None. `forgejo.go` has no test file.

### Testing Gaps
- Multi-page collection (2+ pages)
- Empty result set on first page
- Error returned from `fetch` mid-pagination
- `resp == nil` branch
- `ignoreFork=true` filtering
- `repo.Owner == nil` panic case

---

## Documentation

### Current Documentation
- None beyond code comments.

### Documentation Needs
- Note in `forgejo-repo-backup` docs that pagination is handled by `paginateForgejoRepositories` and link here.

---

## Dependencies

### External Dependencies
- `codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2`: `forgejo.Repository`, `forgejo.Response`, `forgejo.SearchRepoOptions`, `forgejo.ListReposOptions`, `forgejo.ListOptions`

### Internal Dependencies
- `getCloneURL` (`helpers.go:77–83`) — reads `useHTTPSClone` global
- `Repository` struct (main package)

---

## Notes

**Discovered Information:**
- Forgejo is the only service to extract pagination into a reusable function. GitHub and GitLab inline their loops; Bitbucket does not paginate at all (single call).
- The `resp == nil` guard is also unique to Forgejo — the other services would panic if their SDK ever returned a nil response with a non-nil error.

**Retrospective Assessment:**
- The closure pattern is well-designed and easy to test. The absence of any tests is the most significant gap.
- Applying this pattern to GitHub's duplicate inlined loops would be a clean refactor but is out of scope here.

---

*This retrospective plan was created by analysing existing code. Use `/start-feature forgejo-repo-pagination` to begin making improvements.*
