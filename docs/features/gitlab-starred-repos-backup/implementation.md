# GitLab Starred Repos Backup - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

When `--gitlab.projectMembershipType=starred` is set, `getGitlabRepositories` adds `Starred=&true` to `ListProjectsOptions` before calling `GET /projects`. The starred path shares the same function body, API endpoint, and pagination loop as the other three GitLab membership types (`owner`, `member`, `all`). It is not separated into a dedicated function as the equivalent GitHub path is.

The most significant issue: the default `--gitlab.projectVisibility` is `"internal"`. A user running with membership type `"starred"` silently receives only internal-visibility starred repos, excluding public starred repos (the common case on GitLab.com) unless `--gitlab.projectVisibility=all` is also set.

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Back up GitLab repositories the authenticated user has starred via `--gitlab.projectMembershipType=starred`
- Accept configuration via CLI flag or YAML config file

### Success Criteria
- [x] `Starred=true` query parameter is sent to the GitLab API when membership type is `"starred"`
- [x] Results are paginated with `NextPage` cursor
- [x] `ignoreFork` is applied to starred repos
- [x] Validated by `validGitlabProjectMembership` (both CLI and YAML paths)
- [x] Basic test coverage (`TestGetStarredGitLabRepositories`)
- [ ] Silent visibility cross-filter documented or mitigated
- [ ] Pagination tested
- [ ] Visibility + starred combination tested

---

## Current Architecture

### Key Components

| File | Lines | Role |
|---|---|---|
| `gitlab.go` | 18 | `boolTrue` local variable (address taken for `*bool` fields) |
| `gitlab.go` | 22–33 | membership type `switch`: `"starred"` case sets `Starred=&boolTrue` |
| `gitlab.go` | 35–47 | visibility block (runs unconditionally after switch) |
| `gitlab.go` | 49–71 | shared pagination loop for all membership types |
| `options.go` | 95–100 | `--gitlab.projectMembershipType` flag definition |
| `config_file.go` | 56–59 | YAML mapping: `gitlab.project_membership_type` |
| `config.go` | 23–24 | `gitlabProjectMembershipType string` in `appConfig` |
| `helpers.go` | 57–65 | `validGitlabProjectMembership` validator (allowlist: `all`, `owner`, `member`, `starred`) |
| `options.go` | 217–219 | CLI validation call |
| `config_file.go` | 195–197 | YAML validation call |

### Data Flow

```
CLI/config: --gitlab.projectMembershipType=starred
  → buildConfig() → appConfig.gitlabProjectMembershipType = "starred"
  → validateConfig() → validGitlabProjectMembership("starred") → ok
  → newClient("gitlab", ...) → *gitlab.Client
  → getRepositories(client, "gitlab", ..., gitlabProjectMembershipType="starred", ...)
    → getGitlabRepositories(client, visibility, "starred", ignoreFork)
      → switch "starred": gitlabListOptions.Starred = &boolTrue
      → (visibility block runs unconditionally — default "internal" applies here)
      → for { client.Projects.ListProjects(&gitlabListOptions) ... NextPage }
      → returns []*Repository
```

### Integration Points

- **`getRepositories` dispatcher** (`repositories.go:62`): passes `gitlabProjectMembershipType` down
- **`getGitlabRepositories`** (`gitlab.go:20`): the single function handling all four GitLab membership types
- **`validGitlabProjectMembership`** (`helpers.go:57`): shared validator for CLI and YAML paths

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

The starred path is one of four `switch` cases inside `getGitlabRepositories`. It sets `Starred = &boolTrue` on the shared `ListProjectsOptions` struct. The same pagination loop handles all cases.

The `boolTrue` local variable (`gitlab.go:18`) is required because Go does not allow taking the address of a literal (`&true` is not valid). Its address is taken up to four times within the function (for `Owned`, `Membership`, and `Starred` fields across various cases).

### Phase 2: Validation (COMPLETED)

`validGitlabProjectMembership` (`helpers.go:57–65`) is an allowlist validator called from both the CLI path (`options.go:217`) and the YAML path (`config_file.go:195`). It returns `true` for `"starred"` and `false` for anything outside `["all", "owner", "member", "starred"]`.

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: Shared Function for All Membership Types
**Context:** The GitLab API uses `ListProjects` with query parameters for all membership types, including starred.
**Implementation:** One function, one `switch`, one API endpoint, one pagination loop.
**Trade-offs:** DRY but entangles starred with the visibility filter. GitHub separates starred into a dedicated function using a different API endpoint (`Activity.ListStarred`).

### Decision 2: `Starred` Field vs. Dedicated Endpoint
**Context:** The go-gitlab SDK also provides `ListUserStarredProjects(uid, opts)` — a semantically dedicated endpoint.
**Implementation:** `ListProjects` with `Starred=true` is used instead.
**Trade-offs:** Functionally equivalent per GitLab docs, but `ListUserStarredProjects` would make intent explicit. The current approach silently inherits the visibility cross-filter.

### Decision 3: `boolTrue` Local Variable
**Context:** `*bool` fields require a pointer to a `bool` value; `&true` is not valid Go.
**Implementation:** `var boolTrue bool = true` at the top of the function.
**Trade-offs:** Idiomatic but verbose. A package-level `boolPtr(b bool) *bool` helper would be cleaner and reusable.

---

## Current State

### What's Working
- `--gitlab.projectMembershipType=starred` correctly filters the GitLab API response to starred projects
- Pagination works via `NextPage` for large starred collections
- `ignoreFork` is applied (via `repo.ForkedFromProject != nil` check)
- Validated at both CLI and YAML config paths

### Known Issues
- **Silent visibility cross-filter:** default `--gitlab.projectVisibility=internal` silently excludes public and private starred repos. Users expecting all starred repos must also set `--gitlab.projectVisibility=all`.
- No warning or log when starred + non-all visibility are active simultaneously

### Technical Debt
- Starred path is not separated from other membership types — contrast with GitHub's `getGithubStarredRepositories`
- `ListUserStarredProjects` SDK endpoint not used; intent is less explicit
- `boolTrue` local variable instead of a pointer helper
- `"all"` membership type implicitly sets `Starred=true` alongside `Owned=true` and `Membership=true` — undocumented OR semantics
- No test for visibility + starred combination
- No pagination test for any GitLab membership type

---

## Future Enhancements

### High Priority
- [ ] Warn (log.Println) when `projectMembershipType=starred` and `projectVisibility` is not `"all"` — the silent exclusion of public starred repos is a user-visible bug
- [ ] Add test for `starred` + non-all visibility to document/verify the cross-filter behaviour

### Medium Priority
- [ ] Consider switching to `client.Projects.ListUserStarredProjects` for the starred case to make intent explicit and decouple from the visibility filter
- [ ] Add pagination test for GitLab membership types (at minimum starred + owner)
- [ ] Extract `boolPtr` helper at package level

### Low Priority / Nice to Have
- [ ] Document the `"all"` membership type OR semantics in a code comment
- [ ] `ignoreFork` test for a starred forked project

---

## Testing

### Current Coverage
- `repositories_test.go:207–235` (`TestGetStarredGitLabRepositories`): verifies `starred` query param reaches API, single-page, no fork, no visibility cross-test
- `helpers_test.go:54–68` (`TestValidGitlabProjectMembership`): allowlist validation only

### Testing Gaps
- No test for starred + visibility filter combination
- No multi-page pagination test for any GitLab membership type
- No test for `"all"` membership type behaviour
- No test for `ignoreFork=true` on a starred forked project

---

## Documentation

### Current Documentation
- README documents `--gitlab.projectMembershipType` flag and accepted values
- Silent visibility interaction is not documented anywhere

### Documentation Needs
- Warning note in README (or flag usage string) about the visibility cross-filter when using `starred`

---

## Dependencies

### External Dependencies
- `github.com/xanzy/go-gitlab v0.115.0` — `client.Projects.ListProjects`, `ListProjectsOptions.Starred *bool`

### Internal Dependencies
- `getGitlabRepositories` (`gitlab.go`) — owns the starred case
- `validGitlabProjectMembership` (`helpers.go:57`) — shared validator
- `appConfig.gitlabProjectMembershipType` (`config.go:23`) — config field

---

## Notes

**Discovered Information:**
- The go-gitlab SDK provides `ListUserStarredProjects` at `projects.go:435` but it is not used
- The `boolTrue` address is taken up to 4 times in one function for `"all"` membership type
- GitLab's `ListProjects?starred=true` is equivalent to `ListUserStarredProjects` per the API docs, but the latter would bypass the visibility entanglement

**Retrospective Assessment:**
- The silent visibility cross-filter is the most impactful issue — it produces wrong results without any indication
- The design is a consequence of the GitLab API's single-endpoint model; GitHub's API design allows cleaner separation

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature gitlab-starred-repos-backup` to begin making improvements.*
