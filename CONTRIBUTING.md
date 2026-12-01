# Contributing to go-fuck

Thanks for taking the time to contribute! This document explains how to set up
the project, which checks CI runs and the conventions used in the repository.

## Prerequisites

- [Go](https://go.dev/dl/) 1.27 or newer (`encoding/json/v2`).
- [Task](https://taskfile.dev/installation/) for the convenience tasks. It is optional; every task
  documents the equivalent Go command below.
- [golangci-lint](https://golangci-lint.run/) v2 for `task lint` (CI installs it automatically).
- `git` and a GitHub account for opening pull requests.

The project primarily uses the standard library, with focused pure-Go terminal dependencies:
`golang.org/x/term` for raw terminal modes, `github.com/creack/pty` for Unix PTYs,
`golang.org/x/sys` for platform APIs, including the Windows pseudo-console calls, and
`github.com/rivo/uniseg` for Unicode grapheme segmentation and display width in the
Windows log renderer.
Go downloads the pinned modules automatically when building
or testing; run `go mod download` beforehand for offline work. Release binaries do not require Go,
cgo or separately installed modules. `github.com/google/go-cmp/cmp` is used only by tests for
readable structured diffs; it is not linked into the release executable. The optional
`task bench-compare` command runs a separately version-pinned `benchstat` tool and may need an
additional download; it is not a runtime dependency or part of the application module graph.
See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## Windows ConPTY lifecycle

The Windows adapter calls the ConPTY API directly through `golang.org/x/sys/windows`. It
creates two pipes, calls `CreatePseudoConsole`, stores the HPCON in a process attribute
list and starts the shell with `CreateProcess` and `EXTENDED_STARTUPINFO_PRESENT`. The
attribute list is deleted only after `CreateProcess` returns, and every construction
failure path closes the handles created so far.

After the child starts, the adapter closes its copies of the console-side pipe ends so the
pseudo console owns them and output can drain to EOF. The adapter keeps both master ends
as `os.File` values and the process handle for waiting and termination: delayed input
writes cannot target recycled handles, and output can drain independently of console
shutdown. `ResizePseudoConsole` and `ClosePseudoConsole` are serialized by one mutex, and
closing never closes the adapter-owned master pipes.

Two Win32 details are easy to get wrong and are covered by tests. The pseudoconsole
attribute value is the HPCON itself, not a pointer to it; and the startup information must
keep `STARTF_USESTDHANDLES` set, otherwise the shell attaches to the caller's console and
its output bypasses the pseudo-console pipes.

## Getting started

```bash
git clone https://github.com/leafevans/go-fuck.git
cd go-fuck
go build ./...
go test ./... -count=1
```

## Task targets

| Target                                            | Description                                                                |
| ------------------------------------------------- | -------------------------------------------------------------------------- |
| `task`                                            | print the list of tasks                                                    |
| `task build`                                      | build `go-fuck` (`go-fuck.exe` on Windows)                                 |
| `task test`                                       | run the test suite                                                         |
| `task test-race`                                  | run the test suite with the race detector (needs a C compiler)             |
| `task cover`                                      | run the test suite with coverage and print the total                       |
| `task bench`                                      | run the benchmarks (`go test ./internal/... -run '^$' -bench . -benchmem`) |
| `task bench-compare BEFORE=old.txt AFTER=new.txt` | compare repeated benchmark samples with the pinned `benchstat` tool        |
| `task bench-guard`                                | compare benchmark allocations with `benchmarks/baseline.txt`               |
| `task fuzz`                                       | run each native fuzz target for 20s as a local smoke test                  |
| `task vet`                                        | run `go vet`                                                               |
| `task fmt`                                        | format all Go files with `gofmt -s -w`                                     |
| `task fmt-check`                                  | fail when a Go file is not formatted                                       |
| `task lint`                                       | run `golangci-lint` with `.golangci.yml`                                   |
| `task vuln`                                       | run `govulncheck` against the package call graph                           |
| `task gosec`                                      | run the audited G115 security-analysis gate                                |
| `task gosec-audit`                                | write a full gosec report to `gosec.json` for manual review                |
| `task install`                                    | run `go install ./cmd/go-fuck`                                             |
| `task clean`                                      | remove built binaries, coverage, benchmark and GoReleaser artifacts        |
| `task packaging`                                  | regenerate Homebrew/Scoop manifests for `VERSION` from `CHECKSUMS`         |
| `task packaging-check`                            | validate that the committed distribution manifests are consistent          |
| `task rules-list`                                 | regenerate the rule list in `docs/rules.md`                                |
| `task rules-list-check`                           | fail when the `docs/rules.md` rule list is out of date                     |

The same fuzz targets also run daily in CI, in the `Fuzz` workflow. The test suite also guards the
allocation count of the rule-matching hot path, and CI publishes benchmark results as a build artifact.
The CI benchmark job compares the allocated bytes and objects per operation with
the committed `benchmarks/baseline.txt` and fails on a regression
(`task bench-guard` does the same locally). Timing is not compared because it depends on
the runner. When a change intentionally changes the allocations, regenerate the baseline:

```bash
go test ./internal/... -run '^$' -bench . -benchmem -count=1 > benchmark.txt
go run ./tools/benchguard -bench benchmark.txt -baseline benchmarks/baseline.txt -update
```

For statistical timing comparisons, collect repeated runs on the same host and toolchain and
use `task bench-compare BEFORE=old.txt AFTER=new.txt`; see
[the benchmark guide](benchmarks/README.md#comparing-repeated-benchmarks). This complements,
rather than replaces, the allocation gate. The external tool version is pinned in `Taskfile.yml`;
review it explicitly when updating development tools.

The tasks work on Windows as well (Task supplies its portable shell): small helper programs in
`tools/` replace shell tricks such as `rm -rf` and `test -z "$(gofmt -l .)"`. If Task is not
available, run the underlying commands:

```bash
go build ./...
go test ./... -count=1
go test ./internal/... -run '^$' -bench . -benchmem
go vet ./...
gofmt -s -w .
go run ./tools/checkfmt
go run ./tools/gen-rule-list
```

## Project layout

| Path                 | Contents                                                            |
| -------------------- | ------------------------------------------------------------------- |
| `cmd/go-fuck`        | the command's `main` package                                        |
| `internal/`          | implementation packages (rules, shells, settings, UI, ...)          |
| `internal/rules/`    | one file and one test file per correction rule                      |
| `Taskfile.yml`       | cross-platform build, test and release helper tasks                 |
| `tools/`             | small helper programs used by the Taskfile and CI                   |
| `scripts/`           | shell shims, release updaters, AUR/manifest scripts and CI checks   |
| `packaging/`         | AUR recipe (`aur/`), manifest consistency tests and packaging guide |
| `Formula/`           | Homebrew formula (`go-fuck.rb`)                                     |
| `bucket/`            | Scoop manifest (`go-fuck.json`)                                     |
| `benchmarks/`        | allocation baseline (`baseline.txt`) and candidate benchmark notes  |
| `docs/`              | configuration and built-in rule references                          |
| `docs/assets/`       | demo GIFs used by the README                                        |
| `release-notes/`     | per-release notes named after the published tag                     |
| `.github/workflows/` | CI and release workflows                                            |
| `PORTING.md`         | how the rules are ported from thefuck                               |
| `README.md`          | project overview and user documentation                             |

## Code style

- **Formatting.** Run `gofmt -s -w .` (`task fmt`). CI fails when any file is not formatted.
  Comments and identifiers must be in English.
- **Vetting.** `go vet ./...` must be clean.
- **Shell scripts.** Bash scripts use `#!/usr/bin/env bash` and `set -euo pipefail`; keep them
  clean under `task scripts-lint` (ShellCheck and `shfmt -i 2 -sr -ci` in CI), quote expansions and
  stay compatible with macOS's older Bash and BSD tools. The POSIX updater keeps `#!/bin/sh` with
  `set -eu` because WSL feeds it to `sh`. PowerShell helpers must keep loading on Windows PowerShell
  5.1 and stay clean under the PSScriptAnalyzer settings in the repository root.
- **Linting.** `task lint` runs `golangci-lint` with the repository configuration; keep the
  build green.
- **Security.** `task vuln` and `task gosec` are blocking CI checks. The versions are pinned in the
  Taskfile so local and CI results use the same tools. `task gosec-audit` produces the non-blocking
  full report used to audit intentional command execution and file access. The scanner is pinned to
  immutable upstream commit `ff25931a2edd` (`v2.30.1-0.20261026162949-ff25931a2edd`), not an official
  release: its module-directory loader fixes the large-package metadata failure in v2.30.0
  ([#1803](https://github.com/securego/gosec/pull/1803),
  [#1806](https://github.com/securego/gosec/pull/1806)). Replace the pin with a release containing
  those fixes after verification. Do not add `-quiet`: this scanner version can otherwise return
  success before reporting package-loading failures when no findings were produced.
- **Keep dependencies focused.** Prefer the standard library for application logic. A dependency
  should remove meaningful platform-specific complexity, remain pure Go and preserve single-binary
  cross-platform builds. Discuss new modules first; pin versions, run `go mod tidy` and
  `go mod verify`, review licenses and vulnerability reports, and update
  [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) when needed.
- **Errors and output streams.** Return errors instead of panicking. Wrap errors with `%w` so callers
  can inspect them with `errors.Is`/`errors.As`. Rules must not print directly. Normal information
  commands write to stdout; warnings, errors, debug messages and correction-flow diagnostics write
  to stderr. Use the writer-aware renderers in `internal/logs` so redirected output stays plain.
- **Documentation.** Every package has a package comment, and exported identifiers are documented
  following the usual Go doc conventions.
- **Platform specifics.** Keep OS specific code in files with `_windows.go`/`_unix.go` suffixes
  and build tags instead of runtime `if runtime.GOOS == ...` checks where practical.
- **Tests.** Prefer table driven tests with `t.Run` subtests. Keep test fixtures identical to the
  Python tests where possible.

## Adding a rule

Rules that ship with go-fuck are compiled into the binary, so a new rule is a Go file with a test
file. Local, machine specific rules can be dropped as JSON files into the configuration directory
instead; see [Creating custom rules](README.md#creating-custom-rules). The workflow below is for
rules that ship with go-fuck. The complete guide, including the rule interface, helper functions and
the test helpers, is [PORTING.md](PORTING.md). The short version:

1. Read PORTING.md completely.
2. Add `internal/rules/<rule_name>.go` with the match function, the correction function and an
   `init` function that registers the rule. Use the rule name from the Python module.
3. Add `internal/rules/<rule_name>_test.go`, porting the test cases from a
   local checkout of upstream thefuck (`tests/rules/test_<rule_name>.py`).
4. Run `go test ./internal/rules -run 'TestRule' -count=1`, `go build ./...` and
   `go vet ./...`.
5. Regenerate the rule list with `task rules-list` and commit the `docs/rules.md` change.
6. Do not edit files shared by several rules (`registry.go`, `testhelpers_test.go`) unless the
   change applies to every rule.
7. Reuse the shared helpers instead of copying parsing code: `cobra_suggestions.go` for Cobra's
   "Did you mean this?" block, `clap_suggestions.go` for the "tip: a similar subcommand exists"
   output of uv, cargo and rustup, and `dart_suggestions.go` for the Dart and Flutter suggestion
   block. The matching helpers live in `internal/utils`; prefer `ReplaceArgumentsSorted` and
   `FindLineByPrefix` over open coded loops.

## Testing

See the [script index](scripts/README.md) for user-facing commands, release helpers and test scripts.

- Run the full suite with `go test ./... -count=1`.
- `go test ./scripts -count=1` runs offline updater tests with mocked downloads
  and WSL calls, covering retries, checksum failures, rollback and cleanup.
  POSIX tests run on Linux and macOS; PowerShell tests run with available
  PowerShell 7 and Windows PowerShell 5.1 executables.
- Run only the rule tests with `go test ./internal/rules -run 'TestRule' -count=1`.
- On Linux with bash, zsh, fish and tcsh installed, run
  `bash scripts/check-shell-integration.sh ./go-fuck` to verify the generated aliases and
  `--setup` for every supported shell. CI runs the same script in the `Shell integration` job.
- Use `go test -race ./...` when a C compiler is available.
- Tests must pass on Linux, macOS and Windows; CI runs all three. Do not depend on the host shell,
  installed programs, network access or the user's configuration.
- CI checks total coverage separately on Linux (at least 95%) and Windows (at least 94%).
  Exercise real error paths and protect fixes with regression tests. Workspace readers are separate from their memoized
  wrappers so missing and malformed files can be tested without changing global caches.
- Use `t.Setenv`, `t.TempDir` and the injectable function variables documented in PORTING.md
  instead of real state. Never read or write the real go-fuck settings or shell history.
- If a rule spawns processes, declare the command as a package level function variable so tests can
  replace it (see PORTING.md).

## Commit messages

The project uses [Conventional Commits](https://www.conventionalcommits.org/):

```text
<type>(<optional scope>): <subject>

<optional body>

<optional footer>
```

Allowed types:

- `feat` — a new user facing feature (for example a ported rule)
- `fix` — a bug fix
- `docs` — documentation only
- `test` — tests only
- `chore` — build, tooling and maintenance work
- `refactor` — a code change that neither fixes a bug nor adds a feature

Guidelines:

- Use the imperative mood in the subject line: "add git_push rule", not "added git_push rule".
- Keep the subject at 72 characters or less and do not end it with a period.
- Explain the **why** in the body when the change is not obvious. Wrap lines at 72 characters.
- Reference issues in the footer, for example `Fixes #123`.
- One logical change per commit.

Examples:

```text
feat(rules): port git_push from thefuck

fix(shells): keep TF_SHELL when the parent process is a wrapper

docs: document the GOFUCK_* environment variables

chore(ci): test on Go 1.27 and stable
```

## Pull request checklist

- [ ] `go build ./...` succeeds.
- [ ] `go test ./... -count=1` succeeds.
- [ ] `go vet ./...` is clean.
- [ ] `task fmt-check` (or `gofmt -s -l .`) reports nothing.
- [ ] `task lint` (or the CI lint job) is clean.
- [ ] `task vuln` and `task gosec` are clean.
- [ ] New behavior is covered by tests; ported rules include the Python test cases.
- [ ] `task rules-list` was run when rules were added or renamed, and
      `task rules-list-check` passes.
- [ ] User facing changes update `README.md` and `PORTING.md` when relevant.
- [ ] Commits follow Conventional Commits and the branch is based on the latest `main`.
- [ ] CI is green on Linux, macOS and Windows.

## Release and versioning

See the [release notes index](release-notes/README.md) for older releases.

Releases are cut by pushing a `vX.Y.Z` tag; the Release workflow runs GoReleaser, and the
distribution manifests are regenerated from the release checksums afterwards (see
[packaging/README.md](packaging/README.md)). The release commit adds
`release-notes/vX.Y.Z.md` and bumps `internal/consts.Version` to the same version in one
change: GoReleaser overrides the version through ldflags, but builds without ldflags (for
example `go install`) report the constant, so the two must never drift. `scripts/update-manifests.ps1 -Version X.Y.Z` downloads
the release assets, runs `tools/update-packaging`, checks the packaging tests and, with
`-Commit`, commits the regenerated files; `-PushAur` also publishes the AUR package with
`scripts/push-aur.sh` (Git Bash or WSL, plus an AUR SSH key). After the
release, check that `go install github.com/leafevans/go-fuck/v4/cmd/go-fuck@latest` resolves the new
tag.

The project follows [Semantic Versioning](https://semver.org/):

- The **major** version is incremented for releases that change the documented behavior, the
  settings format or the `--json` contract in a breaking way.
- The **minor** version is incremented for new features and rules that stay backward compatible.
- The **patch** version is incremented for bug fixes and documentation only releases.

The major version is part of the Go module path: releases of the 4.x series are published under
`github.com/leafevans/go-fuck/v4`, which is what allows
`go install github.com/leafevans/go-fuck/v4/cmd/go-fuck@latest` to resolve the latest release. A
future major version has to change the module path and the imports together; the
`internal/consts.TestModulePathMatchesMajorVersion` test fails until they match.

## Reporting bugs

Open an issue with:

- the operating system and shell,
- the output of `go-fuck --version`,
- the command that failed and its output,
- what go-fuck suggested and what you expected instead,
- the output of `go-fuck --debug` when useful.

## License

By contributing you agree that your contributions are licensed under the MIT license used by this
project; see [LICENSE](LICENSE).
