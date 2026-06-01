# GitHub OAuth Device Flow - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

When `GITHUB_TOKEN` is not set in the environment, `gitbackup` authenticates to GitHub interactively via the OAuth 2.0 Device Flow: it prints a one-time code and a URL, waits for the user to authorise in a browser, then persists the resulting token in the OS keyring for future runs. Subsequent invocations retrieve the token from the keyring without prompting the user again.

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Allow users to authenticate to GitHub without pre-creating a personal access token
- Persist the token across runs via the OS keyring so the device flow runs at most once
- Fall back gracefully when `GITHUB_TOKEN` is already set (skip device flow entirely)

### Success Criteria
- [x] `getOrCreateGitHubToken` implements the full fallback chain: env var → keyring → device flow → save
- [x] `startOAuthFlow` drives `RequestCode` → print instructions → `PollToken`
- [x] `saveToken` / `getToken` persist and retrieve via `github.com/99designs/keyring`
- [x] Works across macOS (Keychain), Windows (Credential Manager), Linux (Secret Service/KWallet/pass)
- [ ] `startOAuthFlow` returns `error` instead of panicking on network/user-cancel
- [ ] `saveToken` called only when token is freshly obtained, not on every keyring-hit run
- [ ] Tests for `startOAuthFlow`, `saveToken`, `getToken`
- [ ] Handle headless-server case (keyring unavailable) with a clear user message
- [ ] Handle expired/stale tokens stored in keyring

---

## Current Architecture

### Key Components

| File | Role |
|---|---|
| `client.go:22–73` | All OAuth/keyring logic: constants, `startOAuthFlow`, `saveToken`, `getToken`, `getOrCreateGitHubToken` |
| `client.go:113–152` | `newGitHubClient` — constructs the GitHub API client, calls `getOrCreateGitHubToken` |
| `go.mod:6–7` | `github.com/cli/oauth v1.2.2` and `github.com/99designs/keyring v1.2.2` |

### Data Flow

```
newGitHubClient (client.go:113)
  └─ getOrCreateGitHubToken (client.go:129)
       ├─ os.Getenv("GITHUB_TOKEN") non-empty → return it
       ├─ getToken("GITHUB") succeeds (keyring hit) → use token; saveToken called anyway (bug)
       ├─ getToken fails (any error) → startOAuthFlow()
       │     ├─ device.RequestCode (scopes: repo, user, admin:org)
       │     ├─ print "Copy code: <X>  then open: <URL>"
       │     └─ device.PollToken → return token
       ├─ token == "" → log.Fatal("GitHub token not available")
       └─ saveToken("GITHUB", token) → on failure: log.Fatal("Error saving token")
```

### Keyring Structure
- **Service name:** `"gitbackup-cli"` (`client.go:22`)
- **Key:** `service + "_TOKEN"` → `"GITHUB_TOKEN"` (`client.go:55`, `68`)
- **Backends (via `99designs/keyring`):** macOS Keychain, Windows Credential Manager, Linux Secret Service (D-Bus), KWallet, pass

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

**`startOAuthFlow` (`client.go:25–44`):**
1. `device.RequestCode` with client ID `"7b56a77c7dfba0800524"` and scopes `["repo", "user", "admin:org"]`
2. Prints to stdout: `"Copy code: <UserCode>\nthen open: <VerificationURI>"`
3. `device.PollToken` — polls until user authorises or code expires
4. Returns the raw bearer token string

Errors in both steps are handled with `panic`, not returned errors (`client.go:32`, `40`).

**`saveToken` / `getToken` (`client.go:46–73`):**
- Both open `keyring.Config{ServiceName: "gitbackup-cli"}` on each call (no cached handle)
- `saveToken`: `ring.Set(keyring.Item{Key: "GITHUB_TOKEN", Data: []byte(token)})`
- `getToken`: `ring.Get("GITHUB_TOKEN")` → returns `(string(i.Data), nil)` or `("", err)`
- Any keyring error in `getToken` is treated identically to "item not found": triggers full device flow

### Phase 2: Fallback Chain (COMPLETED)

Full chain in `getOrCreateGitHubToken` (`client.go:129–150`):
1. `os.Getenv("GITHUB_TOKEN")` non-empty → return immediately
2. `getToken("GITHUB")` — if `err == nil`: token from keyring used, but `saveToken` still called (unconditional at `client.go:144` — re-writes keyring on every run)
3. `getToken` error → `startOAuthFlow()` → fresh token
4. Token empty → `log.Fatal("GitHub token not available")` (unreachable in practice: `startOAuthFlow` panics first)
5. `saveToken` error → `log.Fatal("Error saving token")`

### Phase 3: Potential Improvements (NOT STARTED)

- Change `startOAuthFlow` to return `(string, error)` instead of panicking
- Move `saveToken` call inside the `err != nil` branch so it only runs after a fresh device flow
- Distinguish "item not found" from "keyring unavailable" in `getToken` error handling
- Add a `--no-keyring` flag for headless/CI use to skip keyring lookup and save
- Add token-refresh or expiry-detection logic (or at least a clear error message when the stored token is expired)
- Narrow OAuth scopes: require only `repo` for basic backup; `admin:org` is needed only for org migration

---

## Key Technical Decisions

### Decision 1: GitHub-only interactive auth
**Context:** GitHub is the only service with a standardised device flow that allows OAuth App-level auth without a pre-created token.
**Implementation:** `getOrCreateGitHubToken` is called only from `newGitHubClient`. GitLab, Bitbucket, and Forgejo all `log.Fatal` if their env vars are absent.
**Trade-offs:** Lowers the barrier for GitHub users; other service users must manage tokens manually. A consistent "guide the user to create a token" flow for all services would be more uniform but is out of scope.

### Decision 2: OS keyring via `99designs/keyring`
**Context:** Token must survive process restarts without being stored in plaintext.
**Implementation:** The keyring library abstracts over all major OS credential stores. The service name `"gitbackup-cli"` and key `"GITHUB_TOKEN"` are hardcoded constants.
**Trade-offs:** Secure storage on desktop systems; breaks silently on headless servers where no keyring daemon is running (every run triggers the device flow, then fatals on save).

### Decision 3: Hardcoded OAuth App client ID
**Context:** `"7b56a77c7dfba0800524"` is committed at `client.go:23`.
**Implementation:** This is a registered public GitHub OAuth App. Public client IDs for device flows are intentional — the flow is designed for this use case and the client secret is never needed.
**Trade-offs:** Correct approach for CLI tools. No security risk; worth a comment in the code.

---

## Current State

### What's Working
- Full device flow and keyring persistence work on desktop macOS/Windows/Linux
- `GITHUB_TOKEN` env var bypasses the flow entirely (test and CI friendly)
- Token survives process restarts via OS keyring

### Known Issues
- `startOAuthFlow` panics on any network error or user cancellation instead of returning a clean error (`client.go:32`, `40`)
- `saveToken` is called unconditionally after a keyring hit, re-writing the keyring entry on every non-env-var run (`client.go:144`)
- Headless/server use: keyring failure silently triggers device flow, then `log.Fatal` on save — the root cause (no keyring) is never reported
- No token refresh or expiry detection — a stale stored token causes silent API failures
- Discarded `getToken` error provides no diagnostic on keyring failure (`client.go:136–138`)

### Technical Debt
- Zero test coverage for `startOAuthFlow`, `saveToken`, `getToken`
- `admin:org` scope is hardcoded; users who don't need org access cannot opt out
- OAuth scopes comment would clarify why `admin:org` is included (needed for org migration feature)

---

## Future Enhancements

### High Priority
- [ ] Fix `startOAuthFlow` to return `(string, error)` rather than panicking (`client.go:32`, `40`)
- [ ] Fix `saveToken` unconditional call — only call when token is freshly obtained from device flow (`client.go:144`)
- [ ] Add test coverage for the OAuth/keyring path using interfaces/mocks

### Medium Priority
- [ ] Distinguish "item not found" from "keyring unavailable" in `getToken` — print a clear message for headless environments
- [ ] Add `--no-keyring` flag for headless/CI use
- [ ] Add a user-facing message when the stored token appears expired (401 response)

### Low Priority / Nice to Have
- [ ] Add a comment explaining the hardcoded client ID is intentionally public (`client.go:23`)
- [ ] Allow scope narrowing — omit `admin:org` when org migration is not requested
- [ ] Add `gitbackup logout` or `gitbackup token clear` subcommand to remove keyring entry

---

## Testing

### Current Coverage (`client_test.go`)
- `newClient` returns the correct concrete type for all four services and the unknown-service case
- GitHub Enterprise `BaseURL` is set correctly
- GitLab custom host appends `/api/v4/`
- Bitbucket `BITBUCKET_TOKEN` path sets `gitHostToken`

### Testing Gaps
- `startOAuthFlow` — no coverage; requires mocking `device.RequestCode` / `device.PollToken`
- `saveToken` / `getToken` — no coverage; requires an in-memory keyring mock
- `getOrCreateGitHubToken` — only exercised via `GITHUB_TOKEN` env var in all existing tests (bypasses all fallback logic)
- Keyring-unavailable path
- Token expiry / stale-token scenarios
- `saveToken` unconditional-call bug
- `BITBUCKET_EMAIL` fallback (only `BITBUCKET_USERNAME` is tested)
- Forgejo default URL construction without a custom host

---

## Documentation

### Current Documentation
- `README.md` documents the `GITHUB_TOKEN` env var and mentions the OAuth App flow
- `README.md` GitHub section documents the OAuth scopes required

### Documentation Needs
- Document headless-server limitation (keyring unavailable → process fatals)
- Document that stored token can go stale and how to clear it manually from the OS keyring
- Add GoDoc on `startOAuthFlow`, `saveToken`, `getToken`, `getOrCreateGitHubToken`

---

## Dependencies

### External Dependencies
- `github.com/cli/oauth v1.2.2` — device flow primitives (`device.RequestCode`, `device.PollToken`)
- `github.com/99designs/keyring v1.2.2` — OS keyring abstraction

### Internal Dependencies
- Called from `newGitHubClient` (`client.go:113`) which is called from `newClient` (`client.go:77`)
- `newClient` is the entry point used by all backup and migration flows

---

## Notes

**Discovered Information:**
- The save-always bug (re-writing keyring on every keyring-hit run) is benign in normal use but adds unnecessary keyring I/O and could cause issues if the keyring prompts the user for a password on write (e.g., some Linux setups with KWallet)
- The `admin:org` scope in `startOAuthFlow` is required by the `github-user-migration` feature for org migration; the two features are implicitly coupled through the OAuth scope

**Retrospective Assessment:**
- The device flow implementation is functionally correct for desktop use
- The headless-server case is the main operational gap
- Zero test coverage for the core auth paths is the main quality gap

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature github-oauth-device-flow` to begin making improvements.*
