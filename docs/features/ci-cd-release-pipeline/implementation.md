# ci-cd-release-pipeline — Implementation

## Overview

Six workflow files and one goreleaser config drive all CI, release, security scanning, and backup automation.

## Files

| File | Trigger | Purpose |
|---|---|---|
| `.github/workflows/ci.yml` | push/PR to master | Run tests on Linux, macOS, Windows; goreleaser snapshot check |
| `.github/workflows/goreleaser.yml` | push any tag | Build binaries for all platforms and publish a GitHub Release |
| `.github/workflows/docker-publish.yml` | release published | Build and push Docker image to GHCR |
| `.github/workflows/backup.yml` | schedule (04:45 UTC) + manual | Run gitbackup itself; push archive to S3 |
| `.github/workflows/codeql-analysis.yml` | push/PR to master + weekly | CodeQL static analysis for Go |
| `.goreleaser.yml` | invoked by goreleaser.yml | Cross-platform build, archive, and changelog config |

## ci.yml

Triggers: `push` → master, `pull_request` → master.

Jobs:

- **linux_tests** / **macos_tests** / **windows_tests**: each uses a `go: ['1.25']` matrix. Steps: `checkout`, `setup-go`, `go test`, upload `testdata-<os>` artifact (always).
- **goreleaser_check**: `checkout --fetch-depth 0`, `setup-go@v5 go-version: '1.25'`, `goreleaser-action@v2 --snapshot --skip=publish --clean`.

No Go module cache step is explicitly added; `actions/setup-go@v5` enables caching by default via the `cache:` input (enabled by default when a `go.sum` is present).

## goreleaser.yml

Trigger: `push tags: ['*']`. Permission: `contents: write`.

Steps: `checkout --fetch-depth 0`, `setup-go@v5 go-version: 1.24` (**mismatch — see Bugs**), `goreleaser-action@v2 release --clean` with `GITHUB_TOKEN`.

## .goreleaser.yml

```
version: 2
before.hooks: go mod tidy, go generate ./...
builds[0]:
  env: CGO_ENABLED=0
  goos: linux, windows, darwin
archives[0]:
  name_template: {{ .ProjectName }}_<Os>_<Arch>
  files: LICENSE, README.md
checksum.name_template: checksums.txt
snapshot.version_template: {{ .Tag }}-next
changelog.sort: asc
changelog.filters.exclude: ^docs:, ^test:
```

No Docker publishing, signing, Homebrew, Scoop, or nFPM stanzas.

## docker-publish.yml

Trigger: `release` event, type `published`. Permissions: `contents: read`, `packages: write`.

Steps: `checkout`, `docker/login-action@v3` (GHCR, `GITHUB_TOKEN`), `docker/metadata-action@v5` (semver tags `{{version}}`, `{{major}}.{{minor}}`, `{{major}}`), `docker/build-push-action@v6 push: true`.

Registry: `ghcr.io/${{ github.repository }}`. No Docker layer caching configured.

## Dockerfile

Multi-stage:
- Stage 1 (`golang:1.25`): `CGO_ENABLED=0 go build -o /gitbackup .`
- Stage 2 (`debian:bookworm-slim`): installs `git` + `ca-certificates`, creates `nonroot` user (uid/gid 65532), runs as `nonroot`.

## backup.yml

Trigger: `workflow_dispatch` + `schedule: '45 4 * * *'`.

Job `user-migration-backupto-s3`:
1. `checkout`
2. `go build`
3. Run `./gitbackup -service github -github.createUserMigration -ignore-fork -github.repoType owner` with `GITHUB_TOKEN: ${{ secrets.GITBACKUP_TOKEN }}`
4. `aws s3 cp ~/.gitbackup/github.com/. s3://gitbackup-echorand/ --recursive --include "*.tar.gz"` with `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_DEFAULT_REGION: ap-southeast-2`

Hardcoded: region `ap-southeast-2`, bucket `gitbackup-echorand`.

Secrets used: `GITBACKUP_TOKEN`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_KEY`.

## codeql-analysis.yml

Trigger: push/PR to master + `schedule: '33 5 * * 5'` (Fridays).

Matrix: `language: ['go']`. Uses `github/codeql-action/init@v1`, `autobuild@v1`, `analyze@v1`.

## dependabot.yml

Ecosystem: `gomod`, directory `/`, schedule `weekly`. No `github-actions` ecosystem entry.
