# GitHub Migration Wait-and-Download — Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

When `--github.createUserMigration` is invoked with `--github.waitForUserMigration` (the default is `true`), the tool does not return after kicking off a migration. Instead it enters an async polling loop — checking the GitHub Migration API every 60 seconds until the export reaches state `"exported"` — then downloads the resulting pre-signed tar.gz archive to the local backup directory. The same wait-and-download path applies to each org migration triggered automatically after the user migration completes.

**Note:** This is a retrospective implementation plan created by analysing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals

- Wait for a GitHub migration export to finish before the process exits, so the backup directory contains the archive in one shot.
- Download both user-migration archives and per-org-migration archives to named files under `backupDir`.

### Success Criteria

- [x] Polls GitHub Migration API on 60-second interval until state is `"exported"` or `"failed"`
- [x] Downloads pre-signed archive URL via plain `http.Get` (no auth token needed)
- [x] Saves user archive as `backupDir/user-migration-<id>.tar.gz`
- [x] Saves org archive as `backupDir/<org>-migration-<id>.tar.gz`
- [x] Error returned on `"failed"` migration state
- [x] Retry wrapper around `StartUserMigration` API call
- [ ] Context-cancellation support in poll loop
- [ ] Configurable poll interval
- [ ] Configurable max wait / timeout
- [ ] Org archive download errors surfaced to caller

---

## Current Architecture

### Key Components

| File | Role |
|---|---|
| `github_create_user_migration.go` | Orchestrator: fetch repos → create migration → conditionally poll/download (user + org) |
| `user_data.go` | All Migration API calls: create, poll, archive download, helpers, dead code |
| `user_migration_test.go` | Unit tests for user migration polling and download |
| `user_org_migration_test.go` | Unit tests for org migration polling and download |
| `options.go:62–86` | CLI flag definitions (`github.waitForUserMigration`, etc.) |
| `config.go:13–20` | `appConfig` struct fields |
| `main.go:47–50` | Dispatch entry point to `handleGithubCreateUserMigration` |

### Data Flow

```
CLI: --github.createUserMigration [--github.waitForUserMigration]
  │
  └─ main.go:49 → handleGithubCreateUserMigration(client, c)
       │  [github_create_user_migration.go:9]
       │
       ├─ getRepositories(...)                        [returns []*Repository]
       │
       ├─ createGithubUserMigration(ctx, client, repos, retry, maxRetries)
       │    [user_data.go:49]
       │    Loop up to (1 + maxRetries) times:
       │      client.Migrations.StartUserMigration(ctx, repoPaths, &opts)
       │    Returns *github.UserMigration (contains .ID, .State)
       │
       ├─ if c.githubWaitForMigrationComplete:        [github_create_user_migration.go:35]
       │    migrationStatePollingDuration := 60 * time.Second  (hardcoded)
       │    downloadGithubUserMigrationData(ctx, client, backupDir, m.ID, 60s)
       │      [user_data.go:96]
       │      1. Initial status fetch: UserMigrationStatus(ctx, *id)
       │      2. Infinite for loop:
       │           switch *ms.State:
       │             "failed"   → return error
       │             "exported" → UserMigrationArchiveURL(ctx, *ms.ID)
       │                          → downloadMigrationArchive(url, filepath)
       │                          → return
       │             default    → log "Waiting...", sleep 60s, re-fetch status
       │
       │    Archive: backupDir/user-migration-<id>.tar.gz
       │
       ├─ getGithubUserOwnedOrgs(ctx, client)          [user_data.go:246]
       │    (admin-role orgs only, user_data.go:256)
       │
       └─ for each org:
            getGithubOrgRepositories(ctx, client, org) [user_data.go:263]
            createGithubOrgMigration(ctx, client, org, repos)  [user_data.go:80]
            if c.githubWaitForMigrationComplete:        [github_create_user_migration.go:66]
              downloadGithubOrgMigrationData(...)       [user_data.go:130]
              Archive: backupDir/<org>-migration-<id>.tar.gz
```

### Integration Points

- Shares `getRepositories` with the git-repository-clone-backup flow — fork/private filters apply to migration source lists too.
- `github.waitForUserMigration` defaults to `true` (`options.go:84–86`); the production cron (`backup.yml`) does not pass this flag explicitly so the default is load-bearing.
- All migration flags are intentionally excluded from YAML config (`config_file.go:36–37`) to prevent accidental triggering.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

- `createGithubUserMigration` (`user_data.go:49`): wraps `StartUserMigration` with a retry loop (default 5 retries, configurable via `--github.createUserMigrationRetryMax`).
- `downloadGithubUserMigrationData` (`user_data.go:96`): polls status, downloads archive via `downloadMigrationArchive`.
- `downloadMigrationArchive` (`user_data.go:163`): plain `http.Get` to pre-signed URL, streams to file via `io.Copy`.
- `createGithubOrgMigration` (`user_data.go:80`): `StartMigration` API call, no retry loop.
- `downloadGithubOrgMigrationData` (`user_data.go:130`): identical poll structure to user variant.

### Phase 2: Enhancements (COMPLETED)

- Org migration auto-discovery: after user migration, `getGithubUserOwnedOrgs` filters to admin-role memberships only; one org migration per org.
- Configurable retry count: `--github.createUserMigrationRetryMax` (default 5).

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements section.

---

## Key Technical Decisions

### Decision 1: Polling via infinite loop, 60-second fixed interval

**Context:** GitHub migrations are asynchronous and can take minutes to hours.
**Implementation:** `for { switch *ms.State { ... } }` with `time.Sleep(60s)`. No max iterations, no timeout.
**Trade-offs:** Simple to reason about; however, a stuck migration blocks the process indefinitely. Context cancellation is accepted as a parameter but is not used for loop exit.

### Decision 2: Migration flags are CLI-only, not in YAML config

**Context:** Config file is used for regular backup scheduling; migration is a one-shot operation.
**Implementation:** `config_file.go:36–37` explicitly skips migration flags. Comment at `options.go:176`.
**Trade-offs:** Prevents accidental migration trigger from cron; requires explicit CLI invocation.

### Decision 3: Pre-signed archive download requires no auth

**Implementation:** `downloadMigrationArchive` (`user_data.go:163`) uses plain `http.Get` without injecting the GitHub token. GitHub's `UserMigrationArchiveURL` returns a pre-signed S3 URL.
**Trade-offs:** Correct. No credentials in the download request.

---

## Current State

### What's Working

- User migration polling and download: full happy path tested.
- Org migration polling and download: full happy path tested.
- Retry wrapper around `StartUserMigration`.
- Org auto-discovery (admin-role filter).
- File naming convention: `user-migration-<id>.tar.gz` and `<org>-migration-<id>.tar.gz`.

### Known Issues

1. **Discarded org download error** (`github_create_user_migration.go:68`): return value of `downloadGithubOrgMigrationData` is not assigned. Org archive download failures are silently dropped.
2. **Nil-pointer panic in `createGithubOrgMigration`** (`user_data.go:87–93`): `defer resp.Body.Close()` executes before the `if err != nil` guard completes; if `resp == nil` on a transport-level failure, this panics. The user-migration variant at `user_data.go:71–74` correctly guards with `if resp != nil`.
3. **Infinite polling with no timeout** (`user_data.go:107`, `user_data.go:139`): a migration stuck in `exporting` blocks forever. Context cancellation is not propagated into `time.Sleep`.
4. **FIXME: silent error skip in list handler** (`github_list_user_migrations.go:21–23`): per-migration fetch errors log the migration ID, not the error value; execution continues silently.

### Technical Debt

- `ioutil.ReadAll` deprecated since Go 1.16; used at `user_data.go:72`, `user_data.go:90`, `user_data.go:238`. Replace with `io.ReadAll`.
- `DeleteGithubUserMigration` (`user_data.go:227–244`): dead code — no CLI wiring, no tests. Creates its own `github.Client` internally (unique in the codebase). Uses `panic(err)`. Should be wired to a flag or deleted.
- Hardcoded `LockRepositories: false` and `ExcludeAttachments: false` in migration options (`user_data.go:50–53`, `user_data.go:81–84`). Not configurable.
- `"exporting"` state is commented out as a known value (`user_data.go:23`) but falls through to the same `default` case as `"pending"`. No distinct handling.
- Org repo type filter `TODO` (`user_data.go:269`): `--github.repoType` has no effect on org migration source lists.

---

## Future Enhancements

### High Priority

- [ ] Fix discarded `downloadGithubOrgMigrationData` return value (`github_create_user_migration.go:68`) — log or propagate the error
- [ ] Fix nil-`resp` panic in `createGithubOrgMigration` (`user_data.go:87–93`) — mirror the guard at `user_data.go:71–74`
- [ ] Add poll timeout / max-iterations via a new flag (`--github.waitForUserMigrationTimeout`)

### Medium Priority

- [ ] Replace `ioutil.ReadAll` with `io.ReadAll` across `user_data.go`
- [ ] Fix FIXME error logging in `github_list_user_migrations.go:21–23`
- [ ] Propagate context cancellation into poll loop (`time.NewTimer` + `select ctx.Done()`)
- [ ] Expose polling interval as a flag (`--github.migrationPollInterval`)

### Low Priority / Nice to Have

- [ ] Expose `LockRepositories` and `ExcludeAttachments` as flags
- [ ] Implement or delete `DeleteGithubUserMigration` (`user_data.go:227–244`)
- [ ] Implement org repo type filter (`user_data.go:269`)

---

## Testing

### Current Coverage

`user_migration_test.go` and `user_org_migration_test.go` cover:

| Function | Scenarios |
|---|---|
| `createGithubUserMigration` | Exhausted retries; fail-once-then-succeed |
| `downloadGithubUserMigrationData` | `pending→failed`; `pending→exported` + archive fetch failure; full happy path (file written) |
| `getGithubUserOwnedOrgs` | No memberships; admin + member + maintainer (only admin returned) |
| `getGithubOrgRepositories` | Single repo, SSH URL |
| `createGithubOrgMigration` | Success path |
| `downloadGithubOrgMigrationData` | `pending→failed`; archive fetch failure; full happy path |

### Testing Gaps

- `handleGithubCreateUserMigration` — no integration-level test covering the full orchestration
- `handleGithubListUserMigrations` — zero coverage, including the FIXME error path
- `DeleteGithubUserMigration` — zero coverage (dead code)
- Nil-`resp` path in `createGithubOrgMigration` (transport-level failure)
- `"exporting"` intermediate state never exercised in any test
- Context cancellation mid-poll not tested

---

## Documentation

### Current Documentation

`README.md` describes the `--github.createUserMigration` flag in the usage section. No inline mention of the polling behaviour or archive file naming.

### Documentation Needs

- README: note that `--github.waitForUserMigration` (default `true`) means the process blocks until the export completes; warn about indefinite blocking.
- README: document archive file locations (`backupDir/user-migration-<id>.tar.gz`, `backupDir/<org>-migration-<id>.tar.gz`).

---

## Dependencies

### External Dependencies

- `github.com/google/go-github/v32` — `Migrations.StartUserMigration`, `Migrations.UserMigrationStatus`, `Migrations.UserMigrationArchiveURL`, `Migrations.StartMigration`
- `net/http` — archive download
- `io` / (deprecated) `io/ioutil` — response body reading

### Internal Dependencies

- `getRepositories` (repositories.go) — migration source repo list, shared with clone flow
- `appConfig` (`config.go`) — flag values (`githubWaitForMigrationComplete`, `githubCreateUserMigrationRetry`, etc.)
- `newClient` (`client.go`) — GitHub API client (except dead code `DeleteGithubUserMigration` which creates its own client)

---

## Notes

**Discovered Information:**
- The default of `githubWaitForMigrationComplete = true` is load-bearing for the production cron; the cron does not pass the flag explicitly.
- `"exporting"` is a known GitHub API state but is handled identically to `"pending"` — this is fine behaviourally but is a code clarity gap.
- All five migration-related flags are intentionally omitted from YAML config by design.

**Retrospective Assessment:**
- The happy path (poll → download) is well-tested and correct.
- The main production risk is the discarded org download error and the nil-panic in `createGithubOrgMigration`.
- The indefinite blocking is an operational risk that should be addressed with a timeout flag.

---

*This retrospective plan was created by analysing existing code. Use `/start-feature github-migration-wait-and-download` to begin making improvements.*
