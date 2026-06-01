# backup-operation-mode-dispatch — Tasks

## Bug fixes

1. **Check return values from `handleGithubListUserMigrations` and `handleGithubCreateUserMigration`** (`main.go:48,50`). Both functions should return `error`. The call sites should propagate the error identically to how `handleGitRepositoryClone` is handled at `main.go:52–54`.

2. **Add mutual-exclusion validation** (`main.go` or `validateConfig` in `options.go:212`). If both `githubListUserMigrations` and `githubCreateUserMigration` are `true`, return an error before the dispatch chain rather than silently running only list-migrations.

## Tests

3. Add a test that sets `githubListUserMigrations: true` and `githubCreateUserMigration: true` simultaneously and asserts a validation error is returned.

4. Add a test that documents the priority ordering when both flags are set (until the mutual-exclusion guard is added).
