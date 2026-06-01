# OS Keyring Token Storage - Context & Decisions

**Last Updated:** 2026-05-31
**Current Phase:** Retrospective Documentation
**Status:** Documented (Existing Feature)

---

## Quick Status

**What's Done:**
- Feature fully implemented (existing code in `client.go`)
- Retrospective documentation created

**What's Next:**
- Review for potential improvements (see `implementation.md`)

**Blockers:**
- None

---

## Key Files

- `client.go:22–23` — `keyringServiceName` and `gitbackupClientID` constants
- `client.go:46–59` — `saveToken(service, token string)`
- `client.go:61–73` — `getToken(service string) (string, error)`
- `client.go:129–146` — `getOrCreateGitHubToken()` — orchestrates env → keyring → OAuth
- `client.go:112–128` — `newGitHubClient` — sole caller of `getOrCreateGitHubToken`
- `go.mod:6–7` — `99designs/keyring v1.2.2`, `cli/oauth v1.2.2`

---

## Important Decisions

**Generic service parameter:** `saveToken`/`getToken` accept a `service string` and derive the keyring key as `service + "_TOKEN"`. This allows the same functions to serve other providers without modification. Currently only `"GITHUB"` is used.

**No `AllowedBackends`:** `keyring.Config` is initialised with only `ServiceName`. The library auto-selects the backend. On systems without a native keyring, it may silently fall back to a file-based plaintext backend.

**Silent error masking:** `getOrCreateGitHubToken` at `client.go:135–138` treats any `getToken` error as "token not found" and falls through to `startOAuthFlow`. This is the most impactful known bug.

---

## Gotchas & Learnings

- On Linux CI without D-Bus Secret Service, `keyring.Open` fails; `getToken` returns the error silently; `startOAuthFlow` is called and hangs waiting for device-flow confirmation. Set `GITHUB_TOKEN` in all CI environments.
- `startOAuthFlow` (`client.go:32`, `client.go:39`) calls `panic(err)` on device-flow failure rather than returning an error.
- `saveToken` is called unconditionally at `client.go:144` even when the token came from the keyring, not from a new OAuth flow.
- The `99designs/keyring` library compiles all backends into the binary. All backend indirect packages are listed in `go.mod:26–36`.

---

*This context file was created retrospectively by analysing existing code.*
