# GitHub Repo Type Filtering - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

The `--github.repoType` flag (or `github.repo_type` YAML key) routes GitHub repository listing to one of two distinct API paths: `Activity.ListStarred` for `"starred"`, or `Repositories.List` with `Type` set to `"all"`, `"owner"`, or `"member"` for all other values. The routing decision is made at `github.go:20`. The `starred` path uses a completely different GitHub API endpoint and silently skips the namespace whitelist filter that applies to the non-starred path.

**Note:** This is a retrospective implementation plan created by analysing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Allow users to restrict GitHub backup to a specific ownership/membership type.
- Support backing up starred repositories as a distinct mode.

### Success Criteria
- [x] `"all"`, `"owner"`, `"member"` values route to `Repositories.List` with `Type` set
- [x] `"starred"` routes to `Activity.ListStarred`
- [x] CLI flag and YAML key both wired
- [x] `handleValidateConfig` validates repo_type values against allowed list
- [ ] Namespace whitelist applied to the starred path
- [ ] GitHub repoType validated in `validateConfig` (runtime, not just explicit validate subcommand)
- [ ] Invalid repoType value from CLI produces a user-facing error before the API call

---

## Current Architecture

### Key Components

| File | Lines | Role |
|---|---|---|
| `github.go` | 10–63 | `getGithubRepositories` — dispatch + non-starred loop |
| `github.go` | 20–22 | `starred` early-return to `getGithubStarredRepositories` |
| `github.go` | 24 | Non-starred: `RepositoryListOptions{Type: githubRepoType}` |
| `github.go` | 37–39 | Namespace whitelist filter — non-starred path only |
| `github.go` | 65–102 | `getGithubStarredRepositories` — no whitelist filter |
| `options.go` | 51–56 | CLI flag `--github.repoType`, default `"all"` |
| `options.go` | 157–159, 191 | Assignment to `appConfig.githubRepoType` in both buildConfig branches |
| `options.go` | 212–220 | `validateConfig` — validates GitLab membership; GitHub repoType not checked |
| `config.go` | 14 | `githubRepoType string` in `appConfig` |
| `config_file.go` | 51–54 | `githubConfig.RepoType yaml:"repo_type"` |
| `config_file.go` | 127–142 | `fileConfigToAppConfig` mapping |
| `config_file.go` | 186–190 | `handleValidateConfig` validates against `["all","owner","member","starred"]` |
| `repositories.go` | 53–60 | `getRepositories` dispatcher passes `githubRepoType` and `githubNamespaceWhitelist` |

### Data Flow

```
CLI: --github.repoType=<value>     YAML: github.repo_type: <value>
         │                                      │
         ▼                                      ▼
   options.go:buildConfig          config_file.go:fileConfigToAppConfig
   (IsSet check, lines 157–159)    (line 136)
         │                                      │
         └──────────────────┬───────────────────┘
                            ▼
               appConfig.githubRepoType
                            │
                            ▼
               repositories.go:getRepositories
                            │
                            ▼
               github.go:getGithubRepositories(client, githubRepoType,
                                               githubNamespaceWhitelist, ignoreFork)
                            │
               github.go:20 ── if githubRepoType == "starred"
                           / \
            starred path       non-starred path
            (lines 20–22)      (lines 24–62)
                 │                   │
   Activity.ListStarred API    Repositories.List API
   — no whitelist applied      Type=githubRepoType
                                whitelist applied (lines 37–39)
```

### Integration Points

- `getRepositories` (`repositories.go:53–60`): the only caller; passes both `githubRepoType` and `githubNamespaceWhitelist`.
- `getGithubStarredRepositories` (`github.go:65–102`): called only when type is `"starred"`; receives only `ctx`, `client`, `ignoreFork` — whitelist is not passed.
- GitHub API: `Repositories.List` accepts `type` as a query parameter; `Activity.ListStarred` does not — hence the separate path.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

- `--github.repoType` flag wired with default `"all"`.
- `getGithubRepositories` dispatches on `"starred"` at `github.go:20`.
- Non-starred path passes value directly as `RepositoryListOptions.Type`.
- `handleValidateConfig` validates against allowed values (config file path only).

### Phase 2: Enhancements (COMPLETED)

- YAML `github.repo_type` config key added alongside CLI flag.

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: `"starred"` as a Synthetic Type Value

**Context:** The GitHub API `Repositories.List` endpoint does not accept `"starred"` as a `type` value. Starred repos require the `Activity.ListStarred` endpoint. The implementation treats `"starred"` as a first-class repoType option in the user-facing interface but routes it to a separate API call internally.

**Trade-offs:** Clean UX — one flag covers all modes. But the implementation behind `"starred"` is entirely different from the other three values, which is not apparent from the flag's usage string.

### Decision 2: Namespace Whitelist Not Passed to Starred Path

**Context:** `getGithubStarredRepositories` was introduced as a separate function; `githubNamespaceWhitelist` was not threaded through. The starred API returns repos owned by any namespace (other users, orgs), so whitelist filtering would be useful there too.

**Trade-offs:** Current behaviour: setting `github.repoType: starred` with `github.namespace_whitelist` silently ignores the whitelist. This is a correctness gap.

---

## Current State

### What's Working
- All four type values route correctly to the appropriate API.
- Fork-filtering applies to both paths.
- Pagination works on both paths.

### Known Issues

1. **Namespace whitelist silently ignored for `starred` type** (`github.go:21`): `getGithubStarredRepositories` receives no whitelist argument and applies no filter. Confirmed: the parameter is not passed at the call site.

2. **GitHub repoType not validated at runtime** (`options.go:212–220`): `validateConfig` checks GitLab membership type but not GitHub repoType. An invalid value from the CLI (e.g., `--github.repoType=foobar`) passes all Go-level checks and reaches `RepositoryListOptions.Type`, where the GitHub API returns an error or empty response.

3. **Validation asymmetry between `validateConfig` and `handleValidateConfig`**: `handleValidateConfig` (`config_file.go:186`) validates `github.repo_type` when the `validate` subcommand is run. `validateConfig` (`options.go:212`) runs on every backup execution but does not check GitHub repoType. These should share the same check.

### Technical Debt
- `getGithubStarredRepositories` signature needs a `githubNamespaceWhitelist []string` parameter.
- Allowed-values list for GitHub repoType is defined only inside `handleValidateConfig`; it should be a package-level constant or shared function used by both validation paths.

---

## Future Enhancements

### High Priority
- [ ] Pass `githubNamespaceWhitelist` to `getGithubStarredRepositories` and apply the same filter loop (`github.go:37–39` pattern)
- [ ] Add GitHub repoType validation to `validateConfig` (`options.go:212`) using the same allowed-values list as `handleValidateConfig`

### Medium Priority
- [ ] Extract allowed-values list for GitHub repoType to a package constant shared by both validation sites
- [ ] Add unit tests: starred with whitelist set (should filter), invalid repoType (should error before API call), each of the four valid types routes to the correct API

### Low Priority
- [ ] Update `--github.repoType` usage string to clarify that `"starred"` uses a different API endpoint than the others

---

## Testing

### Current Coverage
- No dedicated test file for `github.go`.
- The routing logic at `github.go:20` has no unit test.

### Testing Gaps
- `starred` type routes to `getGithubStarredRepositories`
- `all` / `owner` / `member` set `RepositoryListOptions.Type` correctly
- Namespace whitelist applied in non-starred path, silently skipped in starred path (bug demonstration test)
- Invalid repoType value handling
- Empty starred list
- Multi-page pagination for both paths

---

## Documentation

### Current Documentation
- CLI flag usage string: `"Repo types to backup (all, owner, member, starred)"` (`options.go:53`).

### Documentation Needs
- Clarify in README/config docs that `"starred"` uses a different API path and that the namespace whitelist is not applied to starred results (until the bug is fixed).

---

## Dependencies

### External Dependencies
- `github.com/google/go-github/v34/github`: `RepositoryListOptions`, `ActivityListStarredOptions`, `Client.Repositories.List`, `Client.Activity.ListStarred`

### Internal Dependencies
- `getCloneURL` (`helpers.go:77–83`)
- `contains` (`helpers.go:68–74`) — used by whitelist filter
- `Repository` struct (main package)
- `appConfig.githubNamespaceWhitelist` (`config.go:15`)

---

## Notes

**Discovered Information:**
- The namespace whitelist gap is complete: the parameter is not even passed to `getGithubStarredRepositories`, not merely skipped inside the function.
- `validateConfig` (runtime) and `handleValidateConfig` (explicit validate subcommand) have diverged: the former validates GitLab types; the latter validates GitHub types. Neither validates both.

**Retrospective Assessment:**
- The routing logic is straightforward but the two gaps (whitelist bypass, missing runtime validation) are subtle correctness issues that a user would not discover without reading the code.

---

*This retrospective plan was created by analysing existing code. Use `/start-feature github-repo-type-filtering` to begin making improvements.*
