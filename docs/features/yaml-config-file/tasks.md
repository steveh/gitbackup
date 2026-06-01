# YAML Config File - Task Checklist

**Last Updated:** 2026-05-31
**Progress:** Complete (Existing Feature)

---

## Original Implementation (COMPLETED)

All original implementation tasks have been completed. This feature was documented retrospectively.

- [x] Core functionality implemented
- [x] Integration with existing CLI systems
- [x] Retrospective documentation created

---

## Future Enhancements

See `implementation.md` Phase 3 / Future Enhancements section for potential improvements.

High priority:
- [ ] Add test coverage for forgejo validation path (`repo_type` + `FORGEJO_TOKEN`)
- [ ] Add test coverage for bitbucket validation path (`BITBUCKET_USERNAME`, `BITBUCKET_TOKEN`/`BITBUCKET_PASSWORD`)
- [ ] Add test for syntactically invalid YAML input to `loadConfigFile`

Medium priority:
- [ ] Deduplicate `--config` flag definition (currently in `options.go:15`, `main.go:63`, `main.go:75`)
- [ ] Print `handleValidateConfig` errors to stderr instead of stdout

Low priority:
- [ ] Remove redundant `resolveConfigPath` call in `handleValidateConfig` (`config_file.go:168–173`)
- [ ] Add test asserting migration flags are always read from CLI even when a config file is present

---

*This task file was created retrospectively. Add new tasks here when working on enhancements.*
