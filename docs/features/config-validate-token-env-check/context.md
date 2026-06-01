# config-validate-token-env-check — Context

## Why two check points exist

The `validate` subcommand is a pre-flight sanity check for operators setting up gitbackup — it tells them about missing tokens before they run a backup. The runtime check in `newClient` is the authoritative gate: if the env var is absent and no fallback succeeds, the process exits.

`validateConfig` (`options.go:212`) is called on every backup run but checks only the service name and GitLab membership type. It does not check tokens. This means a missing token on a backup run surfaces as a `log.Fatal` inside the constructor with no config context — the operator does not know whether the issue is a typo in the service name or a missing env var until they see the fatal message.

## GitHub's interactive fallback

GitHub is the only service with a keyring → OAuth device flow fallback (`client.go:135–149`). In CI or non-interactive environments, a missing `GITHUB_TOKEN` will trigger an interactive browser flow that hangs indefinitely. There is no `--no-interactive` flag or env var to suppress this.

The keyring dependency (`github.com/99designs/keyring`) introduces a system dependency (Secret Service on Linux, Keychain on macOS) that is not mentioned in documentation for non-interactive deployments.

## `gitHostUsername` dead variable

`main.go:20` declares `var gitHostUsername string`. It is never written anywhere in the codebase. Bitbucket's email/username value is passed to the SDK but not stored in this variable. The variable is dead code that misleads about credential storage.

## `gitHostToken` as a package global

The token is stored in `gitHostToken` as a side effect of client construction, not as a return value. This works for single-service invocations (the current design), but would produce incorrect results if two services were ever constructed in the same process — the global would hold the last service's token.

## `validate` / runtime discrepancy for Bitbucket

`config_file.go:215` checks only `BITBUCKET_USERNAME`. The runtime path (`client.go:178`) prefers `BITBUCKET_EMAIL`. A user who sets only `BITBUCKET_EMAIL` will pass the runtime check but fail the `validate` subcommand with a false-positive error.
