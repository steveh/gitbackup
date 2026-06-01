# GitLab Starred Repos Backup - Context & Decisions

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

- `gitlab.go:18–71` — `getGitlabRepositories`: starred case within membership switch + shared pagination loop
- `options.go:95–100` — `--gitlab.projectMembershipType` flag (accepts `"starred"`)
- `config_file.go:56–59` — YAML: `gitlab.project_membership_type`
- `helpers.go:57–65` — `validGitlabProjectMembership` validator

---

## Important Decisions

**Shared function for all membership types:** The starred case is one branch inside `getGitlabRepositories` rather than a dedicated function (contrast: GitHub has `getGithubStarredRepositories`). This is a consequence of the GitLab API using a single `ListProjects` endpoint with query parameters.

**`ListProjects?starred=true` vs `ListUserStarredProjects`:** The SDK provides a dedicated `ListUserStarredProjects` endpoint but it is not used. Functionally equivalent, but the general endpoint entangles starred with the visibility filter.

---

## Gotchas & Learnings

- **Silent visibility cross-filter (high impact):** Default `--gitlab.projectVisibility` is `"internal"`. Users setting `projectMembershipType=starred` silently get only internal-visibility starred repos. Public starred repos (the common GitLab.com case) are excluded unless `--gitlab.projectVisibility=all` is also set. No warning is emitted.
- `"all"` membership type sets `Owned=true`, `Membership=true`, and `Starred=true` simultaneously — these are OR conditions per GitLab API docs.
- `boolTrue` local variable is required because Go does not permit `&true`.

---

*This context file was created retrospectively by analyzing existing code.*
