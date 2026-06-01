# SSH/HTTPS Clone URL Selection - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

`getCloneURL` (`helpers.go:78–83`) selects between the SSH and HTTPS clone URL for a repository based on the `useHTTPSClone` package-level global (`*bool`). SSH is the default; HTTPS is activated via the `--use-https-clone` CLI flag or the `use_https_clone` YAML key. All four service listing functions (GitHub, GitLab, Bitbucket, Forgejo) call this helper. A duplicate inline implementation exists in `user_data.go:279` for the org-repo listing path.

**Note:** This is a retrospective implementation plan created by analysing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Allow users to clone repositories over HTTPS instead of SSH when SSH is unavailable or undesirable.
- Provide consistent URL selection across all four supported services.

### Success Criteria
- [x] `getCloneURL` helper selects SSH by default and HTTPS when flag is set
- [x] All four service listing functions use `getCloneURL`
- [x] CLI flag `--use-https-clone` and YAML key `use_https_clone` are wired
- [x] Unit tests cover nil / false / true states
- [ ] Inline duplicate in `user_data.go:279` replaced with `getCloneURL` call
- [ ] Package-level global `*bool` removed in favour of function parameter
- [ ] GitLab uses `HTTPURLToRepo` not `WebURL`

---

## Current Architecture

### Key Components

| File | Lines | Role |
|---|---|---|
| `main.go` | 18 | Package-level global `var useHTTPSClone *bool` |
| `helpers.go` | 77–83 | `getCloneURL(httpsURL, sshURL string) string` — canonical implementation |
| `helpers_test.go` | 7–36 | Unit tests for `getCloneURL` |
| `git_repository_clone.go` | 22 | Writes global: `useHTTPSClone = &c.useHTTPSClone` |
| `git_repository_clone.go` | 28 | Guard using `c.useHTTPSClone` (inverted — see known issues) |
| `github.go` | 41–49, 80–88 | Calls `getCloneURL` for owned and starred repos |
| `gitlab.go` | 59 | Calls `getCloneURL` with `repo.WebURL` (wrong field — see known issues) |
| `bitbucket.go` | 49 | Calls `getCloneURL` |
| `forgejo.go` | 67 | Calls `getCloneURL` |
| `user_data.go` | 279–283 | Inline duplicate of URL selection logic (DRY violation) |
| `backup.go` | 82–91 | Reads same global to inject `username:token@` into HTTPS URL (separate concern) |
| `options.go` | 42–44, 151–153, 189 | CLI flag declaration and `buildConfig` wiring |
| `config.go` | 10 | `useHTTPSClone bool` in `appConfig` |
| `config_file.go` | 44, 73, 134 | YAML field, default `false`, mapping to `appConfig` |

### Data Flow

```
CLI flag --use-https-clone / YAML use_https_clone
        │
        ▼
options.go:buildConfig → appConfig.useHTTPSClone (bool)
        │
        ▼
git_repository_clone.go:22
  useHTTPSClone = &c.useHTTPSClone  (sets package global *bool)
        │
        ├── getRepositories() → per-service listing functions
        │       └── getCloneURL(httpsURL, sshURL)   helpers.go:78
        │           (called by github.go, gitlab.go, bitbucket.go, forgejo.go)
        │
        └── getGithubOrgRepositories (user_data.go:279)
                └── INLINE if/else — DRY violation, not calling getCloneURL
```

`backup.go:82–91` re-reads the same global to inject credentials into HTTPS URLs at clone time — a separate concern (authentication) that is coupled to this feature only through the shared global.

### Integration Points

- `getRepositories` / per-service listing functions: URL selection happens at list time; `Repository.CloneURL` already carries the chosen URL when `backUp` is called.
- `git_repository_clone.go:22`: the one write site for the package global.
- `backup.go:cloneNewRepo`: reads global for credential injection — depends on the global remaining in place as long as token injection is inline there.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

- `getCloneURL` helper (`helpers.go:77–83`): two-argument function that returns `httpsURL` if `useHTTPSClone != nil && *useHTTPSClone`, otherwise `sshURL`.
- Package global `var useHTTPSClone *bool` (`main.go:18`): `*bool` allows nil as a "not yet set" sentinel; written once in `git_repository_clone.go:22`.
- CLI flag `--use-https-clone` (`options.go:42–44`) mapped to `appConfig.useHTTPSClone` in both config-file and no-config-file branches of `buildConfig`.
- YAML key `use_https_clone` (`config_file.go:44`) with default `false` (`config_file.go:73`), mapped in `fileConfigToAppConfig` (`config_file.go:134`).
- All four service listing functions call `getCloneURL`.

### Phase 2: Enhancements (COMPLETED)

- Unit tests in `helpers_test.go:7–36` exercise nil, false, and true flag states by directly manipulating the global.

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: `*bool` Global Instead of `bool`

**Context:** The pointer allows nil as a third state meaning "caller has not set the flag yet". This was meaningful when the global might be read before `git_repository_clone.go:22` sets it.

**Implementation:** `var useHTTPSClone *bool` in `main.go:18`; `getCloneURL` nil-checks before dereferencing.

**Trade-offs:** The nil state is unreachable at runtime — `git_repository_clone.go:22` always runs before any service listing function. The nil check is dead code in production. A plain `bool` (or a function parameter) would be simpler and remove the global dependency.

### Decision 2: URL Selection at List Time, Not Clone Time

**Context:** `getCloneURL` is called inside the per-service listing functions, so `Repository.CloneURL` already contains the final URL. `backup.go` does not re-select; it only injects credentials on top of the already-selected HTTPS URL.

**Trade-offs:** Clean separation between listing and cloning, but the credential injection in `backup.go:82–91` duplicates the same flag check, coupling two concerns to the same global.

---

## Current State

### What's Working
- SSH is the correct default; HTTPS is activated correctly via flag or config.
- All main service listing paths (GitHub, GitLab, Bitbucket, Forgejo) use `getCloneURL`.
- Three flag states (nil / false / true) are unit-tested.

### Known Issues

1. **Inline duplicate** — `user_data.go:279–283` re-implements the selection logic instead of calling `getCloneURL`. Any future change to `getCloneURL` would need to be mirrored there manually.

2. **GitLab uses `repo.WebURL` instead of `repo.HTTPURLToRepo`** — `gitlab.go:59` passes `repo.WebURL` as the HTTPS URL. The correct GitLab SDK field is `HTTPURLToRepo`. They are currently identical for most repos but are semantically different fields.

3. **Inverted guard at `git_repository_clone.go:28`** — The condition `len(gitHostUsername) == 0 && c.ignorePrivate && c.useHTTPSClone` fires when private repos are *ignored*, which is the opposite of when a username is needed. Should be `!c.ignorePrivate && c.useHTTPSClone`.

4. **Dead nil check** — `helpers.go:79` nil-guards `useHTTPSClone` but the nil state is unreachable at runtime.

### Technical Debt
- Package-level global `*bool` should be replaced with a function parameter passed through the call chain to eliminate the global state and the nil fiction.
- `user_data.go:279` inline should call `getCloneURL`.
- `gitlab.go:59` should use `HTTPURLToRepo`.

---

## Future Enhancements

### High Priority
- [ ] Replace inline logic at `user_data.go:279` with `getCloneURL(*repo.CloneURL, *repo.SSHURL)`
- [ ] Fix inverted guard at `git_repository_clone.go:28` (`ignorePrivate` → `!c.ignorePrivate`)
- [ ] Fix GitLab URL field: `gitlab.go:59` use `repo.HTTPURLToRepo` instead of `repo.WebURL`

### Medium Priority
- [ ] Remove package-level global `useHTTPSClone *bool`; pass `appConfig.useHTTPSClone` as a parameter to `getCloneURL` and to service listing functions
- [ ] Add tests for `getGithubOrgRepositories` URL selection
- [ ] Add test for `cloneNewRepo` credential injection when `useHTTPSClone=true`
- [ ] Add test for inverted guard / username check

### Low Priority
- [ ] Remove dead nil check from `getCloneURL` once global is replaced with a plain bool parameter

---

## Testing

### Current Coverage
- `helpers_test.go:7–36`: `TestGetCloneURL` covers nil, `false`, and `true` by directly setting the global. Adequate for the helper in isolation.

### Testing Gaps
- No test for the inline URL selection in `getGithubOrgRepositories`
- No test for credential injection in `cloneNewRepo` when `useHTTPSClone=true`
- No test exercising the inverted guard at `git_repository_clone.go:28`
- No integration test verifying end-to-end HTTPS clone with credential injection

---

## Documentation

### Current Documentation
- None beyond code comments.

### Documentation Needs
- README or config docs should clarify that `--use-https-clone` enables both URL selection and credential injection (token in URL).

---

## Dependencies

### External Dependencies
- None specific to this feature.

### Internal Dependencies
- `appConfig.useHTTPSClone` (set by `options.go` / `config_file.go`)
- `gitHostUsername` and `gitHostToken` globals (consumed by `backup.go:90` for credential injection — separate feature but coupled via the same HTTPS mode flag)

---

## Notes

**Discovered Information:**
- The `*bool` global is a historical artefact; the nil state is unreachable in normal execution.
- `user_data.go:279` was the one path that was not updated to use `getCloneURL` when the helper was introduced.
- GitLab's `WebURL` vs `HTTPURLToRepo` discrepancy is a latent correctness issue.

**Retrospective Assessment:**
- `getCloneURL` is a clean, well-tested helper.
- The main issue is incomplete adoption: one code path uses the inline pattern instead of the helper.
- Removing the global in favour of a parameter would make the feature testable without global mutation.

---

*This retrospective plan was created by analysing existing code. Use `/start-feature ssh-https-clone-url-selection` to begin making improvements.*
