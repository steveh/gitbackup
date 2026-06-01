# Bitbucket Email/Token Credential Fallback - Context & Decisions

**Last Updated:** 2026-05-31
**Current Phase:** Retrospective Documentation
**Status:** Documented (Existing Feature)

---

## Quick Status

**What's Done:**
- Feature fully implemented (`client.go:173–204`)
- Retrospective documentation created

**What's Next:**
- Fix `handleValidateConfig` to accept `BITBUCKET_EMAIL` (most impactful user-facing bug)
- See implementation.md for full improvement list

**Blockers:**
- None

---

## Key Files

- `client.go:173–204` — `newBitbucketClient`: credential resolution + client construction
- `main.go:17–20` — `gitHostToken`, `gitHostUsername` package globals
- `backup.go:83–90` — HTTPS clone URL embeds `gitHostToken`
- `config_file.go:215` — `handleValidateConfig` credential check (currently misses `BITBUCKET_EMAIL`)

---

## Important Decisions

**Email over username:** `BITBUCKET_EMAIL` is checked first because modern Atlassian API tokens are scoped to an email-identified account. `BITBUCKET_USERNAME` is a backwards-compat fallback for legacy app-password setups. Documented in code comment at `client.go:174–177`.

**Token over password:** `BITBUCKET_TOKEN` is preferred; `BITBUCKET_PASSWORD` is the legacy alias for app passwords.

**log.Fatal on missing credentials:** Consistent with the rest of the codebase. Prevents unit testing in isolation without subprocess faking.

---

## Gotchas & Learnings

- `bitbucketEmailOrUsername` is passed to `bitbucket.NewBasicAuth` but is **not** assigned to `gitHostUsername`. HTTPS clone URLs therefore embed the token but an empty username. Whether Bitbucket endpoints accept this needs verification.
- `handleValidateConfig` (`config_file.go:215`) only checks `BITBUCKET_USERNAME`, not `BITBUCKET_EMAIL`. Users using the recommended modern credential will get a false validation failure.
- No unit tests exist for any of the four env var paths.

---

*This context file was created retrospectively by analyzing existing code.*
