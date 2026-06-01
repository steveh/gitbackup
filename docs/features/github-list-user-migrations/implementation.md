# GitHub List User Migrations - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

`--github.listUserMigrations` is a read-only CLI mode that prints a table of existing GitHub user migration archives. For each migration it shows: ID, creation timestamp, state (`pending`/`exporting`/`exported`/`failed`), and archive availability. It is one of three mutually exclusive dispatch branches in `main.go`'s action handler.

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Allow users to inspect existing GitHub user migration archives without triggering a new migration.
- Surface archive availability so users know whether an archive can still be downloaded.

### Success Criteria
- [x] Flag `--github.listUserMigrations` dispatches to the list handler
- [x] Lists all user migrations via GitHub API
- [x] Fetches per-migration detail (CreatedAt, State)
- [x] Checks archive availability per migration
- [x] Prints human-readable table to stdout
- [ ] Error value surfaced in error message (FIXME: prints ID instead)
- [ ] Aggregate failure count reported when individual fetches fail
- [ ] Test coverage for handler and helper functions

---

## Current Architecture

### Key Components

| File | Role |
|---|---|
| `main.go:47–49` | Dispatch: checks `c.githubListUserMigrations`, calls handler |
| `github_list_user_migrations.go` | Handler: orchestrates list → detail → archive-check → print loop |
| `user_data.go:183–218` | Data layer: `ListGithubUserMigrationsResult`, `getGithubUserMigrations`, `GetGithubUserMigration` |
| `options.go:78–80, 180, 198` | Flag definition and config population |
| `config.go:19` | `githubListUserMigrations bool` config field |

### Data Flow

```
CLI flag --github.listUserMigrations
    → main.go dispatch (line 47)
    → handleGithubListUserMigrations(client, c)
        → getGithubUserMigrations(client)          [GET /user/migrations]
            → []ListGithubUserMigrationsResult{GUID, ID, State}
        → for each migration:
            → GetGithubUserMigration(client, id)   [GET /user/migrations/{id}]
                → *github.UserMigration{CreatedAt, State, ...}
            → client.Migrations.UserMigrationArchiveURL(ctx, id)
                                                   [GET /user/migrations/{id}/archive]
                → "Available for Download" | "No Longer Available"
            → fmt.Printf(ID, CreatedAt, State, archiveStatus)
```

**Total API calls:** 1 + 2N for N migrations (one list + one status + one archive check per migration).

### Integration Points

- Uses `*github.Client` (go-github v34) exclusively; no other service clients.
- `*appConfig` is passed to the handler but never used (`github_list_user_migrations.go:11`).
- Migration flags are always read from CLI, not from config file (`options.go:176`); `gitbackup.yml` cannot trigger this mode.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

- CLI flag `--github.listUserMigrations` added to `options.go`.
- Dispatch branch added to `main.go` action handler (highest priority, evaluated before create).
- `handleGithubListUserMigrations` implemented in dedicated file.
- `getGithubUserMigrations` and `GetGithubUserMigration` helper functions in `user_data.go`.

### Phase 2: Archive Availability Check (COMPLETED)

- Per-migration call to `UserMigrationArchiveURL` added to determine whether the archive is still accessible.
- Graceful fallback: API error → display "No Longer Available" (contrast with the FIXME in the status fetch path).

### Phase 3: Potential Improvements (NOT STARTED)

- Fix error message to surface the actual error value.
- Eliminate redundant per-migration status re-fetch by including `CreatedAt` in the list response struct (or returning `[]*github.UserMigration` directly from `getGithubUserMigrations`).
- Add pagination if go-github ever exposes `ListOptions` for `ListUserMigrations`.
- Add unit tests for all three functions.
- Remove or use the unused `c *appConfig` parameter.

---

## Key Technical Decisions

### Decision 1: Two-Call Pattern (List + Per-Item Status)
**Context:** `ListUserMigrations` returns a partial object; `CreatedAt` is absent in the list response but required for display.
**Implementation:** `getGithubUserMigrations` maps results to `ListGithubUserMigrationsResult` (only GUID/ID/State), then the handler calls `GetGithubUserMigration` per item to retrieve `CreatedAt`.
**Trade-offs:** Adds N extra API calls. The intermediate struct retains `State` redundantly — it is never read from the struct; `mData.State` from the second call is used instead. The two-call pattern could be collapsed by storing `CreatedAt` in `ListGithubUserMigrationsResult` or returning `[]*github.UserMigration` directly.

### Decision 2: Migration Flags CLI-Only
**Context:** Migration operations are one-shot imperative actions; embedding them in a scheduled config file risks accidental re-triggering.
**Implementation:** `options.go:176` comment: "Migration flags are always from CLI (not in config file)". All migration flag reads use `cCtx.Bool(...)` unconditionally.
**Trade-offs:** Correct policy, but not documented in user-facing docs or `--help` output.

### Decision 3: Dispatch Priority Order
**Context:** List and create are mutually exclusive; no defined behaviour if both flags set simultaneously.
**Implementation:** `main.go:47` checks list before create. List wins.
**Trade-offs:** Undocumented; could confuse users who accidentally set both flags.

---

## Current State

### What's Working
- Flag dispatches correctly to the list handler.
- Lists all user migrations (up to API page limit).
- Archive availability check works with graceful fallback.
- Output is human-readable.

### Known Issues
- `github_list_user_migrations.go:21`: Error message prints migration ID instead of error value (`fmt.Printf("Error getting migration data: %v", *m.ID)` — `err` is silently dropped).
- Silent `continue` on per-migration fetch failure gives no aggregate count of skipped migrations.
- No pagination on `ListUserMigrations`; truncates silently for users with >100 migrations.

### Technical Debt
- `ListGithubUserMigrationsResult.State` field is populated but never read; the handler uses `mData.State` from the second API call.
- `c *appConfig` parameter in `handleGithubListUserMigrations` is unused.
- Zero test coverage for `handleGithubListUserMigrations`, `getGithubUserMigrations`, `GetGithubUserMigration`.

---

## Future Enhancements

### High Priority
- [ ] Fix error message: `fmt.Printf("Error getting migration data for %v: %v\n", *m.ID, err)` (`github_list_user_migrations.go:21`)
- [ ] Add unit tests using `go-github-mock` (mock endpoints `GetUserMigrationsByMigrationId`, `GetUserMigrationsArchiveByMigrationId` already used in `user_migration_test.go`)

### Medium Priority
- [ ] Collapse two-call pattern: add `CreatedAt *github.Timestamp` to `ListGithubUserMigrationsResult` or return `[]*github.UserMigration` from `getGithubUserMigrations`; remove the per-item `GetGithubUserMigration` call
- [ ] Remove unused `c *appConfig` parameter from handler signature (or add a config-driven output format option to justify it)
- [ ] Document CLI-only migration flag policy in README / `--help` usage strings

### Low Priority / Nice to Have
- [ ] Add aggregate failure count line at end of output when any per-migration fetch fails
- [ ] Structured output option (JSON/CSV) for scripting use

---

## Testing

### Current Coverage
None. No test file covers any function in `github_list_user_migrations.go` or the list-related helpers in `user_data.go`.

### Testing Gaps
- `handleGithubListUserMigrations`: happy path (multiple migrations, mixed states), partial failure (one migration fetch fails → FIXME manifests), empty list.
- `getGithubUserMigrations`: success, API error.
- `GetGithubUserMigration`: success, API error.
- Archive unavailable path (verify "No Longer Available" string appears).

---

## Documentation

### Current Documentation
None beyond flag `--help` string (`"List available user migrations"`).

### Documentation Needs
- README: note that migration flags are CLI-only and cannot be set in `gitbackup.yml`.
- `--help` usage strings: clarify that list takes precedence over create if both flags are set.

---

## Dependencies

### External Dependencies
- `github.com/google/go-github/v34` — `Migrations.ListUserMigrations`, `Migrations.UserMigrationStatus`, `Migrations.UserMigrationArchiveURL`

### Internal Dependencies
- `client.go` — `getGithubClient()` for client construction
- `options.go` / `config.go` — flag and config plumbing
- `main.go` — dispatch ladder

---

## Notes

**Discovered Information:**
- The `ListGithubUserMigrationsResult` intermediate struct is vestigial — it captures `State` but the handler never reads it from the struct.
- The unused `c *appConfig` parameter suggests the handler was written with future config-driven behaviour in mind (e.g., output format selection) that was never implemented.
- `UserMigrationArchiveURL` is called purely for its error status; the URL string is discarded. This is the only place in the codebase where an API result value is intentionally thrown away rather than being a bug.

**Retrospective Assessment:**
- The feature is functionally correct for the common case (< 100 migrations, no individual status failures).
- The FIXME is a real user-facing bug: a failed status fetch produces a misleading message with no diagnostic value.
- The two-call pattern is an unnecessary complexity that could be simplified in a single refactor.

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature github-list-user-migrations` to begin making improvements.*
