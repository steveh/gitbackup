# github-admin-org-membership-filter — Tasks

## Correctness

1. **Paginate `getGithubUserOwnedOrgs`** (`user_data.go:250–251`). Wrap `ListOrgMemberships` in a `NextPage` loop matching the pattern in `getGithubOrgRepositories` (`user_data.go:271–290`). Affects users with >30 active org memberships.

2. **Guard nil `m.Role`** (`user_data.go:256`). Change `*m.Role == orgRoleAdmin` to `m.Role != nil && *m.Role == orgRoleAdmin`.

3. **Capture `downloadGithubOrgMigrationData` error** (`github_create_user_migration.go:68`). Assign the returned error and log or propagate it; currently silently discarded.

4. **Replace per-org `log.Fatal` with continue** (`github_create_user_migration.go:55,64`). A transient API error for one org should not terminate the entire run. Log the error and continue to the next org.

5. **Correct `orgRoleMaintainer`** (`user_data.go:28`, `user_org_migration_test.go:62`). The value `"maintainer"` is not returned by GitHub's Memberships API. Replace the variable and its test usage with `"billing_manager"`, or add a comment explaining it is a placeholder for any non-admin role.

## Completeness

6. **Apply `githubNamespaceWhitelist` to org migration** (`github_create_user_migration.go:48–76`). Add a whitelist filter before processing each org, or document explicitly that the whitelist does not apply to org migrations.

7. **Wire `githubRepoType` into `getGithubOrgRepositories`** (`user_data.go:269`). Pass the value from `appConfig` into `RepositoryListByOrgOptions.Type` to resolve the existing TODO.

## Code quality

8. **Pass `useHTTPSClone` as a parameter to `getGithubOrgRepositories`** (`user_data.go:263`). Remove the direct global read at `user_data.go:279`. `handleGithubCreateUserMigration` already has `c *appConfig` available.

9. **Replace `ioutil.ReadAll` with `io.ReadAll`** (`user_data.go:72,90`). `ioutil` is deprecated since Go 1.16.

## Tests

10. Add multi-page test for `getGithubUserOwnedOrgs` — two-page mock, assert all admin orgs returned.
11. Add multi-page test for `getGithubOrgRepositories` — two-page mock.
12. Add nil `Role` test for `getGithubUserOwnedOrgs` — assert no panic.
13. Assert `Namespace` field in `TestGetGithubOrganizationRepositories` (`user_org_migration_test.go:126–131`).
14. Add HTTPS URL test for `getGithubOrgRepositories` — set `useHTTPSClone = true`, assert HTTPS clone URL.
15. Add `billing_manager` exclusion test to replace/supplement the `orgRoleMaintainer` case.
