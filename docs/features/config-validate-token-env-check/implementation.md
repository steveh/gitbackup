# config-validate-token-env-check — Implementation

## Overview

Authentication token env vars are checked at two separate points: inside the `validate` subcommand (`config_file.go:207–224`) and at runtime client construction (`client.go:75` → per-service `new*Client`). `validateConfig` in `options.go:212` does not check tokens.

## Env vars per service

| Service | Env vars |
|---|---|
| github | `GITHUB_TOKEN` (fallback: keyring → OAuth device flow) |
| gitlab | `GITLAB_TOKEN` |
| bitbucket | `BITBUCKET_EMAIL` or `BITBUCKET_USERNAME`; `BITBUCKET_TOKEN` or `BITBUCKET_PASSWORD` |
| forgejo | `FORGEJO_TOKEN` |

## Check point 1: `validate` subcommand

`handleValidateConfig` (`config_file.go:167`) determines the service from the loaded config file, then checks the relevant env var(s) at `config_file.go:207–224`. All errors are collected before reporting; the function returns `fmt.Errorf("config validation failed")` if any are present.

## Check point 2: client construction

`newClient` (`client.go:75`) dispatches to a per-service constructor. Each constructor reads its env var(s) immediately:

| Service | Read | File:line |
|---|---|---|
| github | `os.Getenv("GITHUB_TOKEN")` | `client.go:130` |
| gitlab | `os.Getenv("GITLAB_TOKEN")` | `client.go:154` |
| bitbucket | `os.Getenv("BITBUCKET_EMAIL")` | `client.go:178` |
| bitbucket | `os.Getenv("BITBUCKET_USERNAME")` | `client.go:180` |
| bitbucket | `os.Getenv("BITBUCKET_TOKEN")` | `client.go:186` |
| bitbucket | `os.Getenv("BITBUCKET_PASSWORD")` | `client.go:188` |
| forgejo | `os.Getenv("FORGEJO_TOKEN")` | `client.go:208` |

## Missing token behaviour

| Service | Behaviour |
|---|---|
| github (env empty) | Falls through to keyring lookup (`client.go:135`) |
| github (keyring fails) | Calls `startOAuthFlow()` — interactive browser device flow |
| github (OAuth empty) | `log.Fatal("GitHub token not available")` (`client.go:141`) |
| gitlab (empty) | `log.Fatal("GITLAB_TOKEN environment variable not set")` (`client.go:155`) |
| bitbucket (username empty) | `log.Fatal("BITBUCKET_EMAIL or BITBUCKET_USERNAME environment variable not set")` (`client.go:182`) |
| bitbucket (token empty) | `log.Fatal("BITBUCKET_TOKEN or BITBUCKET_PASSWORD environment variable not set")` (`client.go:190`) |
| forgejo (empty) | `log.Fatal("FORGEJO_TOKEN environment variable not set")` (`client.go:209`) |

GitHub is the only service with a multi-step fallback. All others call `log.Fatal` on a missing token.

## Token storage after reading

Each constructor assigns the resolved token to the package-level global `gitHostToken` (`main.go:17`) before constructing the HTTP client:

| Assignment | File:line |
|---|---|
| `gitHostToken = githubToken` | `client.go:114` |
| `gitHostToken = gitlabToken` | `client.go:158` |
| `gitHostToken = bitbucketPasswordOrToken` | `client.go:194` |
| `gitHostToken = forgejoToken` | `client.go:218` |

The token is not stored in `appConfig`.

## HTTP client construction

| Service | Mechanism |
|---|---|
| github | `oauth2.StaticTokenSource` → `oauth2.NewClient` → `github.NewClient(tc)` (`client.go:116–120`) |
| gitlab | `gitlab.NewClient(gitlabToken, ...)` (`client.go:165`) |
| bitbucket | `bitbucket.NewBasicAuth(emailOrUsername, passwordOrToken)` — HTTP Basic Auth (`client.go:195`) |
| forgejo | `forgejo.NewClient(url, forgejo.SetToken(forgejoToken), ...)` (`client.go:221`) |

## Test coverage

| Scenario | Test | File:line |
|---|---|---|
| validate — GitHub token present | `TestHandleValidateConfig` | `config_file_test.go:110` |
| validate — GitLab token absent | `TestHandleValidateConfigMissingEnvVar` | `config_file_test.go:132` |
| newClient — all services with tokens | `TestNewClient` | `client_test.go:14` |
| newBitbucketClient — prefers TOKEN over PASSWORD | `TestNewBitbucketClientWithToken` | `client_test.go:65` |

Not covered: validate with only `BITBUCKET_EMAIL` set; validate Forgejo token absent; keyring path; OAuth device flow; `log.Fatal` branches in constructors.
