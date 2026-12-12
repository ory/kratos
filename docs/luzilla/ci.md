# CI

## Workflows

| File                  | Trigger                                   | Does                              |
| --------------------- | ----------------------------------------- | --------------------------------- |
| `luzilla-ci.yml`      | pull request, push to `luzilla`, `luzilla-next` | lint, vet, Go tests, e2e    |
| `luzilla-scan.yml`    | weekly, manual                            | `govulncheck`, image scan         |
| `luzilla-release.yml` | tag `v*-luzilla.*`                        | goreleaser, image to GHCR         |

Only `GITHUB_TOKEN` is needed. No other secrets.

`zizmor` must pass for every workflow we add.

## Go tests

- The job is a copy of Ory's `test` job, without nancy and Codecov.
- It runs all four databases. Ory's tests hard-code them
  (`persistence/sql/persister_test.go`, `persistence/sql/migratest`). Limiting
  them to PostgreSQL means editing Ory's test files, which we avoid.
- Ory's `ory/ci/checkout` action is replaced by `actions/checkout`.

## Dependabot

`.github/dependabot.yml`, weekly, minor and patch updates grouped into one
pull request per ecosystem.

| Ecosystem        | Directories                                  |
| ---------------- | -------------------------------------------- |
| `gomod`          | `/`, `/oryx`, `/pkg/client-go`               |
| `npm`            | `/`, `/test/e2e`                             |
| `docker`         | `/.docker`                                   |
| `github-actions` | `/`                                          |

The other `go.mod` files are e2e helpers. They do not ship.

Dependabot does not bump forked modules in the `replace` block of `go.mod`
(`go-oidc`, `sessions`, `go-swagger`). Check those by hand when the scan
reports them.

## e2e tests

Ory has two suites. Both start the same stack through `test/e2e/run.sh`:
Kratos, two Hydra instances, a mail catcher, a proxy and three UI apps cloned
from public Ory repos.

| Suite      | Size          | In Ory's CI                    |
| ---------- | ------------- | ------------------------------ |
| Playwright | 10 spec files | 4 databases                    |
| Cypress    | 69 spec files | PostgreSQL and SQLite          |

Neither needs an Ory secret. `CYPRESS_RECORD_KEY` only uploads recordings.

Plan:

1. Playwright on PostgreSQL in `luzilla-ci.yml`. Copy Ory's job, drop the
   database matrix. Small job, low risk.
2. Cypress on PostgreSQL later, as its own job. It covers far more (login,
   recovery, MFA, OIDC, passkeys) but is slow and likely flaky.

Known risks:

- The UI apps are cloned from Ory's `master`. They can move ahead of our
  Kratos and break tests for reasons that are not ours. Fix: pin each clone
  to a commit in our workflow.
- Dependency bumps in `/test/e2e` (Cypress, Playwright) can break the suites.
- Flaky tests block Dependabot merges. If that happens, run Cypress nightly
  instead of per pull request.
