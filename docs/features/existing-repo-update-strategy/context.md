# Existing Repo Update Strategy - Context & Decisions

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

- `backup.go:61–70` — `updateExistingRepo`: selects `git pull` vs `git remote update --prune`
- `backup.go:33–47` — `backUp`: existence check, dispatches to update or clone
- `backup.go:73–100` — `cloneNewRepo`: initial clone (bare = `--mirror`, non-bare = plain)
- `backup.go:50–58` — `getRepoDir`: target path derivation (`.git` suffix for bare)
- `backup.go:15–20` — injected vars for testability
- `backup_test.go:39–139` — `TestBackup`, `TestBareBackup`, subprocess validators
- `git_repository_clone.go:10–62` — sole caller of `backUp`; owns concurrency semaphore
- `config.go:11` — `appConfig.bare bool`
- `options.go:33–48` — `--bare` CLI flag
- `config_file.go:45` — `fileConfig.Bare` YAML key

---

## Important Decisions

**`git pull` vs `git fetch --all --prune` for non-bare:**
Non-bare repos use `git pull`, which only updates the checked-out branch. For a backup tool this is a gap — other branches silently diverge. The bare path correctly uses `--mirror` + `remote update --prune` for full ref fidelity.

**Single `bare` boolean drives three behaviours:**
Directory suffix (`.git`), clone command (`--mirror`), and update command (`remote update --prune`) all derive from the same flag. Consistent but means switching `bare` between runs leaves orphaned directories silently.

**`execCommand` / `appFS` injection pattern:**
All external calls go through package-level vars (`backup.go:16–20`) swapped in tests. This is the codebase-wide testability pattern; `updateExistingRepo` follows it consistently.

---

## Gotchas & Learnings

- Switching `--bare` between runs does not clean up the old directory. `<name>` and `<name>.git` can coexist silently.
- `cloneNewRepo` calls `log.Fatalf` on URL parse error (`backup.go:88`). Inside a goroutine this kills the whole process and bypasses `WaitGroup` / semaphore cleanup.
- Subprocess test helpers use positional `os.Args` index checks (`backup_test.go:110, 134`) — fragile if the test binary is invoked with extra flags.
- The non-bare update test (`TestBackup`) only tests the clone path of a new repo; it does not exercise `updateExistingRepo` for the non-bare case.

---

*This context file was created retrospectively by analyzing existing code.*
