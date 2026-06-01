# Forgejo Repo Pagination - Context & Decisions

**Last Updated:** 2026-05-31
**Current Phase:** Retrospective Documentation
**Status:** Documented (Existing Feature)

---

## Quick Status

**What's Done:**
- Feature fully implemented (existing code)
- Retrospective documentation created

**What's Next:**
- Review for potential improvements (see implementation.md)

**Blockers:**
- None

---

## Key Files

- `forgejo.go:52–81` — `paginateForgejoRepositories` (paginator)
- `forgejo.go:10–50` — `getForgejoRepositories` (dispatcher / only caller)
- `forgejo.go:25–30` — starred repos closure call site
- `forgejo.go:37–41` — user repos closure call site
- `helpers.go:77–83` — `getCloneURL` (URL selector dependency)

---

## Important Decisions

**Closure-parameterised paginator:** The `fetch func(page int)` closure binds the API-specific call; the paginator owns the loop, fork-filter, and struct mapping. This is the only service in the codebase to do this — GitHub and GitLab inline their loops.

**`resp == nil` guard:** `forgejo.go:74` is the only pagination termination check in the codebase that nil-checks the response object before accessing `.NextPage`. Other services access `.NextPage` directly.

**Extra `GetMyUserInfo` for starred path:** The Forgejo SDK requires a numeric user ID for `SearchRepos(StarredByUserID=...)`. There is no way to pass "current user" implicitly, unlike `ListMyRepos`.

---

## Gotchas & Learnings

- `repo.Owner.UserName` at `forgejo.go:69` is accessed without a nil guard. Admin or orphaned repos could panic here.
- The paginator depends on the `useHTTPSClone` package global being set before it runs (`git_repository_clone.go:22`). Direct unit tests of the paginator must mutate the global.
- `PageSize` is left at the SDK default (typically 20). Accounts with many repos will make many API round-trips.
- Forgejo is the only service with zero test coverage. The closure interface makes mocking straightforward when tests are added.

---

*This context file was created retrospectively by analysing existing code.*
