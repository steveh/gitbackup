# Git Repository Clone Backup - Context & Decisions

**Last Updated:** 2026-05-31
**Current Phase:** Retrospective Documentation
**Status:** Documented (Existing Feature)

---

## Quick Status

**What's Done:**
- Feature fully implemented across all four services
- Retrospective documentation created

**What's Next:**
- Review known bugs before next feature work (see implementation.md)

**Blockers:**
- None

---

## Key Files

| File | Role |
|---|---|
| `git_repository_clone.go` | Concurrency dispatcher, semaphore, goroutine per repo |
| `backup.go` | Per-repo worker: clone, update, directory setup |
| `repositories.go` | Service dispatcher → `[]Repository` |
| `github.go` | GitHub listing (owned, starred, namespace-filtered) |
| `gitlab.go` | GitLab listing (visibility + membership) |
| `bitbucket.go` | Bitbucket listing (per workspace slug) |
| `forgejo.go` | Forgejo listing (user + starred, paginated) |
| `helpers.go` | `getCloneURL`, `getUsername` |
| `backup_test.go` | Unit tests for backup/update/setupBackupDir |
| `repositories_test.go` | Unit tests for all service listing functions |
| `test/integration-test.sh` | Manual integration tests (6 scenarios × 4 services) |

---

## Important Decisions

**Single `Repository` struct across all services:** All four listing functions normalise to `[]Repository`. Allows `backUp` to be service-agnostic. Each listing function handles service-specific field mapping.

**Token injection into git CLI arguments (`backup.go:90`):** `username:token@` embedded in the clone URL. Works without git credential helpers but token is visible in the process table and breaks for tokens containing `:` or `@`.

**`ignorePrivate` at clone time only:** Private repos are listed from the API, and already-cloned private repos continue to be updated. Filter is at `backup.go:77`. Correct fix: filter at each service's listing function.

**Semaphore via buffered channel:** `make(chan bool, 20)` in `git_repository_clone.go:25`. Simple, idiomatic. Limit hardcoded at `main.go:13`.

**`BITBUCKET_WORKSPACES` required since April 2026:** Atlassian removed the workspace enumeration API (CHANGE-2770/CHANGE-3022). Users must now supply workspace slugs manually via env var. Documented in `bitbucket.go:16–21` but not in `test/.env.example`.

---

## Gotchas & Learnings

- **Bitbucket pagination missing** (`bitbucket.go:35–58`): only first API page of repos per workspace is fetched. Workspaces with many repos silently drop excess repos. No test covers this.
- **GitLab HTTPS URL bug** (`gitlab.go:59`): `repo.WebURL` is used instead of `repo.HTTPURLToRepo`. GitLab web URLs and HTTP clone URLs differ (e.g., web URL has no `.git` suffix).
- **Clone errors suppressed** (`git_repository_clone.go:55–57`): errors are logged but not aggregated. Process exits 0 even if every clone fails.
- **`gitHostUsername` / `gitHostToken` are globals** set as side effects in client constructors. `backUp` reads them directly rather than via parameters — implicit coupling between `client.go` and `backup.go`.
- **`buildRepoPaths` tests in `bitbucket_test.go`** (`bitbucket_test.go:74–96`): the function is defined in `user_data.go`. All files are `package main` so it compiles, but the placement is misleading.
- **`getUsername` called unconditionally** (`helpers.go:14–53`): makes an API call to fetch the authenticated username even when HTTPS clone is not requested.

---

*This context file was created retrospectively by analyzing existing code.*
