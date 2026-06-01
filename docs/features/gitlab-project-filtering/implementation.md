# GitLab Project Filtering - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

GitLab project filtering lets users restrict which GitLab repositories are backed up by two orthogonal dimensions:

1. **Visibility** — `public`, `private`, `internal`, `all` (default: `internal`)
2. **Membership type** — `owner`, `member`, `starred`, `all` (default: `all`)

Both filters are configurable via CLI flags and YAML config file keys. They are merged into `gitlab.ListProjectsOptions` and applied in a single paginated API call.

**Note:** This is a retrospective implementation plan created by analysing the existing codebase.

---

## Goals

### Primary Goals

- Allow users to limit backup scope by repository visibility.
- Allow users to limit backup scope by their relationship to the project (own, member, starred, or all).

### Success Criteria

- [x] Visibility filter applied via `--gitlab.projectVisibility` flag
- [x] Membership type filter applied via `--gitlab.projectMembershipType` flag
- [x] Both configurable via YAML config file
- [x] Membership value validated before backup runs
- [ ] Visibility value validated before backup runs (gap — see Known Issues)
- [ ] Invalid values produce an error rather than silently falling through
- [ ] `"all"` and `"default"` sentinel values documented in CLI usage strings

---

## Current Architecture

### Key Components

| File | Role |
|---|---|
| `gitlab.go` | Consumes both filter values, builds `ListProjectsOptions`, calls GitLab API |
| `config.go:22–23` | `appConfig` struct fields: `gitlabProjectVisibility`, `gitlabProjectMembershipType` |
| `options.go:88–100` | CLI flag declarations with defaults (`internal`, `all`) |
| `options.go:166–171` | Config-file override: replaces flag values if a config file is loaded |
| `options.go:211–220` | `validateConfig` — validates membership type only |
| `config_file.go:56–59` | `gitlabConfig` YAML struct with keys `project_visibility` and `project_membership_type` |
| `config_file.go:79–82` | Default values used by `handleInitConfig` scaffolding |
| `config_file.go:191–197` | `handleValidateConfig` — validates both fields (reached only via `validate` subcommand) |
| `helpers.go:57–65` | `validGitlabProjectMembership` — membership validation helper |
| `repositories.go:62–67` | Passes both filter values from `appConfig` to `getGitlabRepositories` |

### Data Flow

```
CLI flags                          Config file (YAML)
  --gitlab.projectVisibility         gitlab.project_visibility
  --gitlab.projectMembershipType     gitlab.project_membership_type
         |                                      |
         +-----------> buildConfig() <----------+
                       (options.go:115)
                       Config file is the base; only IsSet() CLI flags override.
                              |
                        appConfig struct
                          .gitlabProjectVisibility
                          .gitlabProjectMembershipType
                              |
                       validateConfig()   ← validates membership only
                       (options.go:212–220)
                              |
                    getRepositories() dispatcher
                    (repositories.go:62–67)
                              |
               getGitlabRepositories(client, visibility, membershipType, ignoreFork)
               (gitlab.go:9–73)
                              |
                  Build gitlab.ListProjectsOptions{}
                  then client.Projects.ListProjects() — paginated
```

### Membership → API Parameter Mapping

| Input | `ListProjectsOptions` |
|---|---|
| `"owner"` | `Owned = &true` |
| `"member"` | `Membership = &true` |
| `"starred"` | `Starred = &true` |
| `"all"` | `Owned = &true`, `Membership = &true`, `Starred = &true` |

### Visibility → API Parameter Mapping

| Input | `ListProjectsOptions` |
|---|---|
| `"public"` | `Visibility = &PublicVisibility` |
| `"private"` | `Visibility = &PrivateVisibility` |
| `"internal"` or `"default"` | `Visibility = &InternalVisibility` |
| `"all"` | `Visibility` not set (no filter) |

### Integration Points

- **CLI layer:** `options.go` flag declarations, `buildConfig` merge logic
- **Config file layer:** `config_file.go` YAML struct and validation
- **GitLab client:** `xanzy/go-gitlab` — `ProjectsService.ListProjects`
- **Repository dispatcher:** `repositories.go:62–67` passes values through

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

Both filters implemented as CLI flags and mapped to `ListProjectsOptions` fields in `gitlab.go`. Membership validation added in `validateConfig`.

### Phase 2: Config File Support (COMPLETED)

Both values exposed as YAML config keys under the `gitlab:` block. `handleValidateConfig` validates both. Config-file values overridden by explicitly set CLI flags via `IsSet()` logic in `buildConfig`.

### Phase 3: Potential Improvements (NOT STARTED)

See Known Issues and Future Enhancements.

---

## Key Technical Decisions

### Decision 1: `"all"` membership maps to three boolean flags

**Context:** The GitLab API has no single `"all"` membership enum; it uses separate boolean fields.
**Implementation:** `gitlab.go:29–32` sets `Owned`, `Membership`, and `Starred` all to `true`.
**Trade-offs:** Correct for API semantics; the behaviour is non-obvious and untested at the HTTP parameter level.

### Decision 2: `"all"` visibility is a sentinel (no filter set)

**Context:** The GitLab API does not have an `"all"` visibility value — omitting the field returns all visibilities.
**Implementation:** `gitlab.go:35` uses a negative condition: only set `Visibility` when the value is not `"all"`.
**Trade-offs:** Works correctly but `"all"` is not listed in the CLI usage string.

### Decision 3: `"default"` as an undocumented visibility alias

**Context:** A `default` case in the visibility switch maps to `InternalVisibility`.
**Implementation:** `gitlab.go:43`.
**Trade-offs:** Creates a hidden alias not documented anywhere; indistinguishable from `"internal"` to users.

---

## Current State

### What's Working

- Visibility filtering via CLI flag and config file
- Membership type filtering via CLI flag and config file
- Membership value validated in `validateConfig` and `handleValidateConfig`
- Config file validation via `validate` subcommand covers both fields
- Paginated GitLab API listing with both filters applied
- Default values consistent between CLI and config file scaffolding

### Known Issues

1. **Visibility not validated in `validateConfig`** (`options.go:212–220`): an invalid value (e.g. `--gitlab.projectVisibility foo`) silently falls through the switch in `gitlab.go` without setting a Visibility filter, returning all-visibility results with no error.
2. **`"default"` visibility alias is undocumented**: it maps to `InternalVisibility` but is not listed in CLI usage strings, config-file documentation, or tests.
3. **`"all"` visibility is not listed in CLI usage string** (`options.go:91` lists only `"internal, public, private"`).
4. **`Private` field set by string comparison** (`gitlab.go:64`): `repo.Visibility == "private"` works but comparing against the typed `gitlab.PrivateVisibility` constant would be more robust.

### Technical Debt

- No `validGitlabProjectVisibility` helper parallel to `validGitlabProjectMembership`.
- `validateConfig` validates membership but not visibility — asymmetric.
- Test gaps: `owner`, `member`, `all` membership values not tested at the API-parameter level; invalid visibility not tested; `"default"` alias not tested; `getRepositories` test passes visibility in the wrong positional argument slot.

---

## Future Enhancements

### High Priority

- [ ] Add `validGitlabProjectVisibility` helper and call it from `validateConfig` (mirrors the existing membership validation path)
- [ ] Fix CLI usage string for `--gitlab.projectVisibility` to include `"all"` and remove/document `"default"`

### Medium Priority

- [ ] Add tests for `membershipType = "owner"`, `"member"`, `"all"` verifying actual HTTP query parameters
- [ ] Add test for invalid visibility value (should error, not fall through)
- [ ] Use `gitlab.PrivateVisibility` typed constant instead of `"private"` string in `gitlab.go:64`

### Low Priority

- [ ] Remove or explicitly document the `"default"` visibility alias
- [ ] Add end-to-end `validateConfig` test for invalid visibility via CLI path

---

## Testing

### Current Coverage

- `helpers_test.go:54–68`: unit test for `validGitlabProjectMembership`
- `repositories_test.go:160–235`: integration-style tests for `getGitlabRepositories` (starred case verified; owned/member/all not verified at HTTP parameter level)
- `config_file_test.go:119–144`: config file validation including visibility and membership

### Testing Gaps

- No test for `membershipType = "owner"`, `"member"`, or `"all"` verifying `owned=true`, `membership=true` HTTP params
- No test for an invalid visibility value (should error; currently silent)
- No test for the `"default"` visibility alias
- `TestGetGitLabRepositories` passes visibility in wrong positional slot — visibility filter not actually exercised

---

## Documentation

### Current Documentation

- README documents both flags with example values

### Documentation Needs

- CLI usage string for `--gitlab.projectVisibility` should list `"all"` and clarify `"default"` or remove it
- README could clarify that `"all"` visibility means no filter is applied

---

## Dependencies

### External Dependencies

- `github.com/xanzy/go-gitlab` — `ProjectsService.ListProjects`, `ListProjectsOptions`, visibility constants

### Internal Dependencies

- `yaml-config-file` — config loading and merge logic
- `config-init-validate-commands` — `validate` subcommand exercises `handleValidateConfig`
- `git-repository-clone-backup` — downstream consumer of the filtered repository list

---

## Notes

**Discovered Information:**
- The two filter dimensions are orthogonal and independently configurable.
- Membership `"all"` sets three separate boolean API flags simultaneously.
- Visibility `"all"` is a sentinel meaning "no filter"; it is not a GitLab API value.
- A `"default"` visibility alias exists in the switch but is not documented anywhere.
- Validation is asymmetric: membership is validated in the main backup flow; visibility is not.

**Retrospective Assessment:**
- The core filtering logic is correct and functional.
- The main risk is silent misconfiguration: an invalid visibility value produces wrong results with no error.
- The fix is small: one helper function + one call in `validateConfig`.

---

*This retrospective plan was created by analysing existing code. Use `/start-feature gitlab-project-filtering` to begin making improvements.*
