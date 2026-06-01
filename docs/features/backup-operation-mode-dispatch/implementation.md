# backup-operation-mode-dispatch — Implementation

## Purpose

The `Action` function in `main.go` uses an if/else chain to select one of three mutually exclusive operation modes based on two boolean flags in `appConfig`.

## Dispatch chain — `main.go:47–55`

```go
if c.githubListUserMigrations {
    handleGithubListUserMigrations(client, c)
} else if c.githubCreateUserMigration {
    handleGithubCreateUserMigration(client, c)
} else {
    if err := handleGitRepositoryClone(client, c); err != nil {
        return err
    }
}
```

| Priority | Condition | Handler | Error checked |
|---|---|---|---|
| 1 | `c.githubListUserMigrations == true` | `handleGithubListUserMigrations` | No |
| 2 | `c.githubCreateUserMigration == true` | `handleGithubCreateUserMigration` | No |
| 3 (default) | all else | `handleGitRepositoryClone` | Yes |

## Driving fields — `config.go:16–20`

```go
githubCreateUserMigration         bool  // config.go:16
githubCreateUserMigrationRetry    bool  // config.go:17
githubCreateUserMigrationRetryMax int   // config.go:18
githubListUserMigrations          bool  // config.go:19
githubWaitForMigrationComplete    bool  // config.go:20
```

Only `githubListUserMigrations` and `githubCreateUserMigration` are dispatch conditions. The other three fields are passed through `c` to the called functions.

## How the flags are set

All five fields are set from CLI only, in `buildConfig` (`options.go:177–181` and `options.go:195–199`). They are not present in `fileConfig`. See `config_file.go:36–37` and `options.go:176` for the documented intent.

## Bugs

| # | Location | Description |
|---|---|---|
| 1 | `main.go:48,50` | `handleGithubListUserMigrations` and `handleGithubCreateUserMigration` return values are discarded — errors from migration operations do not propagate, process exits 0 on failure |
| 2 | `main.go:47–55` | No mutual-exclusion guard — if both flags are set, only list-migrations runs with no warning |

## Test coverage

The dispatch chain at `main.go:47–55` has no direct unit test. No test constructs an `appConfig` with migration flags set and asserts which handler is called. Priority ordering and silent-ignore behaviour are untested.
