# SSH/HTTPS Clone URL Selection - Context & Decisions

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

- `helpers.go:77–83` — `getCloneURL` helper (canonical URL selection logic)
- `helpers_test.go:7–36` — unit tests for `getCloneURL`
- `main.go:18` — package-level global `var useHTTPSClone *bool`
- `git_repository_clone.go:22` — writes global from `appConfig`
- `github.go:41–49,80–88` — callers
- `gitlab.go:59` — caller (uses wrong URL field; see gotchas)
- `bitbucket.go:49` — caller
- `forgejo.go:67` — caller
- `user_data.go:279–283` — inline duplicate (DRY violation)
- `backup.go:82–91` — reads same global for credential injection (separate concern)
- `options.go:42–44` — CLI flag `--use-https-clone`
- `config_file.go:44,73,134` — YAML key `use_https_clone`, default `false`

---

## Important Decisions

**`*bool` global instead of `bool`:** The pointer allowed `nil` as a "not yet set" sentinel. In practice the nil state is unreachable at runtime because `git_repository_clone.go:22` always sets the global before any listing function runs. The pointer is now a historical artefact.

**URL selection at list time:** `getCloneURL` is called inside per-service listing functions, so `Repository.CloneURL` already carries the final URL when `backUp` is called. `backup.go` only injects credentials on top of the already-selected HTTPS URL.

---

## Gotchas & Learnings

- `user_data.go:279` contains an inline duplicate of `getCloneURL` instead of calling the helper. Any change to the selection logic must be applied in both places until this is fixed.
- `gitlab.go:59` passes `repo.WebURL` as the HTTPS URL. The correct field is `repo.HTTPURLToRepo`. Currently identical for most repos but semantically wrong.
- The guard at `git_repository_clone.go:28` has an inverted condition: `c.ignorePrivate` should be `!c.ignorePrivate`.
- `backup.go:82–91` re-checks `useHTTPSClone` for credential injection — this is a separate concern from URL selection but is coupled to the same global.

---

*This context file was created retrospectively by analysing existing code.*
