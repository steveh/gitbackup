# GitHub List User Migrations - Context & Decisions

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

- `github_list_user_migrations.go` — handler orchestrating list → detail → archive-check → print loop
- `user_data.go:183–218` — data helpers: `ListGithubUserMigrationsResult`, `getGithubUserMigrations`, `GetGithubUserMigration`
- `options.go:78–80, 180, 198` — flag definition and config population
- `config.go:19` — `githubListUserMigrations bool` field
- `main.go:47–49` — dispatch: list mode evaluated before create mode

---

## Important Decisions

**Migration flags are CLI-only** (`options.go:176`): all migration flags (including `--github.listUserMigrations`) bypass the config file merge and are always read directly from CLI args. `gitbackup.yml` cannot activate list-migrations mode.

**List dispatch takes precedence over create** (`main.go:47`): if both `--github.listUserMigrations` and `--github.createUserMigration` are set, list wins. This is undocumented.

**Two-call pattern** (`user_data.go:190, 214`): `ListUserMigrations` response lacks `CreatedAt`, so the handler makes a second per-migration call to `UserMigrationStatus` to retrieve it. The `State` captured in `ListGithubUserMigrationsResult` is never actually read by the handler — only the second call's `State` is used.

---

## Gotchas & Learnings

- **FIXME bug** (`github_list_user_migrations.go:21`): error message uses `%v` on `*m.ID` (prints the integer ID), not on `err`. The actual error is silently discarded. Silent `continue` means failed migrations are dropped from output with no aggregate count.
- **Archive URL check** (`github_list_user_migrations.go:27`): the returned URL string is intentionally discarded — only the presence of an error determines the display string. This is the only deliberate result-discard in the codebase (not a bug).
- **Unused parameter**: `c *appConfig` is passed to `handleGithubListUserMigrations` but never used inside it.
- **No pagination**: `ListUserMigrations` in go-github v34 takes no `ListOptions`; silently truncates for users with >100 migrations.

---

*This context file was created retrospectively by analyzing existing code.*
