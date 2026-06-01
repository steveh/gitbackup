# OS Keyring Token Storage - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown (present since early keyring integration; `client.go` has 9 changes in last 6 months)
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

Persists the GitHub OAuth token in the OS native keyring (macOS Keychain, Windows Credential Manager, Linux Secret Service / pass) so that subsequent `gitbackup` invocations skip the interactive device-flow prompt. The token is written once after a successful OAuth exchange and read back on every subsequent run before falling through to env-var or interactive auth.

**Note:** This is a retrospective implementation plan created by analysing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Cache the GitHub OAuth token across runs without storing it in plaintext on disk
- Transparently skip re-authorisation when a cached token is available
- Support the OS-native secret store on macOS, Windows, and Linux

### Success Criteria
- [x] Token saved to keyring after successful OAuth flow (`saveToken`, `client.go:46`)
- [x] Token retrieved from keyring on startup (`getToken`, `client.go:61`)
- [x] Three-tier priority chain: env var → keyring → OAuth flow (`getOrCreateGitHubToken`, `client.go:129`)
- [x] Dependency on `99designs/keyring v1.2.2` declared in `go.mod:6`
- [ ] Keyring backend restricted to avoid silent plaintext fallback
- [ ] Errors from `getToken` distinguished from "not found"
- [ ] Unit tests for the save/get/orchestration paths
- [ ] Headless / CI mode that skips keyring and OAuth entirely

---

## Current Architecture

### Key Components

| File | Lines | Role |
|---|---|---|
| `client.go` | 22 | `keyringServiceName = "gitbackup-cli"` — service namespace |
| `client.go` | 23 | `gitbackupClientID` — hardcoded GitHub OAuth app client ID |
| `client.go` | 46–59 | `saveToken(service, token)` — writes to keyring |
| `client.go` | 61–73 | `getToken(service)` — reads from keyring |
| `client.go` | 129–146 | `getOrCreateGitHubToken()` — orchestrates the three-tier lookup |
| `client.go` | 112–128 | `newGitHubClient(...)` — sole caller of `getOrCreateGitHubToken` |
| `client.go` | 75–110 | `newClient(...)` — sole caller of `newGitHubClient` |

### Data Flow

```
newClient("github", ...)  [client.go:80]
  └── newGitHubClient(...)  [client.go:112]
        └── getOrCreateGitHubToken()  [client.go:129]
              ├── 1. os.Getenv("GITHUB_TOKEN")  — if set, use it directly
              ├── 2. getToken("GITHUB")          — keyring lookup
              │     └── keyring.Open(Config{ServiceName:"gitbackup-cli"})
              │           └── ring.Get("GITHUB_TOKEN")
              └── 3. startOAuthFlow()            — device-flow if no cached token
                    └── saveToken("GITHUB", newToken)
                          └── keyring.Open(...)
                                └── ring.Set("GITHUB_TOKEN", []byte(token))
```

The item key in the keyring is `service + "_TOKEN"`, so the GitHub token is stored under key `"GITHUB_TOKEN"` in service namespace `"gitbackup-cli"`.

### Integration Points

- `99designs/keyring v1.2.2` — backend-agnostic keyring library
- `github.com/cli/oauth v1.2.2` — device-flow client used in `startOAuthFlow`
- `newClient` (`client.go:75`) — all GitHub API access goes through this; no other code path bypasses `getOrCreateGitHubToken`

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

`saveToken` and `getToken` wrap `keyring.Open` with a fixed `Config{ServiceName: keyringServiceName}`. They accept a `service` string and derive the keyring item key as `service + "_TOKEN"`. This design was forward-looking — the same functions could serve GitLab, Bitbucket, and Forgejo — but they are currently called only for `"GITHUB"`.

`getOrCreateGitHubToken` implements a three-tier priority chain (`client.go:130–144`):
1. Check `GITHUB_TOKEN` env var (CI / scripted use wins immediately)
2. Call `getToken("GITHUB")` — any error is silently treated as "not found"
3. Run `startOAuthFlow()`, then call `saveToken` to cache the new token

### Phase 2: Backend Selection (COMPLETED — implicitly)

No explicit backend selection is performed. `keyring.Open` with an empty `AllowedBackends` list delegates selection to the library's platform detection logic. All backend packages are compiled in via indirect dependencies (`go.mod:26–36`).

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: Generic `service` Parameter in save/get
**Context:** `saveToken` and `getToken` accept a `service string` rather than being GitHub-specific.
**Implementation:** Key derived as `service + "_TOKEN"` at `client.go:55` and `client.go:68`.
**Trade-offs:** Clean extension point for other providers; but currently unused for GitLab/Bitbucket/Forgejo.

### Decision 2: No `AllowedBackends` Restriction
**Context:** `keyring.Config` at `client.go:47` and `client.go:62` sets only `ServiceName`.
**Implementation:** Library auto-selects backend based on platform.
**Trade-offs:** Zero configuration required; but on systems without a native store the library may silently fall back to a file-based plaintext backend with no user warning.

### Decision 3: Panic on OAuth Error
**Context:** `startOAuthFlow` at `client.go:32` and `client.go:39` calls `panic(err)` on device-flow failures.
**Implementation:** No error return from `startOAuthFlow`; panics propagate as unhandled.
**Trade-offs:** Simple call sites; but produces an unhelpful stack trace instead of a user-facing error message.

---

## Current State

### What's Working
- Token cached on macOS Keychain and Windows Credential Manager (native backends)
- Three-tier priority chain correctly skips OAuth when `GITHUB_TOKEN` env var is set
- Token persisted across runs; subsequent invocations are non-interactive

### Known Issues

1. **Silent keyring error masking** (`client.go:135–138`): `getToken` errors (locked keyring, permission denied, backend unavailable) are indistinguishable from "token not found". This triggers a new OAuth flow and may overwrite a valid cached token.
2. **Unconditional `saveToken` after OAuth** (`client.go:144`): token is re-saved even when it was retrieved from the keyring, not from a new OAuth flow. Wasteful and potentially racy.
3. **`startOAuthFlow` panics** (`client.go:32`, `client.go:39`): device-flow failures produce a panic rather than a user-facing error.
4. **`log.Fatal` discards underlying error** (`client.go:145–147`): `"Error saving token"` message loses the `err` detail from `saveToken`.
5. **OAuth URLs are hardcoded** (`client.go:30`, `client.go:38`): GitHub Enterprise instances cannot use the device flow even when `gitHostURL` is configured for the API.
6. **No CI / headless mode**: on Linux without a D-Bus Secret Service, `keyring.Open` fails, `getToken` treats it as "not found", and `startOAuthFlow` hangs waiting for device-flow confirmation in a non-interactive terminal.

### Technical Debt

- `getToken` return signature does not distinguish error from empty-token; caller cannot log or handle errors
- `gitbackupClientID` hardcoded — no override for custom deployments or testing
- All keyring backend packages compiled in unconditionally; binary is larger than necessary if only one platform is targeted
- `godbus/dbus` indirect dependency pinned to a 2019 pre-release commit (`go.mod:32`)
- No tests cover any keyring code path

---

## Future Enhancements

### High Priority
- [ ] Return and log `getToken` errors separately from "not found"; do not silently fall through to OAuth on transient keyring failures
- [ ] Restrict `AllowedBackends` to native backends only, or warn the user when the library falls back to a file-based backend
- [ ] Replace `panic(err)` in `startOAuthFlow` with proper error returns propagated to `newGitHubClient`

### Medium Priority
- [ ] Only call `saveToken` when a new token was obtained via OAuth (not when retrieved from keyring)
- [ ] Add unit tests: `saveToken` → `getToken` round-trip (using a mock or in-memory keyring backend), `getOrCreateGitHubToken` with env var set, `getOrCreateGitHubToken` with keyring populated
- [ ] Support GitHub Enterprise device flow by making the OAuth URLs configurable from `gitHostURL`
- [ ] Extend the same `service` + `"_TOKEN"` pattern to GitLab, Bitbucket, and Forgejo (replacing env-var-only auth for those services)

### Low Priority / Nice to Have
- [ ] Add `--clear-token` CLI flag to delete the cached keyring entry (currently requires manual keyring management)
- [ ] Store token metadata (label, creation timestamp) in the keyring item for easier rotation auditing
- [ ] Allow `keyringServiceName` to be overridden via config for multi-account use
- [ ] Upgrade `godbus/dbus` indirect dependency from 2019 pre-release to stable v5

---

## Testing

### Current Coverage
No tests exist for `saveToken`, `getToken`, `getOrCreateGitHubToken`, or `startOAuthFlow`.

`client_test.go:24` calls `newClient("github", "")` but only passes because `setupRepositoryTests()` sets `GITHUB_TOKEN` via `repositories_test.go:29`, causing `getOrCreateGitHubToken` to return at `client.go:132` before any keyring code is reached.

### Testing Gaps
- `saveToken` + `getToken` round-trip (requires mock keyring backend or in-memory backend option from `99designs/keyring`)
- `getOrCreateGitHubToken` when env var is unset and keyring returns a valid token (happy path)
- `getOrCreateGitHubToken` when keyring returns an error (should not silently start OAuth)
- `getOrCreateGitHubToken` when keyring is empty (should start OAuth)
- `saveToken` failure path (keyring write error)

---

## Documentation

### Current Documentation
None. The feature is undocumented outside code comments.

### Documentation Needs
- README or user guide section explaining keyring storage, how to clear a cached token, and CI / headless guidance (`GITHUB_TOKEN` env var)
- Note on Linux headless environments (no D-Bus) in the integration testing docs

---

## Dependencies

### External Dependencies
- `github.com/99designs/keyring v1.2.2` — keyring abstraction (`go.mod:6`)
- `github.com/cli/oauth v1.2.2` — GitHub device-flow client (`go.mod:7`)
- Backend indirect deps: `go-keychain`, `wincred`, `go-libsecret`, `go-pageant`, `godbus/dbus`, `jose2go`, `percent` (`go.mod:26–36`)

### Internal Dependencies
- `github-oauth-device-flow` — `startOAuthFlow()` in `client.go:25` is the interactive auth path; the keyring feature wraps it
- `newClient` / `newGitHubClient` — keyring lookup is inlined into the client construction path; no caller can opt out

---

## Notes

**Discovered Information:**
- The `service` parameter in `saveToken`/`getToken` was clearly designed to support multiple providers, but only GitHub uses it today
- The three-tier priority chain (env → keyring → OAuth) is the correct resolution order for both CI and interactive use
- The silent error masking in `getToken` is the most impactful bug: a locked keyring in a CI environment causes an infinite device-flow wait

**Retrospective Assessment:**
- The core abstraction (`saveToken`/`getToken` with a service namespace) is sound and extensible
- Main weaknesses are in error handling and test coverage, not in design
- The `AllowedBackends` omission is a latent security issue on Linux systems without a native secret store

---

*This retrospective plan was created by analysing existing code. Use `/start-feature os-keyring-token-storage` to begin making improvements.*
