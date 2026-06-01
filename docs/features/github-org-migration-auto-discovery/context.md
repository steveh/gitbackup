# GitHub Org Migration Auto-Discovery - Context & Decisions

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

| File | Role |
|---|---|
| `github_create_user_migration.go` | Orchestration entry point |
| `user_data.go:246–261` | `getGithubUserOwnedOrgs` |
| `user_data.go:80–93` | `createGithubOrgMigration` |
| `user_data.go:263–290` | `getGithubOrgRepositories` |
| `user_data.go:130–162` | `downloadGithubOrgMigrationData` |
| `options.go` | CLI flags |
| `config.go` | `appConfig` fields |

---

## Important Decisions

- Org discovery is unconditionally coupled to `--github.createUserMigration` — no separate opt-out flag exists.
- Only orgs where the user holds `admin` role are targeted. Member-only orgs are silently skipped.
- `LockRepositories` and `ExcludeAttachments` are hard-coded `false` in `createGithubOrgMigration`.
- Migration flags are CLI-only (not settable via `gitbackup.yml`) — enforced at `options.go:176–181`.

---

## Gotchas & Learnings

- `ListOrgMemberships` is called without pagination — users with >30 admin org memberships silently lose orgs.
- `defer resp.Body.Close()` in `createGithubOrgMigration` is inside the `if err != nil` block; a nil `resp` (network failure) will panic.
- `downloadGithubOrgMigrationData` return value is discarded in the orchestrator — download errors are completely silent.
- `log.Fatalf` on first org creation failure aborts all remaining orgs.
- `getGithubOrgRepositories` reads the package-level `useHTTPSClone` global rather than the `appConfig` value.

---

*This context file was created retrospectively by analysing existing code.*
