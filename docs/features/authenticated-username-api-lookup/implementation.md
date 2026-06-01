# authenticated-username-api-lookup — Implementation

## Purpose

When the clone path is taken, the application resolves the authenticated user's username via a service API call. The username is embedded into HTTPS clone URLs to satisfy git credential requirements for private repositories.

## Entry point

`getUsername` (`helpers.go:14`) — dispatches on the `service` string and returns the username as a plain `string`. Called exclusively from `handleGitRepositoryClone` (`git_repository_clone.go:26`). Not called from `handleGithubCreateUserMigration` or `handleGithubListUserMigrations`.

## Dispatch table

```go
func getUsername(client interface{}, service string) string
```

| Service | API call | Field extracted | File:line |
|---|---|---|---|
| github | `client.Users.Get(ctx, "")` → `*user.Login` | pointer deref | `helpers.go:24` |
| gitlab | `client.Users.CurrentUser()` → `user.Username` | value | `helpers.go:33` |
| bitbucket | `client.User.Profile()` → `user.Username` | value | `helpers.go:40` |
| forgejo | `client.GetMyUserInfo()` → `user.UserName` | value | `helpers.go:47` |
| (unknown) | — | returns `""`, no log, no error | `helpers.go:52` |

## Global state

`gitHostUsername` is a package-level `string` declared at `main.go:20`. It is written once in `handleGitRepositoryClone` before the backup goroutines are launched, then read by every goroutine in `cloneNewRepo` (`backup.go:90`). There is no field for it on `appConfig`.

## Downstream use

`cloneNewRepo` (`backup.go:90`) constructs the HTTPS clone URL:

```go
cloneURL = u.Scheme + "://" + gitHostUsername + ":" + gitHostToken + "@" + u.Host + u.Path
```

This is the only consumer. The username is not used for backup directory paths (those use `repo.Namespace`) or for migration calls.

## Guard after lookup

`git_repository_clone.go:28`:

```go
if len(gitHostUsername) == 0 && c.ignorePrivate && c.useHTTPSClone {
    return fmt.Errorf("your Git host's username is needed for backing up private repositories via HTTPS")
}
```

The condition is `ignorePrivate && useHTTPSClone`. `ignorePrivate=true` means private repos are being skipped, which is the case where the username is *least* needed. The dangerous case — `ignorePrivate=false, useHTTPSClone=true, username=""` — passes through unguarded and produces a malformed clone URL (`https://:token@host/path`).

## Error handling

All four service branches use `log.Fatal("Error retrieving username", err.Error())` — `log.Fatal` not `log.Fatalf`, so there is no separator between the static message and the dynamic error string (output: `Error retrieving usernamesome error text`). The nil-client path at `helpers.go:16` uses `log.Fatalf` — inconsistent.

## Secondary Forgejo call

`getForgejoRepositories` (`forgejo.go:18`) calls `GetMyUserInfo()` again for the `starred` repo type to retrieve `user.ID` for `SearchRepos`. The user info already fetched by `getUsername` does not cache the ID, so the second round-trip is unavoidable with the current design.
