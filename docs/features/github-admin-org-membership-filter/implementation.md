# github-admin-org-membership-filter — Implementation

## Purpose

Filters the authenticated user's GitHub organisation memberships to those where the user holds the `admin` role, then lists repositories for each qualifying org as input to the GitHub Migrations API.

## Call chain

```
main.go:49 → handleGithubCreateUserMigration
               ├─ getRepositories (user repos, line 10)
               └─ getGithubUserOwnedOrgs (line 48)
                    └─ getGithubOrgRepositories (per org, line 53)
```

This path is independent of `getRepositories` in the `handleGitRepositoryClone` path.

## Functions

### `getGithubUserOwnedOrgs` — `user_data.go:246–261`

```go
func getGithubUserOwnedOrgs(ctx context.Context, client interface{}) ([]*github.Organization, error)
```

Calls `Organizations.ListOrgMemberships` with `State: "active"` (`user_data.go:250–251`). Iterates results and appends `m.Organization` for each membership where `*m.Role == orgRoleAdmin` (`user_data.go:255–258`). Role constants:

| Variable | Value | File:line |
|---|---|---|
| `orgRoleAdmin` | `"admin"` | `user_data.go:29` |
| `orgRoleMember` | `"member"` | `user_data.go:27` |
| `orgRoleMaintainer` | `"maintainer"` | `user_data.go:28` |

`"maintainer"` is not returned by GitHub's `/user/memberships/orgs` endpoint. The actual third role is `"billing_manager"`.

No pagination. One API call returns at most 30 memberships (GitHub default page size). Users with more than 30 active memberships silently lose all orgs beyond the first page.

### `getGithubOrgRepositories` — `user_data.go:263–292`

```go
func getGithubOrgRepositories(ctx context.Context, client interface{}, o *github.Organization) ([]*Repository, error)
```

Calls `Repositories.ListByOrg` with an empty `github.RepositoryListByOrgOptions{}` (`user_data.go:269`) — the TODO comment acknowledges `githubRepoType` is not wired here. Paginated via `resp.NextPage` loop. Constructs `Repository` structs with `Namespace` from `strings.Split(*repo.FullName, "/")[0]` (`user_data.go:278`) and clone URL from an inline `useHTTPSClone` check (`user_data.go:279`).

## Global state

`useHTTPSClone *bool` (`main.go:18`) is read directly at `user_data.go:279`. It is set only inside `handleGitRepositoryClone` (`git_repository_clone.go:22`). In the migration path `handleGitRepositoryClone` is not called, so `useHTTPSClone` remains `nil`. The nil guard at `user_data.go:279` handles this, but the effect is that org repos always receive SSH clone URLs in the migration path regardless of `--use-https-clone`.

## Relationship to `githubNamespaceWhitelist`

`getGithubUserOwnedOrgs` and `getGithubOrgRepositories` receive no whitelist argument. `appConfig.githubNamespaceWhitelist` is applied inside `getGithubRepositories` for user repos (`github.go:37`) but has no effect on the org migration loop (`github_create_user_migration.go:48–76`).

## Caller — `handleGithubCreateUserMigration` — `github_create_user_migration.go:9`

Per-org error handling uses `log.Fatal` at lines 55 and 64, which terminates the process on any single org failure, leaving subsequent orgs unprocessed.

`downloadGithubOrgMigrationData` return value is discarded at `github_create_user_migration.go:68`.

## Bugs

| # | Location | Description |
|---|---|---|
| 1 | `user_data.go:250–251` | No pagination — users with >30 active org memberships lose all beyond page 1 |
| 2 | `user_data.go:256` | `*m.Role` nil dereference — no nil guard before pointer dereference |
| 3 | `github_create_user_migration.go:68` | `downloadGithubOrgMigrationData` error silently discarded |
| 4 | `github_create_user_migration.go:55,64` | `log.Fatal` on per-org error aborts all remaining orgs |
| 5 | `user_data.go:28` | `orgRoleMaintainer = "maintainer"` is not a real GitHub Memberships API role |
| 6 | `user_data.go:269` | `githubRepoType` not wired into `RepositoryListByOrgOptions` |
| 7 | `github_create_user_migration.go:48–76` | `githubNamespaceWhitelist` not applied to org migration loop |

## Test coverage

Tests in `user_org_migration_test.go`:

| Test | Covers |
|---|---|
| `TestGetUserOwnedOrganizationsNone` | Empty membership list |
| `TestGetUserOwnedOrganizations` | Admin/member/maintainer filtering |
| `TestGetGithubOrganizationRepositories` | Single-page org repo listing |

Missing: pagination for both functions, nil `Role` guard, `billing_manager` role, `Namespace` assertion in repo test, HTTPS URL path, whitelist non-interaction, `handleGithubCreateUserMigration` has no unit tests.
