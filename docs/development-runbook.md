# Development runbook

This runbook defines the local setup and verification path for the PagerDuty Terraform provider. The same path runs in pull request CI.

## Prerequisites

- Bash
- Git
- GNU Make
- Go, managed by a version manager that reads `.go-version`

Confirm the toolchain before running checks:

```sh
go version
```

The command must report the Go version in `.go-version`. The `toolchain` directive in `go.mod` also pins the patch release.

## Initial setup

Clone the repository and enter the repository root. Dependencies are vendored, so module downloads are not required for normal builds.

```sh
go mod verify
go list -mod=vendor ./... > /dev/null
```

Do not run `go get`, `go mod tidy`, or `go mod vendor` during routine verification. Update dependencies only as a separate, reviewed change.

## Standard verification

Run the complete local gate:

```sh
make check
```

`make check` runs these targets in order:

1. `fmtcheck`: verifies `gofmt` formatting outside `vendor/`.
2. `vet`: runs `go vet ./...`.
3. `lint`: runs the pinned golangci-lint version.
4. `errcheck`: runs the pinned errcheck version without changing `go.mod`.
5. `unit`: runs unit tests with a ten-minute timeout.
6. `race`: runs unit tests with the race detector and a fifteen-minute timeout.
7. `vendor`: verifies module downloads and checks vendor metadata consistency.
8. `docs`: checks provider documentation coverage and Markdown front matter.
9. `mux`: constructs the SDK and Framework mux server without starting it.
10. `build`: compiles all packages with the `timetzdata` tag.

Use `TESTARGS` to pass standard Go test flags to unit, race, and acceptance tests:

```sh
make unit TESTARGS='-run TestConfig'
make race TESTARGS='-run TestProvider'
```

## Unit test isolation

Unit tests must run without PagerDuty credentials or external API access. Follow these rules:

- Use `httptest.NewServer` for provider HTTP interactions.
- Set `HOME`, `GIT_CONFIG_GLOBAL`, and `GIT_CONFIG_NOSYSTEM` with `t.Setenv` when code under test might read host configuration.
- Do not use `t.Parallel` in tests that change process-wide HTTP clients or transports.
- Keep acceptance tests behind `TF_ACC=1` and explicit environment checks.

To verify that tests do not download modules, run:

```sh
GOPROXY=off make unit
```

## Acceptance tests

Acceptance tests require maintainer approval and a dedicated PagerDuty test environment. Do not run them against production or shared accounts.

Set the required credentials in the local environment or an untracked environment file:

- `PAGERDUTY_TOKEN`
- `PAGERDUTY_USER_TOKEN`
- Any variables required by the specific test, such as `PAGERDUTY_TIME_ZONE`

Then run:

```sh
make testacc
```

Do not run `make sweep` unless the cleanup scope and target account have been explicitly approved. Sweepers can delete resources.

## Toolchain updates

Update the Go toolchain as a dedicated change:

1. Set `.go-version` to the selected patch release.
2. Run `go mod edit -toolchain=go<version>` to update `go.mod`.
3. Confirm that the `go` directive still expresses the intended language version.
4. Run `make check`.

The test and release workflows read `.go-version`, so they do not need separate version edits.

Update `GOLANGCI_LINT_VERSION` or `ERRCHECK_VERSION` in `GNUmakefile` as a dedicated change. Run `make lint` and `make errcheck` after each update.

## Documentation checks

The provider uses the legacy `website/docs` layout. `make docs` verifies that every resource and data source exposed by the SDK and Framework providers has a documentation page. The check also requires valid front matter with a `page_title` on every Markdown page.

Run `make docs` after adding, removing, or renaming a resource or data source.

## CI behavior

The pull request workflow uses the same `.go-version` file and runs `make check`. It does not install cookies, use PagerDuty credentials, or run acceptance tests.

The release workflow uses `.go-version` and a pinned GoReleaser version. Release execution still requires maintainer approval.
