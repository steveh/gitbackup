# GitHub Org Repo Listing - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

`getGithubOrgRepositories` (`user_data.go:263–292`) paginates through a GitHub organisation's repositories using `Repositories.ListByOrg`, selects SSH or HTTPS clone URL via the global `useHTTPSClone` flag, and maps each repo to the internal `Repository` struct with the org login as namespace. It is called once per admin org from the org-migration auto-discovery loop (`github_create_user_migration.go:53`) and feeds `buildRepoPaths` which constructs the repo-path list required by the GitHub Migrations API.

**Note:** This is a retrospective implementation plan created by analysing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals

- Enumerate all repositories for a given GitHub organisation across multiple pages.
- Select SSH or HTTPS clone URL based on the global `useHTTPSClone` preference.
- Return a `[]Repository` slice with `Name`, `Namespace`, `CloneURL`, and `Private` populated, ready for `buildRepoPaths` and `createGithubOrgMigration`.

### Success Criteria

- [x] Multi-page pagination via `resp.NextPage` loop
- [x] SSH / HTTPS URL selection via `useHTTPSClone` global
- [x] Namespace set from `repo.FullName` split
- [x] Basic test (`TestGetGithubOrganizationRepositories`)
- [ ] `getCloneURL` helper used instead of inline duplicate
- [ ] `repo.CloneURL` and `repo.SSHURL` nil-guarded before deref
- [ ] `useHTTPSClone` passed as parameter (not read from global)
- [ ] Multi-page pagination test
- [ ] HTTPS URL-selection test branch
- [ ] `Namespace` field asserted in tests
- [ ] `RepositoryListByOrgOptions.Type` configurable (// TODO line 268)

---

## Current Architecture

### Key Components

| File | Lines | Role |
|---|---|---|
| `user_data.go` | 263–292 | `getGithubOrgRepositories` — paginated org repo lister |
| `user_data.go` | 246–261 | `getGithubUserOwnedOrgs` — upstream caller; provides the org slice |
| `github_create_user_migration.go` | 48–56 | Calls `getGithubOrgRepositories` per admin org |
| `user_data.go` | 41–47 | `buildRepoPaths` — consumes the `Namespace`/`Name` fields |
| `helpers.go` | 77–83 | `getCloneURL` — shared URL-selection helper that this function duplicates inline |
| `repositories.go` | 31–36 | `Repository` struct definition |
| `user_org_migration_test.go` | 87–132 | `TestGetGithubOrganizationRepositories` |

### Data Flow

```
handleGithubCreateUserMigration (github_create_user_migration.go:9)
  └─ getGithubUserOwnedOrgs (user_data.go:246)   — lists admin orgs (not paginated)
       └─ for each org o:
            └─ getGithubOrgRepositories(ctx, client, o)   ← THIS FUNCTION
                 └─ Repositories.ListByOrg loop → []Repository
                      Namespace = strings.Split(*repo.FullName, "/")[0]
                      CloneURL  = *repo.SSHURL or *repo.CloneURL  (inline dup of getCloneURL)
            └─ createGithubOrgMigration(repos)
                 └─ buildRepoPaths → []"namespace/name"
                 └─ Migrations.StartMigration
```

### Integration Points

| Feature | Connection |
|---|---|
| `github-org-migration-auto-discovery` | Direct caller in `github_create_user_migration.go:53` |
| `github-admin-org-membership-filter` | Provides the `*github.Organization` input |
| `ssh-https-clone-url-selection` | Reads `useHTTPSClone` global; duplicates `getCloneURL` inline |
| `github-org-migration` | Consumes the returned `[]Repository` via `buildRepoPaths` |
| `cross-service-repository-listing` | Uses the same `Repository` struct |

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

Paginated `ListByOrg` call with `resp.NextPage == 0` break condition. Namespace derived from `repo.FullName`. SSH/HTTPS selection inlined. Error causes immediate return.

### Phase 2: Enhancements (COMPLETED — none)

No enhancements have been made since original implementation.

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements.

---

## Key Technical Decisions

### Decision 1: Inline URL selection instead of `getCloneURL`

**Context:** The same `useHTTPSClone` check appears in `helpers.go:77–83` as `getCloneURL`.

**Implementation:** `user_data.go:279–283` re-implements the condition directly.

**Trade-offs:** Introduces divergence risk. If the URL-selection logic changes (e.g. to support token injection for HTTPS), the inline copy would need a separate update.

### Decision 2: Namespace from `FullName` split

**Context:** `*o.Login` (the org slug used in the API call) is available, but namespace is derived from `*repo.FullName` split on `/`.

**Implementation:** `strings.Split(*repo.FullName, "/")[0]` at `user_data.go:278`.

**Trade-offs:** For org repos, `FullName[0]` and `o.Login` are always identical; the derivation is consistent with how `getGithubRepositories` handles the mixed personal+org user case. No practical risk, but the indirection is unnecessary for this function.

### Decision 3: `log.Fatal` on error in caller

**Context:** `handleGithubCreateUserMigration:54–56` calls `log.Fatal` if `getGithubOrgRepositories` returns an error.

**Implementation:** A single inaccessible org aborts the entire migration run, including all subsequent orgs.

**Trade-offs:** Simple; no risk of partial state. But destructive for users with a large number of admin orgs where one org is temporarily rate-limited or restricted.

---

## Current State

### What's Working

- Paginated listing collects all org repos correctly.
- Namespace is set correctly for migration path construction.
- One basic test exercises the happy path.

### Known Issues

1. **Inline duplicate of `getCloneURL`** (`user_data.go:279–283`) — divergence risk with `helpers.go:77–83`.
2. **No nil-guard on `repo.CloneURL`/`repo.SSHURL`** before deref — panics on disabled repos or edge API responses.
3. **No nil-guard on `resp` before `resp.NextPage`** — shared with `github.go`; panics if API returns error + nil response simultaneously.
4. **`RepositoryListByOrgOptions.Type` defaults to `""` (all)** — `// TODO` at line 268 notes this should be configurable.
5. **`log.Fatal` in caller aborts all subsequent orgs** — no skip-and-continue resilience.
6. **`getGithubUserOwnedOrgs` not paginated** — users with >30 admin orgs silently miss orgs beyond page 1.

### Technical Debt

- `ioutil.ReadAll` used elsewhere in `user_data.go` (lines 72, 90, 238) — deprecated since Go 1.16; unrelated but co-located.
- Global `useHTTPSClone` dependency prevents isolated unit testing.

---

## Future Enhancements

### High Priority

- [ ] Replace inline URL selection with `getCloneURL(helpers.go:78)` call — eliminates divergence
- [ ] Nil-guard `repo.CloneURL` and `repo.SSHURL` before deref (match `github.go:42–47` pattern)
- [ ] Nil-guard `resp` before `resp.NextPage` access

### Medium Priority

- [ ] Pass `useHTTPSClone bool` as a parameter instead of reading the global
- [ ] Add multi-page pagination test
- [ ] Add HTTPS URL-selection test branch
- [ ] Assert `Namespace` in `TestGetGithubOrganizationRepositories`
- [ ] Expose `RepositoryListByOrgOptions.Type` via config/flag (resolve `// TODO` at line 268)
- [ ] Paginate `getGithubUserOwnedOrgs` (`ListOrgMemberships`) — users with >30 admin orgs silently lose coverage

### Low Priority / Nice to Have

- [ ] Non-fatal skip-and-continue for per-org failures in `handleGithubCreateUserMigration:54–56`
- [ ] Replace `ioutil.ReadAll` → `io.ReadAll` across `user_data.go`

---

## Testing

### Current Coverage

- `TestGetGithubOrganizationRepositories` (`user_org_migration_test.go:87–132`) — single-page, one repo, asserts `Name` and `Private` only.

### Testing Gaps

- No multi-page pagination test.
- No HTTPS URL-selection test; SSH default is exercised but not asserted.
- `Namespace` field never asserted.
- No API-error return test.
- No nil URL-field test.

---

## Documentation

### Current Documentation

- No godoc comment on `getGithubOrgRepositories`.

### Documentation Needs

- Godoc comment explaining pagination, namespace derivation, and global dependency.
- README note that org repos are included in migration archives (the connection between this function and migration completeness).

---

## Dependencies

### External Dependencies

- `google.golang.org/go-github` — `Repositories.ListByOrg`, `RepositoryListByOrgOptions`

### Internal Dependencies

- `ssh-https-clone-url-selection` — `useHTTPSClone` global (`main.go:18`)
- `github-admin-org-membership-filter` — `getGithubUserOwnedOrgs` provides the `*github.Organization` input
- `github-org-migration` — consumes the `[]Repository` output via `buildRepoPaths`
- `cross-service-repository-listing` — `Repository` struct (`repositories.go:31–36`)

---

## Notes

**Discovered Information:**
- The `Namespace` field is load-bearing: `buildRepoPaths` constructs `"namespace/name"` strings that are sent directly to `Migrations.StartMigration`. An incorrect namespace would cause the migration to target wrong repos or fail with a 422.
- `getGithubUserOwnedOrgs` lacks pagination — this is the upstream bottleneck for large org portfolios; fixing `getGithubOrgRepositories` in isolation does not fully resolve the issue.

**Retrospective Assessment:**
- The function is correct for the common case (single-page, both URL fields populated).
- The inline URL-selection duplicate is the easiest fix with the highest maintainability benefit.
- The no-pagination bug in `getGithubUserOwnedOrgs` is the highest-impact runtime correctness issue.

---

*This retrospective plan was created by analysing existing code. Use `/start-feature github-org-repo-listing` to begin making improvements.*
