# backup-error-non-fatal-continuation — Context

## What it does

Per-repository clone and update errors are logged and discarded so a transient failure on one repo (network error, authentication issue, non-zero git exit) does not abort the remaining repos in the run. The design intent is best-effort backup: keep going, log what failed.

## Known issues

**Process always exits 0 on per-repo failures.** Any monitoring or CI system invoking `gitbackup` cannot detect partial failures by exit code. `handleGitRepositoryClone` returns `nil` unconditionally after dispatching goroutines (`git_repository_clone.go:61`).

**`err.Error()` is not printed.** The log line at `git_repository_clone.go:56` prints `stdoutStderr` (git subprocess output) but omits `err.Error()`. When `stdoutStderr` is empty (e.g. process failed to start), the log line body is blank.

**No failure summary.** There is no end-of-run log message reporting how many repos succeeded or failed. Operators must parse all log lines.

**`log.Fatalf` in `cloneNewRepo` on URL parse failure** (`backup.go:88`) terminates the process immediately, inconsistent with the non-fatal design. A network failure is non-fatal; an invalid URL is process-fatal.

**`ignorePrivate` filtering is inside the goroutine, not pre-dispatch.** Every private repo consumes a semaphore slot before being silently skipped. Inconsistent with `ignoreFork`, which is pre-filtered.

**`wg.Done()` ownership is inside `backUp`, not the goroutine.** `wg.Add(1)` is at the call site (`git_repository_clone.go:52`) but `defer wg.Done()` is in `backUp` (`backup.go:34`). Calling `backUp` without a prior `wg.Add(1)` panics with a negative counter.

## Test coverage

No test exercises the error-continuation path. `TestBackup` and `TestBareBackup` (`backup_test.go:39–103`) cover success paths only. There is no test that injects a failing git command and asserts that: (a) `backUp` returns a non-nil error, (b) the error is logged, (c) the loop continues to the next repo, and (d) `handleGitRepositoryClone` returns `nil`.
