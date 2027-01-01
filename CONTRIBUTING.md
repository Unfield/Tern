# Contributing to Tern

Thanks for your interest in Tern. This guide explains how to get set up and how changes get merged.

## Ground rules

- Be respectful. Everyone taking part follows the [Code of Conduct](CODE_OF_CONDUCT.md).
- **Open an issue before starting large changes.** New features, API changes and anything touching the architecture should be discussed first, so nobody's work is wasted. Small fixes (typos, obvious bugs, docs) can go straight to a pull request.
- Report security problems privately. See [SECURITY.md](SECURITY.md).

## Prerequisites

| Tool | Version |
|---|---|
| Go | 1.26 or newer |
| Node.js | 22 or newer |
| pnpm | 10 or newer |
| [golangci-lint](https://golangci-lint.run) | v2 |

## Getting started

```sh
git clone https://github.com/Unfield/Tern.git
cd Tern
pnpm install
make check   # format check, lint, vet, tests: what CI runs, less the examples' tests
```

Useful targets:

```sh
make build   # build the tern CLI into ./bin
make test    # Go tests with the race detector
make lint    # golangci-lint + TypeScript typecheck
make fmt     # format Go code
make check-examples   # the examples' Go tests that CI runs (shelf, ui, native-todo)
```

`make check` runs Tern's own tests and examples/native-todo's headless runs. `make check-examples` adds what CI's end-to-end jobs run with `go test` in examples/shelf and examples/ui (their web tests and `TestNative`, the app's pages run in the native router without a phone) and all of examples/native-todo. It takes about three minutes more, as it builds each app and its native bundle, so it is a target of its own: run it when you change `mobile/`, `packages/tern/src/native/`, `internal/nativeapp/`, the layout engine or Tern UI.

### Screenshot tests

`examples/ui/tests/visual.spec.ts` screenshots every region of the UI gallery in light and dark mode at desktop and phone width, and CI fails when one changes. Fonts render differently on macOS, so the baselines in `examples/ui/tests/__screenshots__` come from Linux and the tests skip elsewhere.

When a change to a component is meant to change how it looks, retake the baselines:

1. Push your branch and run the **UI snapshots** workflow on it (Actions tab, or `gh workflow run ui-snapshots.yml --ref <branch>`).
2. Download the screenshots into place and commit them:

   ```sh
   rm -rf examples/ui/tests/__screenshots__
   gh run download <run-id> -n ui-snapshots -D examples/ui/tests/__screenshots__
   ```

On Linux, `make ui-snapshots` does the same locally. When a test fails in CI, the `playwright-report-ui` artifact has the expected, actual and diff images.

### Native host tests

The **Native hosts** workflow builds `examples/native-todo`, `examples/shelf` and `examples/ui` for the iOS Simulator (on a macOS runner) and an Android emulator (on Linux, x86_64 with KVM), and drives them through the Swift and Java hosts with `tern native test` and the scripts in each example's `tests/native`. It runs on pull requests and on pushes to any branch, `main` included. It is a workflow of its own because GitHub's macOS runners are scarce: the iOS job can wait in the queue for a long time, and that doesn't hold up CI.

When you change a host (`mobile/ios`, `mobile/android`) or what it shows, run the same tests on your Mac before you push, with a Simulator booted or an emulator running:

```sh
scripts/native-host-tests-sim.sh            # iOS, on the iPhone 17e simulator CI uses
scripts/native-host-tests.sh android        # or: android -serial emulator-5554
```

`native-host-tests-sim.sh` creates a simulator named "Tern Host Tests" of the model CI boots, the smallest current iPhone, once and reuses it, so a step that passes on your Mac doesn't fail in CI because a button is below the fold of a smaller screen. `scripts/native-host-tests.sh ios -sim <name>` runs on any other simulator. `-only ui` or `-skip ui` right after `ios` or `android` runs one example, or all but one, as CI's two iOS jobs do.

A failed step logs `script: FAIL` with what VoiceOver or TalkBack read on the screen at that moment; the workflow's `native-hosts-ios-*` and `native-hosts-android` artifacts have each script's log and a screenshot of where it ended. If a change to an example's screens moves text a script looks for, update the script in the same change. See [Host tests](docs/native/development.md#host-tests).

## Repository layout

```
cmd/tern/           CLI entry point
kit/                Public Go runtime package that apps import
internal/           Private Go packages (codegen, dev server, build)
packages/tern/      npm package: client runtime and Vite plugin
examples/           Example apps
docs/               Architecture, roadmap, decision records
```

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for how the pieces fit together.

## Making a change

1. Fork the repo and create a branch from `main`, e.g. `fix/router-trailing-slash`.
2. Make your change, with tests. Bug fixes should include a test that fails without the fix.
3. Run `make check` (and `make check-examples` for a change to Tern Native, the layout engine or Tern UI).
4. Add an entry under `Unreleased` in [CHANGELOG.md](CHANGELOG.md) if users will notice the change.
5. Open a pull request and fill in the template.

### Commit messages

We use [Conventional Commits](https://www.conventionalcommits.org):

```
feat(router): support optional [[param]] segments
fix(typegen): emit nullable fields for pointer types
docs: explain layout data inheritance
```

Common types: `feat`, `fix`, `docs`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`. Mark breaking changes with `!` (e.g. `feat(kit)!: ...`) and explain them in the body.

### Code style

- **Go:** `gofmt`/`goimports` formatting, and `golangci-lint` must pass. Exported identifiers need doc comments. Prefer the standard library; new dependencies need a reason in the PR.
- **TypeScript:** strict mode, no `any` without a comment explaining why.
- Keep the public API small. Anything exported from `kit/` or `@ternkit/tern` is a promise we have to keep.

## Architectural decisions

Significant design decisions are recorded as ADRs in [docs/adr](docs/adr). If your change alters one, or makes a new decision of similar weight, add or update an ADR in the same pull request.

## Releases

Maintainers cut releases from `main` using semantic versioning. Changes to anything covered by the [stability promise](docs/stability.md) must be backward compatible, except in a major release.

Work lands on `main` only after it passed on its branch: push the branch, wait until **CI** and **Native hosts** are green on it, then merge. CI runs on every branch for this.

To release:

1. Move the `Unreleased` entries in [CHANGELOG.md](CHANGELOG.md) under a new version heading and commit.
2. Tag and push: `git tag v0.4.0 && git push origin v0.4.0`.

The release workflow's first job waits for the **CI** and **Native hosts** runs on the tagged commit and stops the release if either didn't succeed. When a job failed for want of a runner, rerun it, then rerun the release workflow.

Then the [release workflow](.github/workflows/release.yml) tests, builds `tern` binaries for Linux, macOS and Windows with GoReleaser, and publishes a GitHub release. The Go module is available from the module proxy as soon as the tag exists.

Publishing `@ternkit/tern` to npm is part of the same workflow and is enabled by the repository variable `NPM_PUBLISH=true`. It uses npm [trusted publishing](https://docs.npmjs.com/trusted-publishers): npmjs.com trusts the `release.yml` workflow of `Unfield/Tern`, so no npm token is stored in the repository.

## License

By contributing, you agree that your contributions are licensed under the [MIT License](LICENSE).
