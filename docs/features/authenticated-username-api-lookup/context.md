# authenticated-username-api-lookup — Context

## Why the username is needed

git credential embedding in HTTPS clone URLs requires a username component:

```
https://<username>:<token>@host/namespace/repo.git
```

For GitHub and Forgejo the token alone can authenticate (empty username accepted by the server), but the current code always embeds the username. For Bitbucket the username must match the Bitbucket account username, not the email address used as the API credential.

## Why it is a global

`gitHostUsername` predates any refactoring toward `appConfig`. The variable was placed at package scope alongside `gitHostToken` and `useHTTPSClone`, all of which share the same pattern. This means the value cannot be inspected via the config struct, injected for tests, or passed to functions that receive only `*appConfig`.

## Relationship to migration paths

`handleGithubCreateUserMigration` and `handleGithubListUserMigrations` do not call `getUsername`. This is safe because neither path constructs HTTPS clone URLs. However the omission is undocumented: `gitHostUsername` is `""` throughout those paths and any future code that reads it would silently receive an empty string.

## Bitbucket authentication asymmetry

`newBitbucketClient` authenticates with `BITBUCKET_EMAIL` (email address). `User.Profile()` returns `Username` (the Bitbucket account slug). These are different values. The username returned from `getUsername` for Bitbucket is the account slug — correct for embedding in HTTPS URLs, but the mismatch is not documented.
