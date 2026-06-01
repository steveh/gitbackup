# runtime-config-validation — Tasks

## Correctness

1. **Scope the GitLab membership check to GitLab** (`options.go:217`). Add `c.service == "gitlab" &&` before `!validGitlabProjectMembership(...)` to avoid validating a GitLab-specific field for GitHub/Bitbucket/Forgejo users.

2. **Fix double-print on error exit** (`main.go:89–90`). Both `fmt.Fprintf(os.Stderr, ...)` and `log.Fatal` print the error. Remove the `fmt.Fprintf` call and let `log.Fatal` handle output, or replace `log.Fatal` with `os.Exit(1)` after the `fmt.Fprintf`.

## Completeness

3. **Add `gitlabProjectVisibility` validation** (`options.go`). Valid values `"internal"`, `"public"`, `"private"` are checked in `handleValidateConfig` (`config_file.go:192–194`) but not here. A user who passes `--gitlab.projectVisibility=invalid` gets no error until the GitLab API rejects the query.

4. **Add `githubRepoType` validation** (`options.go`). Valid values `"all"`, `"owner"`, `"member"`, `"starred"` are checked in `handleValidateConfig` (`config_file.go:188–190`) but not here.

5. **Add `forgejoRepoType` validation** (`options.go`). Valid values `"user"`, `"starred"` are checked in `handleValidateConfig` (`config_file.go:199–201`) but not here.

## Tests

6. Add a direct unit test for `validateConfig` covering: unknown service, empty service, all four known services, invalid GitLab membership type, valid GitLab membership type, and the GitLab-only scoping (task 1).
