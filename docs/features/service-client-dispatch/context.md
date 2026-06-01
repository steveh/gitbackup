# Service-Client Dispatch - Context & Decisions

**Last Updated:** 2026-05-31
**Current Phase:** Retrospective Documentation
**Status:** Documented (Existing Feature)

---

## Quick Status

**What's Done:**
- Feature fully implemented (existing code)
- Retrospective documentation created

**What's Next:**
- Review for potential improvements (see implementation.md)

**Blockers:**
- None

---

## Key Files

- `main.go:23–28` — `knownServices` map (canonical service registry)
- `client.go:75–90` — `newClient` (Dispatch 1: client construction)
- `client.go:92–109` — `parseGitHostURL` (shared URL parser with GitLab-specific branch)
- `repositories.go:40–81` — `getRepositories` (Dispatch 2: repository listing)
- `helpers.go:14–54` — `getUsername` (Dispatch 3: username resolution)
- `options.go:212–220` — `validateConfig` (service string guard)
- `config_file.go:181–225` — `handleValidateConfig` (YAML-path service validation)

---

## Important Decisions

**`interface{}` client type:** Four services have different SDK client types with no shared interface. Rather than defining an interface, every dispatch function takes and returns `interface{}`. All downstream call sites assert to the expected concrete type — a wrong type panics.

**Validation-before-dispatch contract:** `validateConfig` rejects unknown service strings before `newClient` is called, so `newClient`'s `default: return nil` and `getRepositories`'s missing `default` are unreachable in the main flow. This contract is violated by `DeleteGithubUserMigration` (`user_data.go:228`), which calls `newClient` directly.

**GitLab URL munging in `parseGitHostURL`:** The `/api/v4/` suffix appended for GitLab custom hosts (`client.go:93–109`) is a service-specific side effect inside a generically-named function. This is a known design smell.

---

## Gotchas & Learnings

- `getRepositories` returns `(nil, nil)` — not an error — for an unknown service. The caller produces "no repositories retrieved".
- `getUsername` returns `""` silently for an unknown service. This is only a hard error when both `ignorePrivate=false` and `useHTTPSClone=true`.
- `getBitbucketRepositories` reads `BITBUCKET_WORKSPACES` from the environment directly rather than from a parameter. Tests must manipulate env vars.
- Bitbucket has no pagination loop — large workspaces are silently truncated at the SDK's default page size.
- Adding a new service requires 14 touch-points across 8 files (see `implementation.md` Phase 3 table).

---

*This context file was created retrospectively by analyzing existing code.*
