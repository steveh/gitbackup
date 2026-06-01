# github-admin-org-membership-filter — Context

## Why it exists

The GitHub Migrations API (`migrations.StartUserMigration`, `migrations.StartOrgMigration`) requires a list of repository names scoped to a single owner. User repos and org repos are separate API objects and cannot be mixed in one migration request. The application needs to enumerate every org where the user can trigger a migration — which requires `admin` membership — and submit a separate migration request per org.

## Design decisions

- Only `admin` role qualifies. GitHub's Migrations API requires admin membership to create an org migration. `member` and `billing_manager` roles cannot create migrations.
- Org listing is separate from `getRepositories`. The `getRepositories` dispatcher handles repository cloning for all four services; org migration is GitHub-only and uses a distinct API surface.
- No pagination was implemented. The original implementation assumed a small number of org memberships.

## Scope

This feature is used only in the `--github-create-user-migration` path. It is not invoked during normal `gitbackup` runs (clone/pull). It is not available for GitLab, Bitbucket, or Forgejo.

## Relationship to adjacent features

- `cross-service-repository-listing`: the user-repo half of the migration (`getRepositories` at `github_create_user_migration.go:10`) uses the same dispatcher, with the same `useHTTPSClone` global state gap.
- `authenticated-username-api-lookup`: `getUsername` is not called in the migration path; `gitHostUsername` is `""` throughout.
- `github-user-migration-archive-download`: `downloadGithubOrgMigrationData` is called at `github_create_user_migration.go:68` with its error discarded.
