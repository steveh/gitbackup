# backup-error-non-fatal-continuation — Implementation

## Core swallow site

`git_repository_clone.go:53–59` — the goroutine dispatched per repository:

```go
go func(repo *Repository) {
    stdoutStderr, err := backUp(c.backupDir, repo, c.bare, &wg)
    if err != nil {
        log.Printf("Error backing up %s: %s\n", repo.Name, stdoutStderr)
    }
    <-tokens
}(repo)
```

On error: `stdoutStderr` (the raw git subprocess output) is logged via `log.Printf`; `err` itself is not printed. Both values are then discarded. There is no channel send, no counter increment, no flag set. The goroutine exits cleanly.

`handleGitRepositoryClone` returns `nil` unconditionally at `git_repository_clone.go:61`. The CLI action at `main.go:52` therefore sees no error regardless of how many repos failed.

## `backUp` error propagation

`backUp` (`backup.go:33–47`) dispatches to either `updateExistingRepo` or `cloneNewRepo` and returns their result directly via `return stdoutStderr, err`. It does no logging on failure. `cmd.CombinedOutput()` at `backup.go:69` and `backup.go:99` provides both bytes and error for the caller.

One exception: `cloneNewRepo` calls `log.Fatalf` at `backup.go:88` on URL parse failure, terminating the process immediately. This is inconsistent with the non-fatal design.

Private repo short-circuit: `cloneNewRepo` returns `(nil, nil)` at `backup.go:78–80` when `repo.Private && *ignorePrivate`. The goroutine sees `err == nil` and logs nothing — the skip is silent.

## Concurrency and synchronisation

- Semaphore channel `tokens` (capacity `MaxConcurrentClones = 20`, `main.go:13`) at `git_repository_clone.go:25`: `tokens <- true` before launch, `<-tokens` at goroutine exit.
- `sync.WaitGroup wg`: `wg.Add(1)` at `git_repository_clone.go:52` before goroutine launch; `defer wg.Done()` inside `backUp` at `backup.go:34`.
- `defer wg.Wait()` at `git_repository_clone.go:19` — textually at the top of the function, executes after `return nil` at line 61.

There is no error channel and no shared error state. `log.Printf` is goroutine-safe.

## Pre-flight fatal paths (not subject to non-fatal-continuation)

- `checkGitAvailability` (`git_repository_clone.go:13–15`): error returned immediately, exits with code 1.
- `getRepositories` (`git_repository_clone.go:32–44`): error returned immediately, exits with code 1.
- URL parse failure in `cloneNewRepo` (`backup.go:88`): `log.Fatalf`, exits with code 1.

## `ignorePrivate` placement

`ignoreFork` is filtered before goroutine dispatch (inside `getRepositories`). `ignorePrivate` is filtered **after** dispatch, inside `cloneNewRepo` at `backup.go:77`. Every private repo consumes a goroutine slot before being silently skipped.

## Process exit code

Always 0 after a successful run of `handleGitRepositoryClone`, regardless of per-repo failures. The `main.go:88–91` `log.Fatal` path is only reached if `handleGitRepositoryClone` itself returns a non-nil error, which it never does after goroutine dispatch begins.
