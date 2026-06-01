# Bitbucket Email/Token Credential Fallback - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

`newBitbucketClient` (`client.go:173–204`) resolves Bitbucket credentials from two env var pairs before constructing the API client. Identity is resolved as `BITBUCKET_EMAIL` → `BITBUCKET_USERNAME` (the latter for legacy app-password setups). The credential/secret is resolved as `BITBUCKET_TOKEN` → `BITBUCKET_PASSWORD`. The resolved token is assigned to the package-global `gitHostToken`, which is later embedded in HTTPS clone URLs by `cloneNewRepo`. The feature is distinct from workspace listing (`bitbucket-workspace-auth`), which runs after the client is already constructed.

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals

- Support both modern Atlassian API-token auth (`BITBUCKET_EMAIL` + `BITBUCKET_TOKEN`) and legacy app-password auth (`BITBUCKET_USERNAME` + `BITBUCKET_PASSWORD`) from a single code path.
- Surface a clear fatal error when required credentials are absent.
- Assign the resolved token to `gitHostToken` so HTTPS clone URLs embed credentials automatically.

### Success Criteria

- [x] `BITBUCKET_EMAIL` preferred over `BITBUCKET_USERNAME` for identity
- [x] `BITBUCKET_TOKEN` preferred over `BITBUCKET_PASSWORD` for secret
- [x] Fatal error if either resolved value is empty
- [x] `gitHostToken` set to the resolved secret for downstream HTTPS clone URL injection
- [ ] `handleValidateConfig` accepts `BITBUCKET_EMAIL` as a valid credential signal (currently only checks `BITBUCKET_USERNAME`)
- [ ] Unit tests for each fallback path in isolation

---

## Current Architecture

### Key Components

| File | Lines | Role |
|---|---|---|
| `client.go` | 173–204 | `newBitbucketClient` — credential resolution + client construction |
| `main.go` | 17–20 | `gitHostToken`, `gitHostUsername` package globals that receive resolved values |
| `backup.go` | 83–90 | `cloneNewRepo` — embeds `gitHostToken`/`gitHostUsername` in HTTPS clone URLs |
| `helpers.go` | 14–54 | `getUsername` — sets `gitHostUsername` for GitHub/GitLab/Forgejo (Bitbucket path not present) |
| `config_file.go` | 215 | `handleValidateConfig` — checks `BITBUCKET_USERNAME` but not `BITBUCKET_EMAIL` |

### Data Flow

```
env: BITBUCKET_EMAIL or BITBUCKET_USERNAME
  → bitbucketEmailOrUsername  (local var, client.go:178–184)
  → bitbucket.NewBasicAuth(username, token)  (API auth)

env: BITBUCKET_TOKEN or BITBUCKET_PASSWORD
  → bitbucketPasswordOrToken  (local var, client.go:186–192)
  → gitHostToken = bitbucketPasswordOrToken  (client.go:194, package global)
  → HTTPS clone URL: <scheme>://<username>:<gitHostToken>@<host>/...  (backup.go:83–90)
```

Note: `bitbucketEmailOrUsername` is used only for the API client constructor — it is **not** assigned to `gitHostUsername`. The HTTPS clone URL therefore embeds `gitHostToken` but an empty username (since `gitHostUsername` is only set for GitHub, GitLab, and Forgejo via `getUsername`).

### Integration Points

- `newBitbucketClient` is called from the service client factory in `client.go` when `service == "bitbucket"`.
- The constructed client is passed to workspace listing (`bitbucket.go:22–59`).
- `gitHostToken` set here is consumed by `cloneNewRepo` for HTTPS URL credential injection.

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

```go
// client.go:178–192
bitbucketEmailOrUsername := os.Getenv("BITBUCKET_EMAIL")
if bitbucketEmailOrUsername == "" {
    bitbucketEmailOrUsername = os.Getenv("BITBUCKET_USERNAME")
}
if bitbucketEmailOrUsername == "" {
    log.Fatal("BITBUCKET_EMAIL or BITBUCKET_USERNAME environment variable not set")
}

bitbucketPasswordOrToken := os.Getenv("BITBUCKET_TOKEN")
if bitbucketPasswordOrToken == "" {
    bitbucketPasswordOrToken = os.Getenv("BITBUCKET_PASSWORD")
}
if bitbucketPasswordOrToken == "" {
    log.Fatal("BITBUCKET_TOKEN or BITBUCKET_PASSWORD environment variable not set")
}

gitHostToken = bitbucketPasswordOrToken
```

### Phase 2: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: Email preferred over username for identity

**Context:** Modern Atlassian API tokens are scoped to an Atlassian account identified by email. Legacy app-password setups used a Bitbucket username. The comment at `client.go:174–177` documents this explicitly.

**Implementation:** Check `BITBUCKET_EMAIL` first; fall back to `BITBUCKET_USERNAME`.

**Trade-offs:** Correct for modern setups. However, `bitbucketEmailOrUsername` is only passed to `bitbucket.NewBasicAuth` — it is not assigned to `gitHostUsername`, so HTTPS clone URLs embed the token but no username. This is a silent gap.

### Decision 2: log.Fatal on missing credentials

**Context:** Without credentials the API client cannot be constructed. The code uses `log.Fatal` rather than returning an error.

**Trade-offs:** Simple; consistent with other fatal-error uses in the codebase. Prevents unit testing the credential validation logic in isolation without subprocess faking.

---

## Current State

### What's Working

- Modern Atlassian API-token auth (`BITBUCKET_EMAIL` + `BITBUCKET_TOKEN`) works correctly.
- Legacy app-password auth (`BITBUCKET_USERNAME` + `BITBUCKET_PASSWORD`) falls back correctly.
- Clear fatal messages when credentials are absent.
- `gitHostToken` is set for HTTPS clone URL injection.

### Known Issues

1. **`handleValidateConfig` does not accept `BITBUCKET_EMAIL`** (`config_file.go:215`): the validate subcommand only checks `BITBUCKET_USERNAME`, so users using the recommended modern env var get a false-negative validation failure.
2. **`gitHostUsername` is not set for Bitbucket**: `bitbucketEmailOrUsername` is used for the API client but not assigned to `gitHostUsername`. HTTPS clone URLs embed the token but an empty username — this may cause authentication failures depending on the Bitbucket API endpoint.
3. **Empty-username guard in `git_repository_clone.go:28`** fires only when `ignorePrivate` is also true, so HTTPS clone silently embeds an empty username in other cases.
4. **`log.Fatal` for missing credentials** cannot be tested without subprocess faking; credential validation is not exercised by any unit test.

### Technical Debt

- No unit tests for `BITBUCKET_EMAIL` as sole identity source.
- No unit test for `BITBUCKET_PASSWORD` fallback in isolation.
- Package globals `gitHostToken` / `gitHostUsername` are not reset between tests, creating test-order dependency.
- `BITBUCKET_PASSWORD` env var name is deprecated (Atlassian uses "app password") — no warning surfaced to the user.

---

## Future Enhancements

### High Priority

- [ ] Fix `handleValidateConfig` (`config_file.go:215`) to also accept `BITBUCKET_EMAIL` as a valid identity credential signal
- [ ] Assign `bitbucketEmailOrUsername` to `gitHostUsername` so HTTPS clone URLs embed credentials correctly (or document that Bitbucket HTTPS clones require no username prefix)

### Medium Priority

- [ ] Add unit tests for each fallback path: `BITBUCKET_EMAIL` only, `BITBUCKET_USERNAME` only, `BITBUCKET_TOKEN` only, `BITBUCKET_PASSWORD` only, both missing
- [ ] Return errors from credential resolution instead of `log.Fatal` to enable unit testing and allow callers to handle the failure gracefully

### Low Priority / Nice to Have

- [ ] Surface a deprecation notice when `BITBUCKET_PASSWORD` is used (prefer `BITBUCKET_TOKEN`)
- [ ] Document the credential resolution order in README alongside the current env var table

---

## Testing

### Current Coverage

No unit tests cover the Bitbucket credential fallback logic. `client_test.go` tests GitLab URL parsing only. Integration tests (`test/integration-test.sh`) would exercise this path but are not run in CI.

### Testing Gaps

- `BITBUCKET_EMAIL` sole identity source
- `BITBUCKET_USERNAME` fallback
- `BITBUCKET_TOKEN` sole secret source
- `BITBUCKET_PASSWORD` fallback
- Missing-credential fatal path
- `gitHostToken` assignment verification

---

## Documentation

### Current Documentation

`README.md` documents `BITBUCKET_EMAIL` as the primary env var. The fallback to `BITBUCKET_USERNAME` and the `BITBUCKET_PASSWORD` alias are mentioned.

### Documentation Needs

- `validate` subcommand output should reflect the documented primary env var (`BITBUCKET_EMAIL`).
- `.env.example` should document both pairs with notes on which is preferred.

---

## Dependencies

### External Dependencies

- `github.com/ktrysmt/go-bitbucket` — `bitbucket.NewBasicAuth`
- `os` (stdlib) — env var reads
- `log` (stdlib) — fatal error on missing credentials

### Internal Dependencies

- `main.go:17–20` — `gitHostToken` package global
- `backup.go:83–90` — HTTPS clone URL credential injection
- `config_file.go:215` — validate subcommand credential check (currently misaligned)

---

## Notes

**Discovered Information:**
- `bitbucketEmailOrUsername` is used only for the API client; it is not propagated to `gitHostUsername`. This means the Bitbucket HTTPS clone URL path embeds only the token, not the username. Whether Bitbucket accepts this depends on the specific endpoint — it may silently fail.
- The credential resolution comment at `client.go:174–177` is the only inline documentation explaining the email-vs-username preference.

**Retrospective Assessment:**
- The fallback chain is correct and clearly commented.
- The `validate` subcommand bug is the most user-visible issue: users following the README will see a false failure when running `gitbackup validate`.

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature bitbucket-email-token-credential-fallback` to begin making improvements.*
