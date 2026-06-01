# GitHub Repo Type Filtering - Task Checklist

**Last Updated:** 2026-05-31
**Progress:** Complete (Existing Feature)

---

## Original Implementation (COMPLETED)

- [x] `--github.repoType` CLI flag wired with default `"all"`
- [x] YAML `github.repo_type` config key
- [x] Dispatch to `Activity.ListStarred` for `"starred"` type
- [x] Non-starred path passes type directly to `RepositoryListOptions.Type`
- [x] `handleValidateConfig` validates allowed values for config-file path
- [x] Retrospective documentation created

---

## Future Enhancements

See `implementation.md` Phase 3 / Future Enhancements for full details.

### High Priority
- [ ] Pass `githubNamespaceWhitelist` to `getGithubStarredRepositories` and apply the whitelist filter
- [ ] Add GitHub repoType validation to `validateConfig` (`options.go:212`)

### Medium Priority
- [ ] Extract allowed-values list to a shared constant used by both validation sites
- [ ] Add unit tests for routing, whitelist application, and invalid repoType handling

---

*This task file was created retrospectively. Add new tasks here when working on enhancements.*
