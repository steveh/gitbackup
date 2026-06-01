# Concurrent Clone Worker Pool - Context & Decisions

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

- `main.go:13` — `MaxConcurrentClones = 20` constant
- `git_repository_clone.go:18–59` — semaphore channel creation and dispatch loop
- `backup.go:33–34` — `backUp` accepts `*sync.WaitGroup` and calls `defer wg.Done()`

---

## Important Decisions

- Buffered channel used as counting semaphore (standard Go idiom, no external dependency)
- `wg.Add(1)` is called in the main goroutine after token acquisition, before `go func()`, to avoid a race with `wg.Wait()`
- Semaphore is local to `handleGitRepositoryClone`; `backUp` has no knowledge of it

---

## Gotchas & Learnings

- Semaphore channel capacity is the literal `20`, not a reference to `MaxConcurrentClones` — they can drift
- `log.Fatalf` in `cloneNewRepo` (`backup.go:88`) calls `os.Exit(1)` directly, skipping `wg.Done()` — would deadlock `wg.Wait()` if triggered inside a goroutine
- Package-level globals (`useHTTPSClone`, `gitHostToken`, etc.) are written before goroutines start; race-safe today but not enforced by the type system

---

*This context file was created retrospectively by analysing existing code.*
