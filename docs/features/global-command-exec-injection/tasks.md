# Global Command Exec Injection - Task Checklist

**Last Updated:** 2026-05-31
**Progress:** Complete (Existing Feature)

---

## Original Implementation (COMPLETED)

All original implementation tasks have been completed. This feature was documented retrospectively.

- [x] Core injection vars declared (`backup.go:16–20`)
- [x] All backup.go call sites route through injection vars
- [x] Subprocess-pattern fakes in `backup_test.go`
- [x] `afero.MemMapFs` used for filesystem in tests
- [x] Retrospective documentation created

---

## Future Enhancements

See `implementation.md` Phase 3 / Future Enhancements section for potential improvements.

### High Priority
- [ ] Add `defer` restores for `appFS` and `gethomeDir` in `TestBackup`, `TestBareBackup`, `TestSetupBackupDir`
- [ ] Test HTTPS credential-injection branch in `cloneNewRepo` (`backup.go:83–90`)

### Medium Priority
- [ ] Introduce a `CommandRunner` interface to replace subprocess-pattern fakes
- [ ] Extend `appFS` to `config_file.go`
- [ ] Inject `httpClient` to cover `downloadMigrationArchive` (`user_data.go:163`)

### Low Priority
- [ ] Add test exercising `gitCommand` var injection
- [ ] Add `t.Parallel()` after isolation is fixed

---

*This task file was created retrospectively. Add new tasks here when working on enhancements.*
