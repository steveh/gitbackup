# GitHub Org Migration Auto-Discovery - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

After creating a GitHub user migration, `gitbackup` automatically discovers every GitHub organisation where the authenticated user holds an `admin` role and triggers a separate org-level migration archive for each. This behaviour is unconditionally chained to the `--github.createUserMigration` flag — there is no independent flag to suppress it.

**Note:** This is a retrospective implementation plan created by analysing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals

- Ensure that org-owned repositories and associated non-git artefacts (issues, pull requests, wikis) are captured in addition to personal repositories whenever a GitHub user migration is run.
- Reuse the existing `--github.waitForUserMigration` flag to also wait-and-download each org migration archive.

### Success Criteria

- [x] All GitHub orgs where the user is an admin are discovered via the Memberships API
- [x] An org migration archive is created for each discovered org
- [x] Org archives are polled and downloaded when `--github.waitForUserMigration` is true
- [ ] Pagination beyond 30 org memberships is handled
- [ ] Org migration creation failures do not abort remaining orgs
- [ ] Org discovery can be independently disabled via a flag
- [ ] Org creation errors in `createGithubOrgMigration` do not panic on nil response
- [ ] Silent download error is surfaced to the caller

---

## Current Architecture

### Key Components

| File | Role |
|---|---|
| `github_create_user_migration.go` | Orchestration: calls user migration, then drives the org discovery + migration loop |
| `user_data.go:246–261` | `getGithubUserOwnedOrgs` — lists active admin org memberships |
| `user_data.go:80–93` | `createGithubOrgMigration` — posts `StartMigration` for a single org |
| `user_data.go:263–290` | `getGithubOrgRepositories` — paginates org repos for the migration payload |
| `user_data.go:130–162` | `downloadGithubOrgMigrationData` — polls org migration status and downloads the archive |
| `options.go` | Defines `githubCreateUserMigration`, `githubWaitForMigrationComplete`, retry flags |
| `config.go` | `appConfig` struct fields for the above |

### Data Flow

```
handleGithubCreateUserMigration
  │
  ├─ getRepositories(...)                  — personal repo list
  ├─ createGithubUserMigration(...)        — POST /user/migrations
  ├─ [if waitForMigration]
  │    downloadGithubUserMigrationData     — poll + download user archive
  │
  ├─ getGithubUserOwnedOrgs(ctx, client)   — GET /user/memberships/orgs (active, admin)
  └─ for each org:
       ├─ getGithubOrgRepositories(...)    — GET /orgs/{org}/repos (paginated)
       ├─ createGithubOrgMigration(...)    — POST /orgs/{org}/migrations
       └─ [if waitForMigration]
            downloadGithubOrgMigrationData — poll + download org archive
```

### Integration Points

- Requires a GitHub client with `admin:org` and `repo` OAuth scopes.
- Shares `--github.waitForUserMigration` flag with user migration download.
- Org repository listing reuses `getGithubOrgRepositories`, which also feeds `github-org-migration` standalone flow.
- Migration flags are CLI-only and cannot be set in `gitbackup.yml` (enforced in `options.go:176–181`).

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

Implemented in `github_create_user_migration.go` and `user_data.go`:

1. `getGithubUserOwnedOrgs` — calls `client.Organizations.ListOrgMemberships` with `State: "active"`, filters to `Role == "admin"`. Returns a `[]*github.Organization` slice.
2. For each org, calls `getGithubOrgRepositories` to paginate the org's repositories into the internal `[]*Repository` model.
3. Calls `createGithubOrgMigration` which posts `StartMigration` with hard-coded `LockRepositories: false` and `ExcludeAttachments: false`.
4. If `githubWaitForMigrationComplete` is set, calls `downloadGithubOrgMigrationData` which polls `MigrationStatus` every 60 seconds until `exported`, then downloads the archive.

### Phase 2: Enhancements (COMPLETED)

None identified beyond Phase 1 baseline.

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: Unconditional Coupling to User Migration Flag
**Context:** Org discovery runs whenever `--github.createUserMigration` is set.
**Implementation:** No conditional or separate flag in `github_create_user_migration.go`.
**Trade-offs:** Simple to use; but forces users who want only user migration (or only org migration) to accept both, and org discovery failures abort the process.

### Decision 2: Admin-Only Org Filter
**Context:** `getGithubUserOwnedOrgs` filters for `Role == "admin"`.
**Implementation:** `user_data.go:255–259`.
**Trade-offs:** Avoids attempting migrations on orgs where the user lacks permission; but silently skips orgs where the user is only a member, with no log message.

### Decision 3: Hard-Coded Migration Options
**Context:** `LockRepositories` and `ExcludeAttachments` are hard-coded false.
**Implementation:** `user_data.go:83–88`.
**Trade-offs:** Zero configuration burden; but offers no way to lock repos during export or exclude attachments for smaller archives.

---

## Current State

### What's Working

- Active admin org membership discovery via GitHub Memberships API
- Org repository listing (paginated)
- Org migration archive creation
- Conditional polling and download when `--github.waitForUserMigration` is set
- Shared flag with user migration download

### Known Issues

1. **Nil pointer panic** (`user_data.go:88–92`): `defer resp.Body.Close()` inside `if err != nil` block — panics if `resp` is nil (network error before any HTTP response).
2. **Silent download failure** (`github_create_user_migration.go:68–75`): `downloadGithubOrgMigrationData` return value is discarded; download errors produce no log and no error.
3. **No pagination** (`user_data.go:251`): `ListOrgMemberships` is called once; users with >30 org memberships lose orgs silently.
4. **First org failure aborts all** (`github_create_user_migration.go:64`): `log.Fatalf` on org migration creation error — remaining orgs are never processed.
5. **No opt-out flag**: Cannot run user-only migration without also triggering org discovery.

### Technical Debt

- `ioutil` package used (`user_data.go:8`, `72`, `91`) — deprecated since Go 1.16; replace with `io`/`os`.
- `getGithubOrgRepositories` reads global `useHTTPSClone` variable rather than `appConfig` value.
- No retry logic for org migration creation (contrast with user migration which has a configurable retry loop).
- Hard-coded 60-second polling interval.
- `handleGithubCreateUserMigration` orchestration has no unit test; only the individual helpers are tested in `user_org_migration_test.go`.

---

## Future Enhancements

### High Priority

- [ ] Fix nil pointer panic in `createGithubOrgMigration` (`resp` nil-check before `defer resp.Body.Close()`)
- [ ] Surface `downloadGithubOrgMigrationData` error to caller (log + return, not silent discard)
- [ ] Add pagination to `getGithubUserOwnedOrgs` to handle >30 org memberships

### Medium Priority

- [ ] Add `--github.migrateOrgs` flag (default true) to allow opting out of org discovery
- [ ] Continue loop on org migration creation failure instead of `log.Fatalf`
- [ ] Add retry logic to `createGithubOrgMigration` consistent with `createGithubUserMigration`
- [ ] Replace `ioutil` with `io`/`os` equivalents

### Low Priority / Nice to Have

- [ ] Expose `LockRepositories` and `ExcludeAttachments` as flags
- [ ] Make polling interval configurable via flag
- [ ] Thread `appConfig.useHTTPSClone` into `getGithubOrgRepositories` instead of reading global
- [ ] Add test for `handleGithubCreateUserMigration` orchestration (mock dropped-error and fatal-on-failure scenarios)

---

## Testing

### Current Coverage

- `user_org_migration_test.go` tests individual helpers: `getGithubUserOwnedOrgs`, `getGithubOrgRepositories`, `createGithubOrgMigration`, `downloadGithubOrgMigrationData`.
- No test covers the orchestration in `handleGithubCreateUserMigration`.

### Testing Gaps

- `handleGithubCreateUserMigration` integration: dropped download error, `log.Fatalf` on creation error, org pagination.
- Nil-response panic path in `createGithubOrgMigration`.

---

## Documentation

### Current Documentation

- `README.md` mentions `--github.createUserMigration` flag but does not describe org auto-discovery behaviour.

### Documentation Needs

- README should describe that `--github.createUserMigration` also triggers org migrations for all admin orgs.
- Should note `admin:org` scope requirement.

---

## Dependencies

### External Dependencies

- `google/go-github/v32` — `Organizations.ListOrgMemberships`, `Migrations.StartMigration`, `Migrations.MigrationStatus`, `Migrations.MigrationArchiveURL`

### Internal Dependencies

- `github-user-migration` — runs first; org discovery is post-step
- `github-org-migration` — shares `createGithubOrgMigration` and `downloadGithubOrgMigrationData`
- `github-migration-wait-and-download` — shares flag and download mechanics
- `cross-service-repository-listing` — `getRepositories` called for personal repo list
- `github-org-repo-listing` — `getGithubOrgRepositories` shared function

---

## Notes

**Discovered Information:**
- Org discovery is always triggered alongside user migration — there is no independent entry point for "just org migration" from the CLI
- The `DeleteGithubUserMigration` function (`user_data.go:227`) exists but is unrelated to this feature and has no CLI wiring
- Migration options (lock, exclude attachments) cannot be set via `gitbackup.yml` by design (`config_file.go:36–37`)

**Retrospective Assessment:**
- Core happy-path works correctly for users with ≤30 admin orgs
- Error handling has multiple gaps that could leave users with partial/silent failures
- The coupling of org discovery to user migration creation is opaque — worth documenting in README

---

*This retrospective plan was created by analysing existing code. Use `/start-feature github-org-migration-auto-discovery` to begin making improvements.*
