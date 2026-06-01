# Bitbucket Workspace Auth - Context & Decisions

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

- `client.go:173–204` — `newBitbucketClient`: credential resolution and client construction
- `bitbucket.go:11–60` — `getBitbucketRepositories`: workspace iteration and repo listing
- `bitbucket.go:62–83` — `extractBitbucketCloneURLs`: clone URL extraction from untyped link map
- `helpers.go:37–43` — `getUsername`: Bitbucket username lookup for HTTPS clone injection
- `repositories.go:68–72` — dispatch from `getRepositories` to `getBitbucketRepositories`
- `config_file.go:214–220` — `handleValidateConfig`: Bitbucket env var checks (incomplete)
- `bitbucket_test.go` — clone URL extraction tests
- `repositories_test.go:237–263` — `TestGetBitbucketRepositories` happy path
- `client_test.go:65–83` — `TestNewBitbucketClientWithToken`

---

## Important Decisions

**Email vs Username:** Atlassian API tokens are scoped to the Atlassian account, identified by email. `BITBUCKET_EMAIL` is preferred; `BITBUCKET_USERNAME` is retained for backwards compatibility with legacy app-password setups.

**Manual workspace slugs:** Atlassian removed the workspace enumeration API endpoints (CHANGE-2770 / CHANGE-3022) on April 14, 2026. `BITBUCKET_WORKSPACES` (comma-separated slugs) is now the only supported path. This is fatal at startup if absent.

**Auto-pagination:** `go-bitbucket v0.9.95` auto-paginates `ListForAccount` when `RepositoriesOptions.Page` is nil (the default). No manual pagination loop is needed.

---

## Gotchas & Learnings

- `handleValidateConfig` does not check `BITBUCKET_WORKSPACES`. A clean `validate` pass does not guarantee a successful backup run for Bitbucket.
- `handleValidateConfig` checks `BITBUCKET_USERNAME` only, not `BITBUCKET_EMAIL`. Users using the recommended email path get a false-negative from `validate`.
- `extractBitbucketCloneURLs` uses unchecked `.(string)` type assertions (`bitbucket.go:75,79`). These will panic if the API returns a clone entry without an `href` key.
- `teardownRepositoryTests` leaks `BITBUCKET_WORKSPACES` into the test process environment.
- App passwords (`BITBUCKET_PASSWORD`) are being deprecated by Atlassian (June 9, 2026).

---

*This context file was created retrospectively by analyzing existing code.*
