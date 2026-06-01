# Git Availability Check - Context & Decisions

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

| File | Role |
|---|---|
| `backup.go:22–29` | `checkGitAvailability()` implementation and `lookPath` variable |
| `git_repository_clone.go:12–15` | Sole call site; returns early on failure |
| `backup_test.go:248–280` | `TestCheckGitAvailability` unit tests |

---

## Important Decisions

- `lookPath` is a package-level `var` set to `exec.LookPath` by default. Tests replace it directly and restore via `defer`.
- The resolved binary path from `LookPath` is discarded (`_`). Subsequent `exec.Command("git", ...)` calls use `gitCommand` directly.
- Availability is only checked in the clone path; the GitHub migration path does not need it.

---

## Gotchas & Learnings

- If a test panics between `lookPath` reassignment and `defer`, the global is left in a bad state for subsequent tests.
- The error message prefix `"git command not found in PATH"` is tested; the install hint URL at the end of the message is not.
- Test stubs hard-code the string `"git"` rather than referencing the `gitCommand` package variable — a silent coupling.

---

*This context file was created retrospectively by analysing existing code.*
