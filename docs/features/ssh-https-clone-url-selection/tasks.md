# SSH/HTTPS Clone URL Selection - Task Checklist

**Last Updated:** 2026-05-31
**Progress:** Complete (Existing Feature)

---

## Original Implementation (COMPLETED)

All original implementation tasks have been completed. This feature was documented retrospectively.

- [x] `getCloneURL` helper implemented in `helpers.go:77–83`
- [x] Package-level global `useHTTPSClone *bool` wired in `main.go:18` and set in `git_repository_clone.go:22`
- [x] CLI flag `--use-https-clone` and YAML key `use_https_clone` wired through `options.go` and `config_file.go`
- [x] All four service listing functions call `getCloneURL`
- [x] Unit tests for `getCloneURL` in `helpers_test.go:7–36`
- [x] Retrospective documentation created

---

## Future Enhancements

See `implementation.md` Phase 3 / Future Enhancements for full details.

### High Priority
- [ ] Replace inline URL selection in `user_data.go:279` with `getCloneURL(*repo.CloneURL, *repo.SSHURL)`
- [ ] Fix inverted guard at `git_repository_clone.go:28` (`c.ignorePrivate` → `!c.ignorePrivate`)
- [ ] Fix GitLab URL field: `gitlab.go:59` use `repo.HTTPURLToRepo` instead of `repo.WebURL`

### Medium Priority
- [ ] Remove package-level global `*bool`; pass `appConfig.useHTTPSClone` as a parameter
- [ ] Add test for inline URL selection in `getGithubOrgRepositories`
- [ ] Add test for `cloneNewRepo` credential injection when `useHTTPSClone=true`

---

*This task file was created retrospectively. Add new tasks here when working on enhancements.*
