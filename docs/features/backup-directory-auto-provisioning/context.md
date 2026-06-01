# Backup Directory Auto-Provisioning - Context & Decisions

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

- `backup.go:102–138` — `setupBackupDir`, `createBackupRootDirIfRequired`
- `main.go:23–28` — `knownServices` map (service name → default hostname)
- `options.go:29–32`, `options.go:207` — `--backupdir` flag and `setupBackupDir` call site
- `config.go:7` — `appConfig.backupDir`
- `config_file.go:42`, `config_file.go:131` — YAML `backup_dir` field and mapping
- `backup_test.go:141–246` — `TestSetupBackupDir`

---

## Important Decisions

- **githost appended to base path** — prevents collisions when multiple services share the same `--backupdir`.
- **`setupBackupDir` called inside `buildConfig`** (`options.go:207`) — not in each service handler. Side effect (dir creation) occurs during config build.
- **`afero` for FS abstraction** — `appFS` package-level var swapped in tests; standard pattern in this codebase.
- **`path.Join` used instead of `filepath.Join`** — latent Windows bug; same issue in `getRepoDir`.

---

## Gotchas & Learnings

- `validateConfig` runs *after* `setupBackupDir` (`options.go:207` then `options.go:213`). An unknown service name causes directory creation with `gitHost = ""` before validation rejects the config.
- `url.Parse` in Go rarely returns an error; the `panic` at `backup.go:111` is effectively dead code today but is still a bad pattern.
- `log.Fatal` at `backup.go:122` makes the `gethomeDir` error branch untestable without refactoring to return an error.

---

*This context file was created retrospectively by analysing existing code.*
