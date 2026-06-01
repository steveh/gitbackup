# GitHub Starred Repos Backup - Context & Decisions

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

- `github.go:10–22` — entry point dispatch; `starred` early-return
- `github.go:65–102` — `getGithubStarredRepositories` (Activity.ListStarred pagination)
- `options.go:51–56` — CLI flag definition
- `config_file.go:51–54` — YAML config struct
- `config_file.go:186–190` — validation of `"starred"` value
- `repositories_test.go:116–133` — only test for this path

---

## Important Decisions

**Dispatch via early return:** `getGithubRepositories` checks `githubRepoType == "starred"` at line 20 and immediately delegates to `getGithubStarredRepositories`, returning before the owned/member pagination loop. Simple but means zero shared code between the two paths.

**Separate SDK method required:** `Activity.ListStarred` returns `[]*github.StarredRepository` (not `[]*github.Repository`), so a dedicated function is necessary to handle the nested `.Repository` field.

---

## Gotchas & Learnings

- The `githubNamespaceWhitelist` parameter is passed to `getGithubRepositories` but is NOT forwarded into `getGithubStarredRepositories`. The whitelist is silently ignored for starred repos. This is a bug, not a design decision.
- `*star.Repository.Fork` at `github.go:75` is an unchecked pointer dereference. The GitHub API always populates this field in practice, but it is a latent panic risk.
- GitLab has an equivalent `Starred` membership type flag (`gitlab.go:27`), indicating this was a deliberate cross-service feature.

---

*This context file was created retrospectively by analyzing existing code.*
