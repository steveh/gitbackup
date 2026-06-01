# GitLab Project Filtering - Context & Decisions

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

- `gitlab.go` — filter logic and API call
- `config.go:22–23` — `appConfig` struct fields
- `options.go:88–100` — CLI flag declarations
- `options.go:166–171` — config-file override logic
- `options.go:211–220` — `validateConfig` (membership only)
- `config_file.go:56–59` — YAML struct
- `config_file.go:191–197` — `handleValidateConfig` (both fields)
- `helpers.go:57–65` — `validGitlabProjectMembership`
- `repositories.go:62–67` — dispatch point

---

## Important Decisions

- `"all"` membership sets `Owned`, `Membership`, and `Starred` simultaneously — no single GitLab API enum for this.
- `"all"` visibility is a sentinel meaning "no filter applied" — not a real GitLab API value.
- `"default"` visibility is an undocumented alias for `"internal"` in the switch statement.

---

## Gotchas & Learnings

- `validateConfig` validates membership but not visibility — asymmetric. Invalid visibility silently falls through to no filter.
- `TestGetGitLabRepositories` in `repositories_test.go` passes visibility in the wrong positional argument position, so the visibility filter path is not actually exercised by that test.
- `repo.Visibility == "private"` string comparison in `gitlab.go:64` works but should use the typed constant.

---

*This context file was created retrospectively by analysing existing code.*
