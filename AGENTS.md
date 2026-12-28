# Agent guide

Chainsaw is a Go CLI that runs declarative, YAML-based end-to-end tests against Kubernetes clusters. See [README.md](README.md) and [VISION.md](VISION.md) for the purpose. See [CONTRIBUTING.md](CONTRIBUTING.md) for the contribution process.

## Commands

Prefer the Makefile targets. Run `make help` to list them.

| Task | Command |
|---|---|
| Build the CLI (runs `fmt`, `vet`, and `codegen-crds` first) | `make build` |
| Build without codegen | `SKIP_CODEGEN=true make build` |
| Run unit tests (needs a cluster, see below) | `make tests` |
| Run unit tests for one package | `go test ./pkg/mutate/... -count=1` |
| Run e2e tests (needs a cluster) | `make e2e-tests` |
| Run e2e tests that create their own kind cluster (needs Docker and `kind`) | `make e2e-tests-no-cluster` |
| Create a kind cluster | `make kind-cluster` |
| Format | `make fmt` |
| Vet | `make vet` |
| Lint | `golangci-lint run` |
| Regenerate generated files | `make codegen` |
| Check generated files are current | `make verify-codegen` |

Notes:

- There is no `make lint` target. CI runs `golangci-lint` with [.golangci.yml](.golangci.yml). Use a `golangci-lint` v2 binary built with a Go version at least as new as the one in `go.mod`, or it refuses to run.
- Some unit tests (`pkg/engine/functions`) use the cluster in your current kubeconfig context and expect the default kind cluster that `make kind-cluster` creates (control-plane node `kind-control-plane`). They fail against other clusters.
- On macOS, `make codegen` needs `gsed` (`brew install gnu-sed`).
- `make codegen` also needs `kubectl`, `docker` (for kind), `pip`, and `mkdocs`. It installs the other tools into `.tools/`.
- Pull request titles follow [Conventional Commits](https://www.conventionalcommits.org/) (`feat`, `fix`, `docs`, `ci`, `test`, `chore`, and so on). The `pr-semantics` workflow enforces this.

## Repository layout

| Path | Contents |
|---|---|
| `main.go` | CLI entry point. |
| `pkg/commands/` | One package per CLI command (`test`, `lint`, `build`, `assert`, `create`, `export`, `migrate`, `renovate`, `docs`, `version`). |
| `pkg/apis/` | API types: `v1alpha1` (`Test`, `StepTemplate`) and `v1alpha2` (`Configuration`), plus conversion. |
| `pkg/engine/` | Operation, check, binding, and cluster handling. |
| `pkg/runner/` | Test runner. |
| `pkg/loaders/`, `pkg/discovery/` | Load and discover test files. |
| `pkg/client/` | Kubernetes client wrappers, including a fake client for tests. |
| `pkg/expressions/`, `pkg/mutate/` | JMESPath and CEL expressions, and resource mutation. |
| `pkg/report/`, `pkg/model/` | Report generation (JSON and JUnit) and result models. |
| `pkg/data/` | Embedded CRDs and JSON schemas. |
| `testdata/` | Test fixtures. `testdata/e2e/` holds the e2e tests, run with Chainsaw itself. |
| `website/` | MkDocs documentation site. |
| `hack/` | Build helpers, including the `controller-gen` wrapper module. |

## Generated files: never edit by hand

Change the source, then run `make codegen` and commit the result. CI runs `make verify-codegen` and fails on any diff.

| Generated output | Source |
|---|---|
| `pkg/apis/**/zz_generated.*.go` | Types in `pkg/apis/` |
| `.crds/`, `pkg/data/crds/` | Types in `pkg/apis/` (kubebuilder markers) |
| `.schemas/json/`, `pkg/data/schemas/json/` | Types in `pkg/apis/` |
| `website/docs/reference/apis/` | Types in `pkg/apis/` and `website/apis/config.yaml` |
| `website/docs/reference/commands/` | Cobra commands in `pkg/commands/` |
| `website/docs/reference/jp/functions.md` | JMESPath functions, through `website/jp/main.go` |
| `testdata/e2e/examples/CATALOG.md` | Tests in `testdata/e2e/examples/` |

Also do not edit `.release-notes/v*.md` for released versions.

## Conventions

- Write Go that passes `go vet` and `golangci-lint`. Run `make fmt` before you commit.
- Add or update unit tests for every behavior change. Bug fixes need a test that fails without the fix.
- Test fixtures live in `testdata/`. Add an e2e example under `testdata/e2e/examples/` for user-facing behavior, then run `make codegen-tests-catalog`.
- If you change user-facing behavior, update the docs under `website/docs/`.
- Follow the [Google developer documentation style guide](https://developers.google.com/style) for docs, PR descriptions, and issue text: second person, active voice, present tense, sentence-case headings.
- Keep code comments to one short line, and only when the reason isn't obvious.
- Branch from `main` and open pull requests against `main`. Fill in the [pull request template](.github/PULL_REQUEST_TEMPLATE.md).

## Run e2e tests

`make e2e-tests` runs against your current kubeconfig context and creates resources there. For example, the `list` example leaves ConfigMaps `cm-1` and `cm-2` in the `default` namespace. Run `kubectl config current-context` first, and use a throwaway cluster.

Both e2e targets run the `dynamic-clusters` example. It creates a kind cluster named `dynamic` and deletes it during cleanup, even if creation failed because the cluster already existed. Delete or rename any existing kind cluster named `dynamic` before you run either target, or you lose it.

`make e2e-tests-no-cluster` needs no existing cluster, but it needs Docker and a `kind` executable on your `PATH`. `make kind-cluster` installs `kind` in `.tools/`, which isn't on your `PATH`. Install `kind` separately, or run `export PATH="$PWD/.tools:$PATH"`.

```bash
make kind-cluster          # once
make e2e-tests             # all e2e tests
make e2e-tests-no-cluster  # subset that needs no cluster
```

Run one example directly:

```bash
SKIP_CODEGEN=true make build
./chainsaw test testdata/e2e/examples/basic --config testdata/e2e/config.yaml --remarshal
```
