# Service-Client Dispatch - Implementation Plan (Retrospective)

**Status:** Implemented (Documented Retrospectively)
**Originally Implemented:** Unknown
**Documented:** 2026-05-31
**Last Updated:** 2026-05-31

---

## Executive Summary

The service-client dispatch layer routes a plain `service` string (`"github"`, `"gitlab"`, `"bitbucket"`, `"forgejo"`) through three independent switch/if-chain gates to select the correct typed API client, repository lister, and username resolver. It is the only layer that knows about individual services; everything below it (`backUp`, `getRepoDir`, etc.) is service-agnostic.

There is no service interface or abstraction — the service string is threaded as a plain `string` parameter and each dispatch point performs a type assertion on the `interface{}` client. Adding a new service requires touching a minimum of 14 locations across 8 files.

**Note:** This is a retrospective implementation plan created by analyzing the existing codebase. The feature has already been implemented.

---

## Goals

### Primary Goals
- Route a user-supplied `--service` flag to the correct API client constructor
- Route to the correct per-service repository listing function
- Route to the correct per-service username resolver

### Success Criteria
- [x] `newClient` constructs the correct client for all four services
- [x] `getRepositories` dispatches to the correct lister for all four services
- [x] `getUsername` resolves the authenticated username for all four services
- [x] `validateConfig` guards against unknown service strings before dispatch is reached
- [ ] Service strings are typed constants rather than bare literals
- [ ] A service interface eliminates the three separate dispatch functions
- [ ] `getRepositories` has a `default` case returning an error
- [ ] All dispatch paths have test coverage
- [ ] Bitbucket pagination is implemented

---

## Current Architecture

### Key Components

| File | Lines | Role |
|---|---|---|
| `main.go` | 23–28 | `knownServices` map — canonical service→hostname registry and validation gate |
| `client.go` | 75–90 | `newClient` — Dispatch 1: service string → typed API client |
| `client.go` | 92–109 | `parseGitHostURL` — shared URL parser with GitLab-specific `/api/v4/` side effect |
| `repositories.go` | 40–81 | `getRepositories` — Dispatch 2: service string → repository listing |
| `helpers.go` | 14–54 | `getUsername` — Dispatch 3: service string → authenticated username |
| `options.go` | 212–220 | `validateConfig` — rejects unknown service strings before dispatch |
| `config_file.go` | 181–225 | `handleValidateConfig` — second service-string validation for YAML path |

### Data Flow

```
main()
  └─ buildConfig()           # reads CLI flags / config file
  └─ validateConfig()        # knownServices guard — unknown service rejected here
  └─ newClient()             # Dispatch 1: returns interface{}
  └─ handleGitRepositoryClone()
       ├─ getUsername()      # Dispatch 3: returns plain string
       └─ getRepositories()  # Dispatch 2: returns []*Repository
            └─ backUp() × N  # service-agnostic
```

GitHub migration paths (`handleGithubListUserMigrations`, `handleGithubCreateUserMigration`) branch before `handleGitRepositoryClone` and perform their own `client.(*github.Client)` assertion — they are structurally tied to GitHub despite accepting `interface{}`.

### Integration Points

- **`knownServices` map** (`main.go:23`): also used by `setupBackupDir` for default hostname and by `handleValidateConfig` for config path validation
- **`appConfig` struct** (`config.go`): carries all per-service filter parameters that `getRepositories` distributes to the right service
- **`git_repository_clone.go:28`**: consumes the username returned by `getUsername` for HTTPS credential injection

---

## Implementation Details

### Phase 1: Core Functionality (COMPLETED)

**`newClient` (`client.go:75–90`)**

`switch` on service string; four cases; `default: return nil`.

| Service | Constructor | Client type | Auth source |
|---|---|---|---|
| `"github"` | `newGitHubClient` | `*github.Client` | `GITHUB_TOKEN` → keyring → OAuth device flow |
| `"gitlab"` | `newGitLabClient` | `*gitlab.Client` | `GITLAB_TOKEN` (required) |
| `"bitbucket"` | `newBitbucketClient` | `*bitbucket.Client` | `BITBUCKET_EMAIL`+`BITBUCKET_TOKEN` (or legacy username+password) |
| `"forgejo"` | `newForgejoClient` | `*forgejo.Client` | `FORGEJO_TOKEN` (required) |

**`getRepositories` (`repositories.go:40–81`)**

`switch` on service string; four cases; no `default`.

Current signature carries parameters for every service simultaneously:
```go
func getRepositories(
    client interface{},
    service string,
    githubRepoType string,
    githubNamespaceWhitelist []string,
    gitlabProjectVisibility string,
    gitlabProjectMembershipType string,
    ignoreFork bool,
    forgejoRepoType string,
) ([]*Repository, error)
```

**`getUsername` (`helpers.go:14–54`)**

Four sequential `if service == "..."` checks with a final `return ""` fallthrough. Returns the authenticated username as a plain string; stored in the package-global `gitHostUsername` for HTTPS clone URL injection.

### Phase 2: Validation Guards (COMPLETED)

`validateConfig` (`options.go:212`) performs a `knownServices` map lookup before any dispatch function is called. `handleValidateConfig` (`config_file.go:181`) duplicates this check for the YAML config path, plus adds two additional per-service `switch` blocks for field and env var validation.

### Phase 3: Potential Improvements (NOT STARTED)

See Future Enhancements below.

---

## Key Technical Decisions

### Decision 1: `interface{}` Client Parameter
**Context:** Four different typed clients (`*github.Client`, `*gitlab.Client`, etc.) with no shared interface.
**Implementation:** `newClient` returns `interface{}`; every downstream function asserts to the expected concrete type. A wrong type panics — no guard.
**Trade-offs:** Avoids an interface definition but loses compile-time type safety. Every call site must know which concrete type to assert.

### Decision 2: Service Strings as Plain Literals
**Context:** No constants or type for the service identifier.
**Implementation:** `"github"`, `"gitlab"`, `"bitbucket"`, `"forgejo"` appear as bare string literals in at least 12 locations across 7 files.
**Trade-offs:** Simple to write; a typo is not caught at compile time and silently falls through dispatch.

### Decision 3: Validation Before Dispatch
**Context:** `newClient`'s `default` case returns `nil`, and `getRepositories` has no `default` case.
**Implementation:** `validateConfig` guards the service string upstream so invalid strings never reach the dispatch functions in practice.
**Trade-offs:** Works, but bypasses are possible (e.g. `DeleteGithubUserMigration` calls `newClient` directly with a hardcoded string).

---

## Current State

### What's Working
- All four services dispatch correctly through all three dispatch points
- `validateConfig` prevents unknown service strings from reaching dispatch in the main flow
- Per-service filter parameters (repo type, visibility, membership, namespace whitelist) are correctly routed

### Known Issues
- `getRepositories` returns `(nil, nil)` for an unknown service — caller gets "no repositories retrieved" rather than "unknown service"
- `getUsername` silently returns `""` for an unknown service — no log, no error
- Bitbucket's `getBitbucketRepositories` does not paginate; large workspaces are silently truncated
- `DeleteGithubUserMigration` bypasses `validateConfig` and calls `newClient` with hardcoded strings

### Technical Debt
- No service interface: all three dispatch functions exist solely because there is no `ServiceClient` interface
- Service strings are bare literals in 12+ locations — no compile-time typo protection
- `parseGitHostURL` contains a GitLab-specific `/api/v4/` side effect on an ostensibly generic function
- `getRepositories` signature has 8 parameters, grows by N parameters for each new service
- `BITBUCKET_WORKSPACES` is read from env inside the listing function rather than passed as a parameter (inconsistent with GitHub's `githubNamespaceWhitelist`)
- `newForgejoClient` hard-codes `"https://" + knownServices["forgejo"]` rather than using a constant
- `handleValidateConfig` duplicates the service list in two separate `switch` blocks rather than deriving from `knownServices`
- `getUsername` uses `if` chains while the other two dispatch points use `switch`
- Adding a new service requires touching 14 locations across 8 files

---

## Future Enhancements

### High Priority
- [ ] Add a `default` case to `getRepositories` returning `fmt.Errorf("unknown service: %q", service)`
- [ ] Add log/error to `getUsername` fallthrough for unknown service
- [ ] Implement Bitbucket pagination in `getBitbucketRepositories`
- [ ] Define typed string constants for the four service names (or a `ServiceName` type)

### Medium Priority
- [ ] Define a `ServiceClient` interface and implement it for all four services — eliminates `newClient`, `getRepositories` dispatch, and `getUsername` dispatch
- [ ] Move `/api/v4/` appending out of `parseGitHostURL` and into `newGitLabClient`
- [ ] Pass `BITBUCKET_WORKSPACES` as a parameter rather than reading from env inside `getBitbucketRepositories`
- [ ] Unify `handleValidateConfig`'s two service `switch` blocks to derive from `knownServices`

### Low Priority / Nice to Have
- [ ] Convert `getUsername` to use `switch` for consistency with the other dispatch functions
- [ ] Replace `newForgejoClient`'s `"https://" + knownServices["forgejo"]` with a named constant
- [ ] Guard GitHub migration type assertions against non-GitHub clients

---

## Testing

### Current Coverage
- `client_test.go`: covers `parseGitHostURL` (GitLab URL path appending) and `newGitHubClient` token handling
- `repositories_test.go`: integration-style tests covering GitHub and GitLab listing; mock-based
- `helpers_test.go`: covers `getCloneURL`, `contains`, `validGitlabProjectMembership` — **does not cover `getUsername`**

### Testing Gaps
- `getUsername` has zero test coverage — all four service branches and the empty-string fallthrough are untested
- `getRepositories` unknown-service path (returns `(nil, nil)`) is untested
- `newClient` default-nil path is untested
- Bitbucket dispatch path in `getRepositories` has no unit test
- Forgejo dispatch path in `getRepositories` has no unit test

---

## Documentation

### Current Documentation
- `README.md` documents CLI flags and supported services at a user level
- No developer documentation for the dispatch layer

### Documentation Needs
- Inline comments on the three dispatch functions explaining the `interface{}` pattern and type assertion contract
- `CONTRIBUTING.md` section: "Adding a new service" listing all 14 touch-points

---

## Dependencies

### External Dependencies
- `github.com/google/go-github/v63/github` — GitHub client
- `github.com/xanzy/go-gitlab` — GitLab client
- `github.com/ktrysmt/go-bitbucket` — Bitbucket client
- `codeberg.org/mvdkleijn/forgejo-sdk/forgejo` — Forgejo client

### Internal Dependencies
- `knownServices` map (`main.go:23`) — canonical service registry
- `appConfig` struct (`config.go`) — carries all per-service parameters
- `gitHostUsername` global (`git_repository_clone.go`) — consumed after `getUsername` returns

---

## Notes

**Discovered Information:**
- The `knownServices` map is the canonical list of valid services but `handleValidateConfig` does not derive its switch cases from it — the two are manually kept in sync
- GitHub is the only service with an interactive fallback auth path; all others `log.Fatal` on missing token
- The `DeleteGithubUserMigration` function (`user_data.go:228`) is dead code with no CLI wiring, and it also bypasses the dispatch validation by calling `newClient` directly

**Retrospective Assessment:**
- The dispatch pattern works well for four services at the current scale
- The lack of a service interface is the single largest source of structural debt — it directly causes the 14-touch-point cost for adding a service and the untestable type assertions
- The Bitbucket pagination gap is a functional bug for large accounts

---

*This retrospective plan was created by analyzing existing code. Use `/start-feature service-client-dispatch` to begin making improvements.*
