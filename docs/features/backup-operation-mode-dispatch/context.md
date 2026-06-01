# backup-operation-mode-dispatch — Context

## Why it exists

The application provides three distinct operations that share a common setup path (config loading, client construction, validation). Using a single CLI `Action` with a dispatch chain avoids duplicating the setup across three separate subcommands.

## Why the migration handlers do not check errors

Both `handleGithubListUserMigrations` and `handleGithubCreateUserMigration` use `log.Fatal` internally for errors, which calls `os.Exit(1)` directly rather than returning. The lack of error-return handling at the call site is therefore currently benign — errors cause process exit via `log.Fatal` before control could return. This is a fragile design: if the internal `log.Fatal` calls were ever replaced with proper error returns, the dispatch chain would need to be updated simultaneously.

## Relationship to adjacent features

- `github-admin-org-membership-filter`: exercised only via branch 2 (`handleGithubCreateUserMigration`).
- `backup-error-non-fatal-continuation`: exercised only via branch 3 (`handleGitRepositoryClone`).
- `runtime-config-validation`: runs before the dispatch chain at `main.go:40–43`.
