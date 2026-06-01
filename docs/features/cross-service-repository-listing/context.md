# Cross-Service Repository Listing - Context & Decisions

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

- `repositories.go` — `Repository` struct, dead `Response` struct, `getRepositories` dispatcher
- `github.go` — `getGithubRepositories`, `getGithubStarredRepositories`
- `gitlab.go` — `getGitlabRepositories`
- `bitbucket.go` — `getBitbucketRepositories`, `extractBitbucketCloneURLs`
- `forgejo.go` — `getForgejoRepositories`, `paginateForgejoRepositories`
- `git_repository_clone.go:32` — primary caller
- `github_create_user_migration.go:10` — secondary caller
- `repositories_test.go` — dispatcher-level tests for all four services
- `user_data.go:41` — `buildRepoPaths` consumes `Namespace`/`Name` downstream

---

## Important Decisions

**String-based service dispatch:** `switch service { case "github": ... }` with no `default` case. Unknown service silently returns `(nil, nil)`.

**`interface{}` client with unchecked type assertions:** No service interface. A mismatched service/client pair panics at runtime.

**`ignoreFork` applied per-service:** Each listing function filters inline. GitLab and Bitbucket use pointer-presence checks that produce false negatives for forks whose parent was deleted.

**`useHTTPSClone` global precondition:** Per-service functions read a package-level `*bool useHTTPSClone` via `getCloneURL`. The migration path caller (`handleGithubCreateUserMigration`) does not set this global, so migration-path repos always get SSH clone URLs regardless of configuration.

---

## Gotchas & Learnings

- **GitLab HTTPS clone URL bug:** `gitlab.go:59` passes `repo.WebURL` (the web page URL) as the HTTPS clone URL. Should be `repo.HTTPURLToRepo`. HTTPS clones of GitLab repos fail silently with the wrong URL.
- **Bitbucket pagination missing:** `getBitbucketRepositories` fetches only one page. Large workspaces silently lose repositories beyond page 1.
- **`Response` struct is dead code:** `repositories.go:16` defines a `Response` struct that is never instantiated or returned anywhere.
- **`log.Fatalf` in listing functions:** `repositories.go:46`, `forgejo.go:20`, `bitbucket.go:24` call `os.Exit(1)` on error conditions, making those paths untestable without refactoring.
- **Forgejo is the best-implemented service:** `paginateForgejoRepositories` is a reusable generic paginator with a nil `resp` guard; the `default` error case in the Forgejo internal switch is the only such case in the codebase.

---

*This context file was created retrospectively by analyzing existing code.*
