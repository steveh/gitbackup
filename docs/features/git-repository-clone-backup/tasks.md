# Git Repository Clone Backup - Task Checklist

**Last Updated:** 2026-05-31
**Progress:** Complete (Existing Feature)

---

## Original Implementation (COMPLETED)

All original implementation tasks have been completed. This feature was documented retrospectively.

- [x] Core clone/update logic implemented (`backup.go`)
- [x] All four service listing functions (GitHub, GitLab, Bitbucket, Forgejo)
- [x] Concurrency with semaphore (`git_repository_clone.go`)
- [x] Unit and integration tests
- [x] Retrospective documentation created

---

## Future Enhancements

See `implementation.md` Phase 4 / Future Enhancements section.

High priority (bugs):
- [ ] Filter private repos at list time in each service's listing function, not in `cloneNewRepo` (`backup.go:77`)
- [ ] Fix Bitbucket pagination loop in `getBitbucketRepositories` (`bitbucket.go:35–58`)
- [ ] Fix GitLab HTTPS clone URL: use `repo.HTTPURLToRepo` instead of `repo.WebURL` (`gitlab.go:59`)
- [ ] URL-encode token in HTTPS clone URL to handle tokens with `:` or `@` (`backup.go:90`)
- [ ] Add `BITBUCKET_WORKSPACES` to `test/.env.example`

Medium priority:
- [ ] Fix inverted `ignorePrivate && useHTTPSClone` guard (`git_repository_clone.go:28`)
- [ ] Aggregate clone errors; return non-zero exit code on any failure
- [ ] Make `MaxConcurrentClones` configurable via flag or config file
- [ ] Fix GitLab subgroup namespace collision in backup directory naming (`gitlab.go:58`)

Low priority:
- [ ] Re-clone on corrupt backup directory instead of erroring (`backup.go:38`)
- [ ] Skip `getUsername` API call when not using HTTPS clone (`helpers.go:14–53`)
- [ ] Move `buildRepoPaths` tests out of `bitbucket_test.go` to `user_data_test.go`
- [ ] Expose per-repo clone errors in structured output

---

*This task file was created retrospectively. Add new tasks here when working on enhancements.*
