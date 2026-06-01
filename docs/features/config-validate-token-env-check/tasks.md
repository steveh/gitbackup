# config-validate-token-env-check — Tasks

## Bugs

### B1 — `validate` false-positive for `BITBUCKET_EMAIL`-only users
`config_file.go:215` checks only `BITBUCKET_USERNAME`. Runtime (`client.go:178`) accepts `BITBUCKET_EMAIL` first. A user who sets only `BITBUCKET_EMAIL` fails validation but succeeds at runtime.

Fix: mirror the runtime OR-check in the validate path:
```go
if os.Getenv("BITBUCKET_EMAIL") == "" && os.Getenv("BITBUCKET_USERNAME") == "" {
    errors = append(errors, "BITBUCKET_EMAIL or BITBUCKET_USERNAME environment variable not set")
}
```

### B2 — `gitHostUsername` dead variable
`main.go:20` declares `var gitHostUsername string` but it is never written or read. Remove it.

## Improvements

### I1 — Add token check to `validateConfig`
`options.go:212` runs on every backup invocation but does not check tokens. A missing token produces a `log.Fatal` deep in the constructor with no config context. Add a token-presence check to `validateConfig` (or its call site `main.go:40`) so operators see a clear error before client construction.

### I2 — Return errors from constructors instead of `log.Fatal`
`client.go:141,155,182,190,209` all call `log.Fatal`, making the missing-token paths untestable and bypassing deferred cleanup. Return `(client, error)` and let `newClient` propagate the error to the caller.

### I3 — Add `--no-interactive` / env escape hatch for GitHub OAuth flow
A missing `GITHUB_TOKEN` in a CI environment triggers an interactive OAuth browser flow that hangs. Add a flag or env var (`GITBACKUP_NO_OAUTH=1`) that causes `getOrCreateGitHubToken` to return an error instead of starting the device flow.

### I4 — Remove `gitHostToken` side effect; return token explicitly
`client.go:114,158,194,218` write to `gitHostToken` as a side effect of constructors. Return the token as a value to remove the global dependency.

### I5 — Fix Forgejo spurious log line
`client.go:220` logs `"Creating forgejo client <url>"` unconditionally. No equivalent exists for other services. Remove or add equivalent logging to all services.

### I6 — Test missing-token paths for validate subcommand
Add tests for:
- `validate` with only `BITBUCKET_EMAIL` set (covers B1 after fix)
- `validate` with Forgejo token absent
- `validate` with Bitbucket token/password absent
