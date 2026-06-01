# authenticated-username-api-lookup — Tasks

## Bugs

**1. Guard condition is logically inverted (`git_repository_clone.go:28`)**
Condition is `ignorePrivate && useHTTPSClone`. Should be `!ignorePrivate && useHTTPSClone`. The dangerous case (private repos + HTTPS + empty username) is not guarded. Fix: invert `ignorePrivate` in the condition.

**2. Empty username passes through silently when guard is false**
Even with the corrected condition, `ignorePrivate=false, useHTTPSClone=true, username=""` constructs a malformed clone URL `https://:token@host/path`. Fix: check `len(gitHostUsername) == 0 && c.useHTTPSClone` unconditionally (regardless of `ignorePrivate`) and return an error.

**3. `*user.Login` nil dereference on GitHub path (`helpers.go:26`)**
If the GitHub API returns a non-nil `user` with a nil `Login` pointer, the function panics. Fix: check `user.Login == nil` before dereferencing and return a descriptive error.

**4. `log.Fatal` missing separator (`helpers.go:24,33,40,47`)**
`log.Fatal("Error retrieving username", err.Error())` produces `Error retrieving username<error>`. Fix: use `log.Fatalf("Error retrieving username: %s", err.Error())`.

**5. Unknown service returns `""` silently (`helpers.go:52`)**
No log entry, no error. Fix: add a default case that calls `log.Fatalf("unknown service: %s", service)` or, if `getUsername` is refactored to return an error, return `fmt.Errorf`.

## Design improvements

**6. Move `gitHostUsername` into `appConfig`**
Add a `gitHostUsername string` field to `appConfig` (`config.go`). Set it in `buildConfig` or early in `handleGitRepositoryClone`. Remove the package-level global. This makes the value testable and visible through the config struct.

**7. Cache Forgejo user info**
`GetMyUserInfo()` is called twice per Forgejo run with `starred` type — once in `getUsername` and once in `getForgejoRepositories` (`forgejo.go:18`). If `gitHostUsername` moves into `appConfig`, a `gitHostUserID` field can accompany it for Forgejo, eliminating the second round-trip.

**8. Refactor `getUsername` to return `(string, error)` instead of calling `log.Fatal`**
The caller (`handleGitRepositoryClone`) already propagates errors via `return err`. Returning an error from `getUsername` would make all four service paths testable and would eliminate `os.Exit` bypass of deferred cleanup.

## Testing gaps

**9. No tests for `getUsername` (`helpers_test.go`)**
Add table-driven tests using mock clients for all four services covering: success path, API error path, unknown service string.

**10. No test for the empty-username guard in `handleGitRepositoryClone` (`git_repository_clone.go:28`)**
Once the guard condition is corrected, add a test that injects an empty username and asserts the error is returned.

**11. No test for HTTPS clone URL construction with empty username (`backup.go:90`)**
Add a test asserting that a well-formed URL is produced and that a malformed URL (empty username) is rejected before reaching the git command.
