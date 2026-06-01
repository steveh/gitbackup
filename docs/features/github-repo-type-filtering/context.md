# GitHub Repo Type Filtering - Context & Decisions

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

- `github.go:10–63` — `getGithubRepositories` (dispatch + non-starred loop)
- `github.go:20–22` — `starred` early-return branch
- `github.go:65–102` — `getGithubStarredRepositories` (no whitelist)
- `options.go:51–56` — CLI flag `--github.repoType`, default `"all"`
- `options.go:212–220` — `validateConfig` (does not check GitHub repoType)
- `config.go:14` — `githubRepoType string` in `appConfig`
- `config_file.go:51–54` — `githubConfig.RepoType yaml:"repo_type"`
- `config_file.go:186–190` — `handleValidateConfig` validates allowed values
- `repositories.go:53–60` — `getRepositories` dispatcher

---

## Important Decisions

**`"starred"` as a synthetic type value:** The GitHub REST API does not accept `"starred"` as a `type` on `Repositories.List`. The implementation intercepts `"starred"` before building the options struct and routes to `Activity.ListStarred` instead.

**Namespace whitelist not passed to starred path:** `getGithubStarredRepositories` was not given a whitelist parameter. Setting `github.repoType: starred` with `github.namespace_whitelist` populated silently ignores the whitelist.

---

## Gotchas & Learnings

- The namespace whitelist gap is complete: the parameter is not passed at the call site (`github.go:21`), not just skipped inside the function.
- `validateConfig` (`options.go:212`) runs on every backup but does not validate GitHub repoType. Only the explicit `validate` subcommand (`handleValidateConfig`, `config_file.go:186`) checks it. An invalid CLI value reaches the API call.
- The allowed-values list for GitHub repoType is defined only inside `handleValidateConfig` — it is not shared with `validateConfig`.

---

*This context file was created retrospectively by analysing existing code.*
