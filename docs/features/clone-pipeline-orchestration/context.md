# Clone Pipeline Orchestration - Context & Decisions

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

- `git_repository_clone.go` — entire orchestrator (10–62)
- `main.go:13` — `MaxConcurrentClones` constant; `main.go:35–54` — CLI action caller
- `backup.go:22–29` — `checkGitAvailability`; `backup.go:33–47` — `backUp` leaf
- `repositories.go:40–81` — `getRepositories` service dispatcher
- `helpers.go:14–54` — `getUsername` per-service resolver

---

## Important Decisions

**Global variable mutation as configuration:** `useHTTPSClone`, `ignorePrivate`, and `gitHostUsername` are written by `handleGitRepositoryClone` and read in `backup.go`/`helpers.go`. Avoids touching multiple call sites but makes the function non-reentrant.

**Semaphore channel for concurrency:** Bounded by `MaxConcurrentClones = 20` (package constant, `main.go:13`). Not user-configurable.

**`defer wg.Wait()` at function entry:** All goroutines complete before returning to `main.go`; the return value only covers pre-dispatch errors.

**Per-repo non-fatal continuation:** Clone/update failures are logged and discarded at `git_repository_clone.go:55–57`. Process exits 0 regardless of how many repos fail.

---

## Gotchas & Learnings

- **Inverted username guard** (`git_repository_clone.go:28`): fires when `ignorePrivate && useHTTPSClone` — the case where a username is least necessary. Intended guard should fire when `!ignorePrivate && useHTTPSClone`.
- **`getUsername` called unconditionally**: one live API round-trip even when SSH cloning is in use.
- **`log.Fatalf` in `getUsername`** (`helpers.go:24,31,38,46`): bypasses error propagation and prevents unit testing of `handleGitRepositoryClone`.
- **Zero test coverage** for `handleGitRepositoryClone` itself.

---

*This context file was created retrospectively by analysing existing code.*
