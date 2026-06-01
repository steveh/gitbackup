# Config Init & Validate Commands - Task Checklist

**Last Updated:** 2026-05-31
**Progress:** Complete (Existing Feature)

---

## Original Implementation (COMPLETED)

All original implementation tasks have been completed. This feature was documented retrospectively.

- [x] Core `init` subcommand implemented
- [x] Core `validate` subcommand implemented
- [x] Integration with existing config loading (`buildConfig`, `fileConfigToAppConfig`)
- [x] Retrospective documentation created

---

## Future Enhancements

See `implementation.md` Phase 3 / Future Enhancements section for potential improvements.

### High Priority
- [ ] Unify `handleValidateConfig` and `validateConfig()` — single validation code path for both `validate` subcommand and main backup run.
- [ ] Detect explicit `--config path` to a non-existent file and return an error (currently silent fallback).

### Medium Priority
- [ ] Emit inline YAML comments in `init` output documenting valid values.
- [ ] Fix double error output: route all validate errors to stderr only.
- [ ] Add `--force` flag to `init` to allow overwriting existing config.

### Low Priority
- [ ] Add missing tests: `forgejo` env var path, `bitbucket` dual-token logic, explicit-path-miss silent-skip.
- [ ] Remove package-level `useHTTPSClone *bool`; thread through `appConfig` to `getCloneURL`.

---

*This task file was created retrospectively. Add new tasks here when working on enhancements.*
