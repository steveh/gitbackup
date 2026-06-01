# backup-error-non-fatal-continuation — Tasks

## Bugs / incorrect behaviour

1. **Process exits 0 on per-repo failures** (`git_repository_clone.go:61`): accumulate a failure count (atomic int or error channel) and return a non-nil error from `handleGitRepositoryClone` when any repo fails, so `main.go:88–91` exits with code 1.

2. **`err.Error()` not printed in error log** (`git_repository_clone.go:56`): change the `log.Printf` to `log.Printf("Error backing up %s: %s\n%s", repo.Name, err, stdoutStderr)` so the error string is always included.

3. **`log.Fatalf` on URL parse failure is inconsistent with non-fatal design** (`backup.go:88`): return an error instead of calling `log.Fatalf`, so the URL-parse failure follows the same log-and-continue path as all other per-repo failures.

4. **`ignorePrivate` filtered post-dispatch** (`backup.go:77`): move the private check into the dispatch loop at `git_repository_clone.go:50` (before `wg.Add(1)` and `tokens <- true`) so private repos do not consume semaphore slots. Alternatively, add it to `getRepositories` alongside `ignoreFork`.

## Design / maintainability

5. **No failure summary**: after `wg.Wait()`, emit `log.Printf("Backup complete: %d succeeded, %d failed", succeeded, failed)` using the accumulated counters from item 1.

6. **`wg.Done()` ownership**: move `defer wg.Done()` from `backUp` (`backup.go:34`) into the goroutine at `git_repository_clone.go` and remove `wg` from `backUp`'s parameter list. Co-locates `wg.Add`/`wg.Done` in the same goroutine.

7. **`defer wg.Wait()` placement** (`git_repository_clone.go:19`): replace with an explicit `wg.Wait()` call after the dispatch loop, immediately before `return`, to make the control flow visible at the point of use.

## Missing test coverage

8. **Error-continuation path**: add a test that injects a failing `execCommand` stub for one repo and a succeeding stub for another, then asserts `handleGitRepositoryClone` returns nil (or, after fix #1, a non-nil error) and the error is logged.

9. **Exit code on partial failure**: after fix #1, add a test asserting that the CLI action returns an error when at least one repo fails.

10. **Silent private-repo skip**: add a test that sets `ignorePrivate=true`, provides a mix of private and public repos, and asserts no clone is attempted for private repos.
