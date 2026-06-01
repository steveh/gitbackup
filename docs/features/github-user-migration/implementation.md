# GitHub User Migration - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

Uses GitHub's [Migration API](https://docs.github.com/en/rest/migrations/users) to export full user and org data as `.tar.gz` archives. This is entirely separate from the `git-repository-clone-backup` path. It captures non-git artefacts (issues, pull requests, wikis, etc.) that a bare `git clone` cannot capture. Archives are downloaded to the standard backup directory (`~/.gitbackup/github.com/`) and are in production use via a daily cron in `.github/workflows/backup.yml`.

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Export authenticated GitHub user's repositories and associated data as a GitHub-hosted migration archive
- Export repositories for orgs where the user has `admin` role
- Download the resulting `.tar.gz` archive to the local backup directory

### Success Criteria
- [x] User migration creation with retry
- [x] Org migration creation (for admin-owned orgs)
- [x] Poll until archive is ready, then download
- [x] CLI flags to trigger create vs list mode
- [x] List existing migrations with state
- [ ] Per-migration fetch errors surfaced (FIXME: silently skipped)
- [ ] Org migration download failures surfaced (silently discarded)
- [ ] Configurable migration options (`LockRepositories`, `ExcludeAttachments`)
- [ ] Poll timeout / max iterations
- [ ] Org repo type filter (TODO at `user_data.go:268`)
- [ ] `DeleteGithubUserMigration` wired to CLI or removed

---

## Current Architecture

### Key Components

| File | Role |
|---|---|
| `main.go:47–50` | Dispatch: list → create → clone (mutually exclusive) |
| `github_create_user_migration.go` | Orchestrator: enumerate repos, create migration, poll, download (user + org) |
| `github_list_user_migrations.go` | List handler: print existing migration IDs, states, archive availability |
| `user_data.go` | All GitHub Migration API calls, polling loop, archive download, dead code |
| `options.go:62–86` | CLI flag definitions for five migration flags |
| `config.go:13–20` | `appConfig` fields for migration state |
| `.github/workflows/backup.yml:23–27` | Production cron invocation |

### Data Flow

```
CLI flags
  └─ main.go dispatch (line 47–50)
       ├─ handleGithubListUserMigrations
       │    └─ getGithubUserMigrations → GetGithubUserMigration (per item)
       │         FIXME: per-item errors silently skipped (line 23)
       └─ handleGithubCreateUserMigration
            ├─ getRepositories (reuses clone-path enumeration)
            ├─ createGithubUserMigration (with retry)
            │    └─ waitForMigrationComplete → downloadGithubUserMigrationData
            │         └─ downloadMigrationArchive → ~/.gitbackup/github.com/user-migration-<id>.tar.gz
            ├─ getGithubUserOwnedOrgs (admin role only)
            └─ for each org:
                 ├─ getGithubOrgRepositories
                 ├─ createGithubOrgMigration (no retry)
                 └─ waitForMigrationComplete → downloadGithubOrgMigrationData
                      BUG: return value discarded (line 68)
```

### Integration Points

- Reuses `getRepositories` from the clone path for user repo enumeration
- Writes archives to the same `backupDir` as clone output (`backup.go:104–134`)
- Migration flags are CLI-only; intentionally excluded from YAML config (`options.go:176`)
- GitHub token requires `user` and `admin:org` scopes

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

- `createGithubUserMigration` with retry (`user_data.go:49–78`): calls `StartUserMigration`, retries up to `defaultMaxUserMigrationRetry` (5) times, logs response body on failure
- `downloadGithubUserMigrationData` (`user_data.go:96–128`): polls `UserMigrationStatus` every 60 seconds; on `exported` fetches pre-signed archive URL and writes to disk
- `downloadMigrationArchive` (`user_data.go:162–180`): plain `http.Get` (no auth required; URL is pre-signed); streams to file
- CLI flags: `github.createUserMigration`, `github.waitForUserMigration`, `github.createUserMigrationRetry`, `github.createUserMigrationRetryMax`, `github.listUserMigrations`

### Phase 2: Org Migration (COMPLETED)

- `getGithubUserOwnedOrgs` (`user_data.go:246–261`): lists active org memberships, filters to `admin` role only
- `getGithubOrgRepositories` (`user_data.go:263–292`): paginates org repos; respects `useHTTPSClone` for URL format
- `createGithubOrgMigration` (`user_data.go:80–94`): single-attempt org migration creation
- `downloadGithubOrgMigrationData` (`user_data.go:130–160`): identical poll/download structure to user variant

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: Reuse `getRepositories` for user repo list
**Context:** The user migration needs the same repo list as the clone path.
**Implementation:** `handleGithubCreateUserMigration` calls `getRepositories` with the standard repo-filter args (`github_create_user_migration.go:10–19`).
**Trade-offs:** Consistent filtering, but couples migration to clone-path filtering logic; fork/private filters apply to migration source list too.

### Decision 2: Migration flags excluded from config file
**Context:** Migration is an infrequent manual/cron operation; separating from config avoids accidental triggering.
**Implementation:** `fileConfigToAppConfig` does not map migration flags; comment at `options.go:176` documents this as intentional.
**Trade-offs:** Every invocation (including the cron) must pass flags explicitly on the CLI.

### Decision 3: Polling with fixed 60-second interval, no timeout
**Context:** GitHub migration archives can take minutes to hours to prepare.
**Implementation:** `downloadGithubUserMigrationData` and `downloadGithubOrgMigrationData` sleep 60 seconds between status checks with no loop bound.
**Trade-offs:** Simple, but will block indefinitely if a migration gets stuck in `exporting`.

---

## Current State

### What's Working
- User migration creation with configurable retry
- Org migration for admin-owned orgs
- Archive download on completion
- Production daily cron in `backup.yml` (waits and downloads before S3 upload)
- Good unit test coverage for all lower-level functions

### Known Issues

1. **`github_list_user_migrations.go:22–23` (FIXME):** Per-migration fetch errors are silently skipped with `continue`. Output gives no indication a migration was omitted.
2. **`github_create_user_migration.go:68`:** `downloadGithubOrgMigrationData` return value discarded. Org download failures are invisible.
3. **`user_data.go:89` (potential nil dereference):** `createGithubOrgMigration` calls `defer resp.Body.Close()` inside `if err != nil`; if the network call fails with `resp == nil`, this panics.
4. **Infinite polling:** Both download functions have no maximum poll count or timeout.
5. **`ioutil` deprecation (`user_data.go:72,90,238`):** Uses `io/ioutil` which is deprecated since Go 1.16; should be `io.ReadAll`.

### Technical Debt

- `DeleteGithubUserMigration` (`user_data.go:227–244`): dead code; not wired to CLI; uses `panic`; inconsistent client creation; exported but unreachable. Should be wired or deleted.
- `getGithubOrgRepositories` (`user_data.go:268`): `github.RepositoryListByOrgOptions{}` is empty — org repo type filter not implemented; `--github.repoType` has no effect for org migrations.
- Hardcoded migration options: `LockRepositories: false` and `ExcludeAttachments: false` are not configurable.
- Polling interval (60 seconds) is hardcoded at each call site rather than a named constant.
- `handleGithubListUserMigrations` has no test coverage.

---

## Future Enhancements

### High Priority
- [ ] Fix `github_list_user_migrations.go:22–23`: surface per-migration errors to stderr instead of silently skipping
- [ ] Fix `github_create_user_migration.go:68`: propagate `downloadGithubOrgMigrationData` error
- [ ] Fix `user_data.go:89`: guard `defer resp.Body.Close()` against nil `resp`
- [ ] Add poll timeout / max iterations to both download functions

### Medium Priority
- [ ] Implement org repo type filter (`user_data.go:268`): pass `--github.repoType` through `RepositoryListByOrgOptions.Type`
- [ ] Wire or remove `DeleteGithubUserMigration`; replace `panic` with error return
- [ ] Replace `io/ioutil` with `io.ReadAll` throughout `user_data.go`
- [ ] Add test for `handleGithubListUserMigrations` including the error path

### Low Priority / Nice to Have
- [ ] Expose `LockRepositories` and `ExcludeAttachments` as CLI flags
- [ ] Extract polling interval to a named constant or flag
- [ ] Allow migration flags in config file (or document why they are excluded)

---

## Testing

### Current Coverage
- `user_migration_test.go`: retry exhaustion, retry-then-succeed, `pending→failed` state, archive download failure, full happy-path archive download
- `user_org_migration_test.go`: org membership filtering, org repo enumeration, org migration creation, `pending→failed`, archive download failure, full happy-path archive download

### Testing Gaps
- `handleGithubListUserMigrations` — zero coverage, including the FIXME error path
- `handleGithubCreateUserMigration` (orchestrator) — no integration-level test; only lower-level functions tested
- `DeleteGithubUserMigration` — zero coverage (dead code)
- Nil-`resp` path in `createGithubOrgMigration`

---

## Documentation

### Current Documentation
- CLI flags described in `--help` output via urfave/cli
- `.github/workflows/backup.yml` shows production usage

### Documentation Needs
- README section on migration mode vs clone mode
- Required GitHub token scopes (`user`, `admin:org`)
- Expected archive format and S3 storage layout

---

## Dependencies

### External Dependencies
- `github.com/google/go-github/v57` — GitHub Migration API (`UserMigrations`, `StartUserMigration`, `UserMigrationStatus`, `UserMigrationURL`, `StartOrganizationMigration`, etc.)
- Standard `net/http` for archive download

### Internal Dependencies
- `getRepositories` — clone-path repo enumeration (shared)
- `setupBackupDir` / `backupDir` — output directory (`backup.go:104–134`)
- `newClient` — GitHub API client factory (`client.go`)

---

## Notes

**Discovered Information:**
- Archives land in `~/.gitbackup/github.com/` as `user-migration-<id>.tar.gz` / `<org>-migration-<id>.tar.gz`
- The daily cron relies on `github.waitForUserMigration` defaulting to `true`; changing that default would break production
- `DeleteGithubUserMigration` creates its own `github.Client` internally — the only function in the codebase to do so — suggesting it was written independently and never integrated

**Retrospective Assessment:**
- Core happy path is solid and well-tested at the unit level
- Two silent-failure bugs (`FIXME` + discarded return value) reduce operational visibility
- Infinite polling is a real risk for long-running CI/cron jobs
- Dead code (`DeleteGithubUserMigration`) should be resolved before any refactor

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature github-user-migration` to begin making improvements.*
