# GitHub Org Migration - Context & Decisions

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
|------|------|
| `github_create_user_migration.go` | Orchestrator — enumerates orgs, calls create + download |
| `user_data.go:36–37` | `getLocalOrgMigrationFilepath` |
| `user_data.go:80–94` | `createGithubOrgMigration` |
| `user_data.go:130–160` | `downloadGithubOrgMigrationData` |
| `user_data.go:246–261` | `getGithubUserOwnedOrgs` |
| `user_data.go:263–292` | `getGithubOrgRepositories` |
| `user_org_migration_test.go` | 7 unit tests |

---

## Important Decisions

- **Bundled with user migration** — there is no `--github.createOrgMigration` flag. Org migration always co-runs with `--github.createUserMigration`. Any refactor to make it independent needs a new flag and a separate handler branch in `main.go`.
- **Admin-only** — `getGithubUserOwnedOrgs` filters to `role == admin`. Orgs where the user is a member or maintainer are skipped.
- **No retry** — `createGithubOrgMigration` makes one attempt; a transient API error calls `log.Fatalf`.
- **Shared helpers** — `downloadMigrationArchive`, `buildRepoPaths`, and the `migrationState*` sentinels are shared with the user migration path.

---

## Gotchas & Learnings

- `downloadGithubOrgMigrationData` return value is silently discarded at `github_create_user_migration.go:68`. A download failure will not surface as a fatal error.
- `downloadGithubOrgMigrationData` has no maximum poll count — it can loop indefinitely if GitHub never leaves the `pending`/`exporting` state.
- `getGithubOrgRepositories` reads `useHTTPSClone` as a package-level global, not a function parameter. Tests must set this global if they want to exercise the HTTPS URL path.
- `ioutil.ReadAll` used in `user_data.go:72,90` — deprecated since Go 1.16; replace with `io.ReadAll` when touching these functions.

---

*This context file was created retrospectively by analysing existing code.*
