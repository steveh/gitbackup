# Bitbucket Workspace Auth - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Pre-2026 (workspace enumeration path removed April 14, 2026)
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

Authenticates to the Bitbucket Cloud API via HTTP Basic Auth (email/username + API token or app password), then enumerates repositories across one or more workspaces supplied via the `BITBUCKET_WORKSPACES` environment variable. This was reworked in response to Atlassian's April 14, 2026 removal of the cross-workspace listing endpoints (`/2.0/workspaces` and `/2.0/user/permissions/workspaces`) under changelog entries CHANGE-2770 / CHANGE-3022. Users must now supply workspace slugs manually.

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Authenticate to Bitbucket Cloud using an Atlassian API token or legacy app password.
- Enumerate all repositories across one or more user-supplied workspaces.
- Feed the resulting `[]*Repository` list into the shared clone/backup flow.

### Success Criteria
- [x] Client construction with email+token or legacy username+password
- [x] `BITBUCKET_WORKSPACES` parsing with trimming of whitespace
- [x] Per-workspace repository listing using `go-bitbucket` with auto-pagination
- [x] Fork filtering via `ignoreFork` / `repo.Parent != nil` check
- [x] HTTPS and SSH clone URL extraction from untyped link maps
- [x] Optional custom Bitbucket host URL via `--githost.url` / `client.SetApiBaseURL`
- [ ] `BITBUCKET_WORKSPACES` checked in `handleValidateConfig`
- [ ] `BITBUCKET_EMAIL` preference validated by `gitbackup validate`
- [ ] Unit tests for edge cases (BITBUCKET_EMAIL fallback, ignoreFork, workspace parsing)
- [ ] Custom host URL covered by tests
- [ ] `BITBUCKET_WORKSPACES` in `test/.env.example`

---

## Current Architecture

### Key Components

| File | Lines | Role |
|---|---|---|
| `client.go` | 173–204 | `newBitbucketClient` — reads env vars, constructs Basic Auth client, sets optional custom base URL |
| `bitbucket.go` | 11–60 | `getBitbucketRepositories` — splits `BITBUCKET_WORKSPACES`, calls `ListForAccount` per workspace, builds `[]*Repository` |
| `bitbucket.go` | 62–83 | `extractBitbucketCloneURLs` — extracts HTTPS and SSH clone URLs from the untyped `links["clone"]` map |
| `helpers.go` | 37–43 | `getUsername` — calls `client.User.Profile()` to obtain username for HTTPS clone URL injection |
| `repositories.go` | 68–72 | Dispatches to `getBitbucketRepositories` from the shared `getRepositories` function |

### Credential Flow

```
env BITBUCKET_EMAIL (preferred)  \
env BITBUCKET_USERNAME (fallback)  > newBitbucketClient (client.go:173)
env BITBUCKET_TOKEN (preferred)  /    bitbucket.NewBasicAuth(emailOrUser, tokenOrPass)
env BITBUCKET_PASSWORD (fallback)/    sets global gitHostToken = tokenOrPass
                                       if gitHostURLParsed != nil:
                                         client.SetApiBaseURL(*gitHostURLParsed)
                                              |
                                              v
                                   getBitbucketRepositories (bitbucket.go:11)
                                     reads BITBUCKET_WORKSPACES → splits on ","
                                     for each slug:
                                       ListForAccount({Owner: slug})  [auto-paginated]
                                       iterates resp.Items → appends to []*Repository
                                              |
                                              v
                                   getRepositories → backUp → git clone
```

### Integration Points

- `main.go:26`: `knownServices["bitbucket"] = "bitbucket.org"` feeds `setupBackupDir` to produce `~/.gitbackup/bitbucket.org/`.
- `backup.go:90`: When `--use-https-clone` is active, `gitHostUsername` (populated by `getUsername`) is embedded in the HTTPS clone URL.
- `config_file.go:214–220`: `handleValidateConfig` checks `BITBUCKET_USERNAME` and `BITBUCKET_TOKEN`/`BITBUCKET_PASSWORD` but not `BITBUCKET_WORKSPACES`.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

- Basic Auth client via `github.com/ktrysmt/go-bitbucket v0.9.95`.
- `newBitbucketClient` reads `BITBUCKET_EMAIL` (preferred) with `BITBUCKET_USERNAME` as fallback; `BITBUCKET_TOKEN` with `BITBUCKET_PASSWORD` as fallback. Fatal if either pair is absent.
- `getBitbucketRepositories` splits `BITBUCKET_WORKSPACES` on commas, trims whitespace, calls `client.Repositories.ListForAccount` per slug. The SDK auto-paginates (follows `next` link until exhausted or `LimitPages` reached; `LimitPages` is 0/unlimited by default).
- Clone URLs are extracted from the untyped `links["clone"]` slice via `extractBitbucketCloneURLs`.

### Phase 2: April 2026 Workspace Enumeration Removal (COMPLETED)

- Replaced automatic workspace discovery (removed by Atlassian) with `BITBUCKET_WORKSPACES` env var requirement.
- Added `log.Fatal` guard at `bitbucket.go:23–25` when `BITBUCKET_WORKSPACES` is empty.
- Added explanatory comment at `bitbucket.go:16–21` referencing CHANGE-2770 / CHANGE-3022.

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: Basic Auth over OAuth
**Context:** Bitbucket Cloud does not offer a device-flow or easily embeddable OAuth for CLI tools in the same way GitHub does.
**Implementation:** `bitbucket.NewBasicAuth(email, token)` (`client.go:195`).
**Trade-offs:** Simple; no token refresh needed. API tokens can be scoped. App passwords (legacy) are being deprecated by Atlassian (June 9, 2026).

### Decision 2: Manual workspace slugs via env var
**Context:** Atlassian removed the workspace enumeration endpoints in April 2026.
**Implementation:** `BITBUCKET_WORKSPACES` comma-split at `bitbucket.go:29`.
**Trade-offs:** Works indefinitely regardless of Atlassian API changes. Requires users to know their workspace slugs; not discoverable.

### Decision 3: Untyped link map for clone URLs
**Context:** The `go-bitbucket` SDK returns `Links` as `map[string]interface{}`.
**Implementation:** `extractBitbucketCloneURLs` type-asserts through `[]interface{}` → `map[string]interface{}` → `string`.
**Trade-offs:** Fragile — unchecked `.(string)` assertions at `bitbucket.go:75,79` will panic if the API changes shape.

---

## Current State

### What's Working
- Full credential chain (email+token preferred; username+password fallback)
- Workspace enumeration via `BITBUCKET_WORKSPACES`
- Auto-paginated repository listing
- Fork filtering
- Clone URL extraction (HTTPS and SSH)
- Optional custom API base URL (`--githost.url`)

### Known Issues
- `handleValidateConfig` does not check `BITBUCKET_WORKSPACES` (`config_file.go:214`): users get no early warning; runtime `log.Fatal` instead.
- `handleValidateConfig` only checks `BITBUCKET_USERNAME`, not `BITBUCKET_EMAIL` (`config_file.go:215`): a user relying only on `BITBUCKET_EMAIL` gets a false-negative validation error.
- `extractBitbucketCloneURLs` panics on missing `href` field (`bitbucket.go:75,79`): unchecked type assertion.
- `test/integration-test.sh:345` does not check `BITBUCKET_WORKSPACES`: integration test block will `log.Fatal` without a clear error message.
- `teardownRepositoryTests` does not unset `BITBUCKET_WORKSPACES` (`repositories_test.go:69–76`): env var leaks between test runs in the same process.

### Technical Debt
- No unit test for `BITBUCKET_EMAIL` priority over `BITBUCKET_USERNAME`.
- No unit test for `ignoreFork=true` path.
- No unit test for `BITBUCKET_WORKSPACES` edge cases (empty segment, whitespace-only, single workspace).
- No test for custom Bitbucket host URL (`SetApiBaseURL` branch).
- No `bitbucket:` YAML section in `fileConfig`; Bitbucket is the only service with zero YAML representation.
- `BITBUCKET_WORKSPACES` absent from `test/.env.example`.

---

## Future Enhancements

### High Priority
- [ ] Add `BITBUCKET_WORKSPACES` check to `handleValidateConfig` (`config_file.go`)
- [ ] Fix `handleValidateConfig` to also accept `BITBUCKET_EMAIL` as a valid identity credential
- [ ] Guard `.(string)` assertions in `extractBitbucketCloneURLs` with ok-checks to avoid panic
- [ ] Add `BITBUCKET_WORKSPACES` to `test/.env.example` and `test/integration-test.sh:345`

### Medium Priority
- [ ] Unit tests: `BITBUCKET_EMAIL` fallback chain, `ignoreFork=true`, workspace parsing edge cases, custom host URL
- [ ] Add `bitbucket:` section to `fileConfig` and default YAML template for future extensibility
- [ ] Fix `teardownRepositoryTests` to unset `BITBUCKET_WORKSPACES`

### Low Priority / Nice to Have
- [ ] Surface app-password deprecation warning when `BITBUCKET_PASSWORD` is used (Atlassian deprecates June 9, 2026)
- [ ] Consider a `--bitbucket.workspaces` CLI flag / `bitbucket.workspaces` YAML key to reduce env-var-only configuration

---

## Testing

### Current Coverage
- `bitbucket_test.go`: `TestExtractBitbucketCloneURLs` (HTTPS+SSH extraction), `TestBuildRepoPaths` (unrelated helper)
- `repositories_test.go:237–263`: `TestGetBitbucketRepositories` — happy path with two workspaces, `ignoreFork=false`
- `client_test.go:65–83`: `TestNewBitbucketClientWithToken` — verifies `gitHostToken` is set; uses `BITBUCKET_USERNAME` (not `BITBUCKET_EMAIL`)

### Testing Gaps
- `BITBUCKET_EMAIL` takes precedence over `BITBUCKET_USERNAME` — untested
- `ignoreFork=true` filtering — untested
- Workspace slug parsing edge cases — untested
- Custom host URL (`SetApiBaseURL` branch) — untested
- `extractBitbucketCloneURLs` with missing or malformed `href` — untested

---

## Documentation

### Current Documentation
- `README.md:174` and `README.md:438–454`: documents `BITBUCKET_WORKSPACES` requirement and April 2026 context
- `bitbucket.go:16–21`: inline comment referencing CHANGE-2770 / CHANGE-3022

### Documentation Needs
- `test/.env.example`: add `BITBUCKET_WORKSPACES` with a comment explaining the April 2026 change
- `test/INTEGRATION_TESTING.md`: update Bitbucket section to require `BITBUCKET_WORKSPACES`

---

## Dependencies

### External Dependencies
- `github.com/ktrysmt/go-bitbucket v0.9.95` — REST client with auto-pagination via `executePaginated`

### Internal Dependencies
- `helpers.go:getUsername` — for HTTPS clone URL construction
- `helpers.go:getCloneURL` — selects HTTPS or SSH URL based on `useHTTPSClone`
- `main.go:knownServices` — provides the default `"bitbucket.org"` host string for `setupBackupDir`
- `backup.go:setupBackupDir` — derives and creates the local backup directory

---

## Notes

**Discovered Information:**
- Auto-pagination in `go-bitbucket` is active by default when `RepositoriesOptions.Page` is nil; there is no pagination bug.
- `BITBUCKET_EMAIL` was added to prefer Atlassian account email over legacy Bitbucket username; both env var names must be checked in validate.
- `gitHostToken` is a package-level global set in `newBitbucketClient`; this is the same pattern used by all four service clients.

**Retrospective Assessment:**
- The April 2026 workspace enumeration change was handled cleanly with a clear fatal error and inline documentation.
- The validate command gap (`BITBUCKET_WORKSPACES` not checked) is the most user-facing defect; it produces a confusing runtime failure after a clean validate pass.
- The unchecked type assertions in `extractBitbucketCloneURLs` are a latent panic risk that should be hardened.

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature bitbucket-workspace-auth` to begin making improvements.*
