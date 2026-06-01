# GitHub Migration Wait-and-Download — Context & Decisions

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

- `github_create_user_migration.go` — orchestrator (poll/download gated on `githubWaitForMigrationComplete`)
- `user_data.go` — all migration API calls, polling loop, archive download, helpers
- `user_migration_test.go` — user migration unit tests
- `user_org_migration_test.go` — org migration unit tests
- `options.go:62–86` — CLI flag definitions
- `config.go:13–20` — `appConfig` struct fields
- `main.go:47–50` — dispatch entry point

---

## Important Decisions

1. **Migration flags are CLI-only** — intentionally excluded from YAML config (`config_file.go:36–37`) to prevent accidental cron trigger.
2. **`--github.waitForUserMigration` defaults to `true`** — production cron relies on this default; do not change without updating `backup.yml`.
3. **Plain `http.Get` for archive download** — GitHub's `UserMigrationArchiveURL` returns a pre-signed URL; no auth token needed.
4. **Org migrations limited to admin-role orgs** — `member` and `maintainer` memberships are filtered out at `user_data.go:256`.

---

## Gotchas & Learnings

- `downloadGithubOrgMigrationData` return value is discarded at `github_create_user_migration.go:68` — org failures are silent.
- `createGithubOrgMigration` at `user_data.go:87–93` can nil-panic on transport-level errors (`resp == nil`). User variant is correctly guarded; org variant is not.
- Infinite polling loop at `user_data.go:107` / `user_data.go:139` — no timeout, no max iterations.
- Flag name mismatch: CLI flag `github.waitForUserMigration` maps to struct field `githubWaitForMigrationComplete` (`options.go:181`, `options.go:199`).

---

*This context file was created retrospectively by analysing existing code.*
