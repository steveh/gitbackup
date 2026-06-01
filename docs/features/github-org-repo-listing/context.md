# GitHub Org Repo Listing - Context & Decisions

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

- `user_data.go:263–292` — `getGithubOrgRepositories` (core function)
- `user_data.go:246–261` — `getGithubUserOwnedOrgs` (upstream supplier of org list)
- `github_create_user_migration.go:48–56` — caller in org-migration loop
- `user_data.go:41–47` — `buildRepoPaths` (consumes output)
- `helpers.go:77–83` — `getCloneURL` (duplicated inline in this function)
- `repositories.go:31–36` — `Repository` struct
- `user_org_migration_test.go:87–132` — `TestGetGithubOrganizationRepositories`

---

## Important Decisions

**Inline URL selection:** `user_data.go:279–283` re-implements the `useHTTPSClone` check instead of calling `getCloneURL(helpers.go:78)`. Creates divergence risk.

**Namespace from FullName split:** `strings.Split(*repo.FullName, "/")[0]` — consistent with `getGithubRepositories` pattern; functionally equivalent to `*o.Login` for org repos.

**`log.Fatal` in caller:** A single org repo listing failure aborts all subsequent org migrations. No skip-and-continue.

---

## Gotchas & Learnings

- **`Namespace` is load-bearing:** `buildRepoPaths` uses it to construct `"namespace/name"` strings sent to the GitHub Migrations API. Wrong namespace = wrong or failed migration.
- **No nil-guard on `repo.CloneURL`/`repo.SSHURL`:** Direct deref at lines 280/282 — panics on disabled repos or edge API responses.
- **`getGithubUserOwnedOrgs` not paginated:** Users with >30 admin org memberships silently lose orgs beyond the first page.
- **`resp` not nil-checked before `resp.NextPage`:** Shared flaw with `github.go` paginators.

---

*This context file was created retrospectively by analysing existing code.*
