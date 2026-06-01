# GitHub Org Migration - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown (present in earliest available history)
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

Triggers and downloads GitHub organisation-level migration archives using the GitHub Migrations API. For every GitHub organisation in which the authenticated user holds the `admin` role, the feature enumerates all organisation repositories, starts a `StartMigration` job, then optionally polls until the archive is exported and downloads it as `{org}-migration-{id}.tar.gz` into the backup directory.

This is distinct from the user migration path: it uses `github.Migration` (not `github.UserMigration`), operates per-org, and runs as a secondary loop inside `handleGithubCreateUserMigration` — it is always triggered alongside a user migration, not independently.

**Note:** This is a retrospective implementation plan created by analysing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals

- Back up all repositories and associated metadata for GitHub organisations the user administers.
- Produce self-contained `.tar.gz` archives (GitHub Migration format) per org.

### Success Criteria

- [x] Enumerate orgs where user has `admin` role
- [x] List all repositories in each org (paginated, SSH or HTTPS clone URL)
- [x] Create org migration archive via GitHub Migrations API
- [x] Poll migration status until `exported` or `failed`
- [x] Download archive to `{backupDir}/{org}-migration-{id}.tar.gz`
- [x] Unit tests cover create, poll-failure, download-failure, and download-success paths
- [ ] Org migration triggerable independently of user migration
- [ ] Polling duration configurable (hardcoded to 60 s)
- [ ] Error from `downloadGithubOrgMigrationData` is not checked at call site (`github_create_user_migration.go:68`)
- [ ] `TODO` at `user_data.go:268`: org repo type customisation not implemented

---

## Current Architecture

### Key Components

| File | Role |
|------|------|
| `github_create_user_migration.go` | Orchestrator; calls org enumeration, per-org create, optional download |
| `user_data.go:36–37` | `getLocalOrgMigrationFilepath` — constructs local archive path |
| `user_data.go:80–94` | `createGithubOrgMigration` — calls `StartMigration` |
| `user_data.go:130–160` | `downloadGithubOrgMigrationData` — polls status, calls `downloadMigrationArchive` |
| `user_data.go:246–261` | `getGithubUserOwnedOrgs` — lists orgs where role == `admin` |
| `user_data.go:263–292` | `getGithubOrgRepositories` — paginates org repos, respects `useHTTPSClone` global |
| `user_org_migration_test.go` | Unit tests (4 test cases) |

### Data Flow

```
handleGithubCreateUserMigration
  └─ getGithubUserOwnedOrgs        (filter: role == admin)
       └─ for each org:
            getGithubOrgRepositories    (paginated; SSH or HTTPS URL)
            createGithubOrgMigration    (StartMigration API)
            [if waitForMigrationComplete]
              downloadGithubOrgMigrationData
                └─ poll MigrationStatus until exported/failed
                     MigrationArchiveURL → downloadMigrationArchive → disk
```

### Integration Points

- Triggered by `--github.createUserMigration` CLI flag (`main.go:49`).
- Shares `downloadMigrationArchive` helper with user migration path.
- Reads `useHTTPSClone` global (`main.go:18`) to decide SSH vs HTTPS repo URL.
- Shares `migrationStateFailed` / `migrationStateExported` sentinel vars with user migration.
- `githubWaitForMigrationComplete` flag (`--github.waitForUserMigration`) controls download for both user and org paths.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

- `getGithubUserOwnedOrgs`: calls `Organizations.ListOrgMemberships` with `state=active`, returns orgs where `role == admin`.
- `createGithubOrgMigration`: calls `Migrations.StartMigration` with `LockRepositories: false, ExcludeAttachments: false`. On error, reads and logs response body. No retry logic (contrast with user migration which has configurable retries).
- `getGithubOrgRepositories`: paginates `Repositories.ListByOrg`, builds `[]*Repository` slice with namespace derived from `FullName`, respects `useHTTPSClone` global.
- Archive naming: `{org}-migration-{id}.tar.gz` (distinct from user migration `user-migration-{id}.tar.gz`).

### Phase 2: Download + Poll (COMPLETED)

- `downloadGithubOrgMigrationData`: mirrors user migration download but uses `Migrations.MigrationStatus` / `Migrations.MigrationArchiveURL` (org-scoped API calls).
- Polling interval hardcoded to `60 * time.Second` (`github_create_user_migration.go:67`).
- No maximum poll count — can loop indefinitely if GitHub never transitions out of `pending`/`exporting`.

### Phase 3: Potential Improvements (NOT STARTED)

- Make org migration independently triggerable (own CLI flag).
- Configurable polling duration.
- Add retry logic for `createGithubOrgMigration` (user migration has it, org does not).
- Fix unchecked error from `downloadGithubOrgMigrationData` at `github_create_user_migration.go:68`.
- Implement `TODO` at `user_data.go:268`: expose org repo type filter (`all`/`public`/`private`/`forks`/`sources`/`member`).
- Replace `ioutil.ReadAll` with `io.ReadAll` (deprecated since Go 1.16).
- Add a maximum poll timeout to prevent infinite loops.

---

## Key Technical Decisions

### Decision 1: Org Migration Runs Inside User Migration Handler

**Context:** No separate CLI flag exists for org migration. It always co-executes with `--github.createUserMigration`.

**Implementation:** `github_create_user_migration.go:48–77` — after user migration is triggered, the handler iterates owned orgs unconditionally.

**Trade-offs:** Simpler orchestration but prevents triggering org migration alone or skipping it while running user migration.

### Decision 2: Admin-Only Org Filter

**Context:** Only orgs where the authenticated user is `admin` are migrated.

**Implementation:** `user_data.go:255–258` — filters `ListOrgMemberships` results to `role == orgRoleAdmin`.

**Trade-offs:** Conservative; avoids accidentally triggering migrations the user has no authority to initiate. `orgRoleMember` and `orgRoleMaintainer` are defined but unused in this path.

### Decision 3: No Retry for Org Migration Create

**Context:** User migration has configurable retry (`createGithubUserMigrationRetry` / `createUserMigrationRetryMax`). Org migration does not.

**Implementation:** `createGithubOrgMigration` makes a single API call and returns on error.

**Trade-offs:** Any transient API error aborts the entire run via `log.Fatalf`.

---

## Current State

### What's Working

- Enumerating admin-owned orgs and their repositories (paginated).
- Creating org migration archives via GitHub API.
- Polling and downloading archives when `--github.waitForUserMigration` is set.
- Four unit tests covering the core paths.

### Known Issues

1. **Unchecked error** — `downloadGithubOrgMigrationData` return value ignored at `github_create_user_migration.go:68`. A download failure is silently swallowed.
2. **Infinite poll loop** — no maximum wait time; if GitHub never exports, the process hangs forever.
3. **No retry on create** — unlike user migration, a single API error aborts via `log.Fatalf`.
4. **`ioutil` deprecation** — `user_data.go:72,90,238` uses deprecated `ioutil.ReadAll`.

### Technical Debt

- Org repo type filter (`user_data.go:268` `// TODO`) not implemented.
- Polling duration not user-configurable.
- Org migration not independently triggerable.
- `orgRoleAdmin` / `orgRoleMember` / `orgRoleMaintainer` defined as package-level vars at `user_data.go:27–29` but only `orgRoleAdmin` is used in this feature.

---

## Future Enhancements

### High Priority

- [ ] Fix unchecked error from `downloadGithubOrgMigrationData` (`github_create_user_migration.go:68`)
- [ ] Add maximum poll timeout to `downloadGithubOrgMigrationData`

### Medium Priority

- [ ] Add `--github.createOrgMigration` flag to allow triggering org migration independently
- [ ] Add retry logic for `createGithubOrgMigration` matching user migration retry pattern
- [ ] Implement org repo type filter (`user_data.go:268` TODO)

### Low Priority / Nice to Have

- [ ] Replace `ioutil.ReadAll` with `io.ReadAll` across `user_data.go`
- [ ] Make polling interval configurable via flag or config

---

## Testing

### Current Coverage

`user_org_migration_test.go` — 4 test cases:

| Test | What it covers |
|------|---------------|
| `TestGetUserOwnedOrganizationsNone` | Empty membership list → empty result |
| `TestGetUserOwnedOrganizations` | Admin org returned; member/maintainer orgs excluded |
| `TestGetGithubOrganizationRepositories` | Single org repo returned with correct name/privacy |
| `TestCreateGithubUserOrgMigration` | `StartMigration` API call succeeds |
| `TestDownloadGithubUserOrgMigrationDataFailed` | Poll detects `failed` state → error returned |
| `TestDownloadGithubUserOrgMigrationDataArchiveDownloadFail` | Archive HTTP download fails → error with prefix check |
| `TestDownloadGithubUserOrgMigrationDataArchiveDownload` | Full happy-path download to temp dir |

### Testing Gaps

- No test for `log.Fatalf` paths in `handleGithubCreateUserMigration` (error on org list or org repo list).
- No integration test exercising the full org migration CLI invocation.
- Unchecked error at `github_create_user_migration.go:68` is not exercised by any test.

---

## Documentation

### Current Documentation

None beyond code comments.

### Documentation Needs

- CLI reference for org migration flags.
- Explanation of why org migration is bundled with user migration.

---

## Dependencies

### External Dependencies

- `github.com/google/go-github/v34/github` — `Migrations.StartMigration`, `Migrations.MigrationStatus`, `Migrations.MigrationArchiveURL`, `Organizations.ListOrgMemberships`, `Repositories.ListByOrg`
- `github.com/migueleliasweb/go-github-mock` (test only)

### Internal Dependencies

- `downloadMigrationArchive` (`user_data.go:163`) — shared with user migration download path
- `useHTTPSClone` global (`main.go:18`) — controls SSH vs HTTPS repo URLs
- `githubWaitForMigrationComplete` config field — shared with user migration wait flag
- `buildRepoPaths` (`user_data.go:41`) — shared helper converting `[]*Repository` to `[]string`

---

## Notes

**Discovered Information:**
- Org migration is not independently triggerable; it is hardwired as a suffix to user migration.
- The `orgRoleMember` and `orgRoleMaintainer` constants are defined but not used in the org migration filter (`user_data.go:27–29`).
- `getGithubOrgRepositories` reads the `useHTTPSClone` package-level global directly rather than receiving it as a parameter — same pattern as the clone backup flow.

**Retrospective Assessment:**
- Test coverage is solid for the data-layer functions.
- The orchestration layer (`handleGithubCreateUserMigration`) has an unchecked error and is not unit-tested.
- Coupling org migration to the user migration flag is a usability gap.

---

*This retrospective plan was created by analysing existing code. Use `/start-feature github-org-migration` to begin making improvements.*
