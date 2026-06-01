# runtime-config-validation — Implementation

## Purpose

`validateConfig` checks the fully-merged `appConfig` at runtime before any operation runs, rejecting unknown service names and invalid GitLab membership types with an early error.

## Function — `options.go:212–221`

```go
func validateConfig(c *appConfig) error {
    if _, ok := knownServices[c.service]; !ok {
        return errors.New("please specify the git service type: github, gitlab, bitbucket, forgejo")
    }
    if !validGitlabProjectMembership(c.gitlabProjectMembershipType) {
        return errors.New("please specify a valid gitlab project membership - all/owner/member/starred")
    }
    return nil
}
```

Two checks only.

## Supporting definitions

### `knownServices` — `main.go:23–28`

```go
var knownServices = map[string]string{
    "github":    "github.com",
    "gitlab":    "gitlab.com",
    "bitbucket": "bitbucket.org",
    "forgejo":   "codeberg.org",
}
```

Package-level var. Map values are hostnames used elsewhere; only key presence is checked in validation.

### `validGitlabProjectMembership` — `helpers.go:57–65`

Valid values: `"all"`, `"owner"`, `"member"`, `"starred"`. Case-sensitive.

## Call site — `main.go:40–43`

```go
err = validateConfig(c)
if err != nil {
    return err
}
```

On failure, error propagates to `app.Run` → `fmt.Fprintf(os.Stderr, ...)` at `main.go:89` → `log.Fatal` at `main.go:90`. The error message is printed twice (once by `fmt.Fprintf`, once by `log.Fatal`). Process exits with code 1.

## What is NOT validated

| Field | Validated here | Validated in `handleValidateConfig` |
|---|---|---|
| `service` | Yes | Yes |
| `gitlabProjectMembershipType` | Yes (always, all services) | Yes, only when service=gitlab |
| `gitlabProjectVisibility` | No | Yes |
| `githubRepoType` | No | Yes |
| `forgejoRepoType` | No | Yes |
| Auth token env vars | No | Yes |
| `gitHostURL` | No | No |
| `backupDir` | No | No |
| `githubCreateUserMigrationRetryMax` | No | No |
| `githubNamespaceWhitelist` | No | No |

Note: `gitlabProjectMembershipType` is checked unconditionally for all services. A Forgejo user who never sets `--gitlab.projectMembershipType` gets the default `"all"`, which passes. Any non-default value supplied by CLI or config file will be validated even when the service is not GitLab.

## Relationship to `handleValidateConfig`

`handleValidateConfig` (`config_file.go:167–236`) is the `validate` subcommand validator. It is richer (checks tokens, more field values) but operates on `fileConfig` from disk, not on the merged runtime `appConfig`. The two validators share `knownServices` and `validGitlabProjectMembership` but are otherwise independent code paths.

## Test coverage

`validateConfig` has no direct unit test. `validGitlabProjectMembership` is tested in `TestValidGitlabProjectMembership` (`helpers_test.go:54–68`). The unconditional GitLab membership check for non-GitLab services and the double-print on error are untested.
