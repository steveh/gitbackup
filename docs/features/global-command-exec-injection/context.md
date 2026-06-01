# Global Command Exec Injection - Context & Decisions

**Last Updated:** 2026-05-31
**Current Phase:** Retrospective Documentation
**Status:** Documented (Existing Feature)

---

## Quick Status

**What's Done:**
- Feature fully implemented (existing code in `backup.go:16–20`)
- Retrospective documentation created

**What's Next:**
- Review for potential improvements (see implementation.md)

**Blockers:**
- None

---

## Key Files

- `backup.go:16–20` — the five injection variable declarations
- `backup.go:24,38,65,67,95,97,119,137` — all call sites
- `backup_test.go:15–37` — subprocess-pattern command fakes
- `backup_test.go:39–103` — `TestBackup`, `TestBareBackup`
- `backup_test.go:141–246` — `TestSetupBackupDir`
- `backup_test.go:248–281` — `TestCheckGitAvailability`

---

## Important Decisions

**Package-level vars over interfaces:** `package main` has no constructor; vars are the zero-friction path to testability without signature changes.

**afero for filesystem:** Provides `OsFs` (production) and `MemMapFs` (tests) with a single `Fs` interface, avoiding hand-rolled abstraction.

**Subprocess fake pattern for exec.Command:** `*exec.Cmd` is a concrete struct — fakes return a real `Cmd` that re-runs the test binary with a helper flag to assert arguments and exit.

---

## Gotchas & Learnings

- `appFS` and `gethomeDir` are not restored after `TestBackup`, `TestBareBackup`, or `TestSetupBackupDir`. Tests after them in the same binary run get the memory FS / fake home dir. No failure today because test order is stable, but it is a correctness hazard.
- The HTTPS credential-injection path in `cloneNewRepo:83–90` is not covered — it depends on four bare globals (`ignorePrivate`, `useHTTPSClone`, `gitHostToken`, `gitHostUsername`) in `main.go:17–20` that are outside the injection pattern.
- Subprocess fakes assert argument positions by integer index; any argument layout change silently shifts the indices.
- `afero` is not applied in `config_file.go`, `user_data.go`, or `options.go` — those files use `os.*` directly.

---

*This context file was created retrospectively by analyzing existing code.*
