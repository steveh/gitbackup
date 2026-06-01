# GitHub User Migration - Context & Decisions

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

- `github_create_user_migration.go` — orchestrator
- `github_list_user_migrations.go` — list handler (FIXME on line 23)
- `user_data.go` — all Migration API calls, polling, archive download, dead code
- `user_migration_test.go`, `user_org_migration_test.go` — unit tests
- `options.go:62–86` — flag definitions
- `config.go:13–20` — config struct fields
- `.github/workflows/backup.yml:23–27` — production cron invocation

---

## Important Decisions

- **Migration flags are CLI-only** (not in config file). Intentional per comment at `options.go:176`. Every invocation must pass flags explicitly.
- **`github.waitForUserMigration` defaults to `true`**. The production cron at `backup.yml:27` does not pass the flag explicitly; the default is load-bearing — if changed, the S3 upload step would receive no archives.
- **Org migrations cover only `admin`-role orgs** (`user_data.go:256`). `member` and `maintainer` orgs are excluded.

---

## Gotchas & Learnings

- The `downloadGithubOrgMigrationData` return value at `github_create_user_migration.go:68` is silently discarded. Org download failures produce no log output.
- `createGithubOrgMigration` (`user_data.go:89`): `defer resp.Body.Close()` is inside `if err != nil` with no nil-guard on `resp`. A network-level failure (where `resp == nil`) will panic.
- Both poll loops are infinite. A migration stuck in `exporting` on GitHub's side will block the process indefinitely.
- `DeleteGithubUserMigration` (`user_data.go:227`) is dead code. It is exported but not wired to any CLI flag. It creates its own `github.Client` internally (unique in this codebase) and uses `panic` on read error.
- Required GitHub token scopes: `user` and `admin:org`. These are not documented anywhere in the repo.

---

*This context file was created retrospectively by analyzing existing code.*
