# Candidate processing benchmarks

Run the candidate benchmarks with the toolchain required by `go.mod`:

```sh
go test ./internal/corrector ./internal/ui -run '^$' -bench 'BenchmarkOrganizeCommands|BenchmarkFzfCandidates' -benchmem -count=3
```

The shared command set preserves `CorrectedCommand.Equal` semantics: script and
side effect identify a candidate, while priority and rule name do not. The
corrector preserves its first suggestion, sorts the remaining candidates stably,
and compacts a copy of the input. The fzf selector uses the same set while
keeping display labels separate from executable scripts.

Measurements on Windows amd64 with Go 1.27.4, before and after the shared set:

| Workload                                                                | Bytes/op before | Bytes/op after | Allocations/op before | Allocations/op after |
| ----------------------------------------------------------------------- | --------------: | -------------: | --------------------: | -------------------: |
| Organize 1,000 distinct scripts                                         |          70,992 |         62,800 |                     7 |                    6 |
| Prepare 1,000 fzf candidates                                            |         177,424 |        125,648 |                 1,012 |                   12 |
| Organize 4,000 candidates with shared scripts and distinct side effects |         283,968 |        575,530 |                    19 |                   49 |

The last workload includes duplicates and three distinct side effects per script,
counting the absence of a side effect. Its median time over three runs dropped
from 39.9 ms to 1.06 ms on this host. It trades additional membership storage for
eliminating a scan of all preceding suggestions for each distinct side effect.
The extra index is allocated only when a script has more than one side effect.

Times depend on the host and load. CI guards allocated bytes and object counts
using `baseline.txt`, measured on Linux with the toolchain from `go.mod`.

## Comparing repeated benchmarks

Use the same host, Go toolchain, benchmark pattern and flags for both revisions.
Keep the host load comparable, collect at least ten samples per revision, and
consider interleaved runs when timing noise or drift matters:

```sh
go test ./internal/corrector ./internal/ui -run=NoTests -bench='BenchmarkOrganizeCommands|BenchmarkFzfCandidates' -benchmem -count=10 > before.txt
# Apply the change, then repeat the same command with output redirected to after.txt.
task bench-compare BEFORE=before.txt AFTER=after.txt
```

Without Task, run the exact pinned tool version:

```sh
go run golang.org/x/perf/cmd/benchstat@v0.0.0-20261117185222-4febdb082b2c before.txt after.txt
```

`benchstat` summarizes repeated samples and reports statistical A/B comparisons.
A small or noisy sample, or a difference without statistical evidence, is not a
proven speedup. Inspect the sample spread and benchmark scope; a microbenchmark
is not whole-CLI latency. This optional development tool is version-pinned in
`Taskfile.yml`, runs outside the application module graph, and may download its
own dependencies. Its first use needs network access (or a pre-populated Go
module cache). Update the pin and this command together after reviewing the tool.
The existing CI `benchguard` allocation thresholds remain unchanged.

## Rule matching on long captured output

`internal/rules` benchmarks the rule scan for a short capture
(`BenchmarkRuleMatchingAllRules`) and for a 4,000 line capture
(`BenchmarkRuleMatchingLongOutput` with `build` and `git` sub-benchmarks).
The long benchmark exists because several rules inspect every captured byte: a
rule that scans a 200 KB capture without a cheap literal check shows up there,
while it is invisible with a normal failure message.
`BenchmarkMissingSpaceExecutable` covers the executable prefix scan of the
missing space rule on a synthetic 5,000 name list.

Run them with:

```sh
go test ./internal/rules -run '^$' -bench 'BenchmarkRuleMatchingLongOutput|BenchmarkMissingSpaceExecutable' -benchmem
```

Measurements on Windows amd64 with Go 1.27.4, medians of three runs, before and
after the two rule scan pull requests:

| Workload                                |                                  v4.2.2 |                              after #20 |                     after #23 (v4.2.4) |
| --------------------------------------- | --------------------------------------: | -------------------------------------: | -------------------------------------: |
| `BenchmarkRuleMatchingLongOutput/build` | 19.82 ms/op, 430,940 B/op, 20 allocs/op | 1.82 ms/op, 217,300 B/op, 17 allocs/op | 1.64 ms/op, 217,100 B/op, 15 allocs/op |
| `BenchmarkRuleMatchingLongOutput/git`   | 37.12 ms/op, 710,622 B/op, 23 allocs/op | 5.06 ms/op, 430,800 B/op, 18 allocs/op | 2.94 ms/op, 430,600 B/op, 16 allocs/op |

The remaining allocated bytes are the rules that still lower case the capture
(`sudo` and `git_hook_bypass`). Times depend on the host; `baseline.txt`
guards allocated bytes and allocations, not time.

## Windows ConPTY log processing

From the repository root on Windows, run:

```powershell
go test ./internal/instant -run '^$' -bench '^BenchmarkConPTY$' -benchmem -cpu=1 -count=3
```

All three cases replay the same deterministic 114,232-byte synthetic log with
512 commands, prompt redraws, cursor movement, color escapes, and Unicode
output. No running shell or ConPTY session is needed. `Render` measures only
in-memory rendering; both `LastOutput` cases include opening and reading a
local temporary log, rendering, and command matching. The hit finds the newest
completed command; the miss searches the whole log for an absent command.
Log and fixture creation are outside the timed loops.

Medians of three runs on Windows amd64 with Go 1.27.4 and an AMD Ryzen 7 7730U:

| Sub-benchmark    |      ns/op |      B/op | allocs/op |
| ---------------- | ---------: | --------: | --------: |
| `Render`         |  2,790,121 | 1,195,713 |    19,492 |
| `LastOutputHit`  |  3,751,406 | 1,671,835 |    20,598 |
| `LastOutputMiss` | 10,656,182 | 3,870,139 |    61,527 |

These figures are a Windows reference, not part of the Linux CI allocation
baseline in `baseline.txt`.

### Echo matching on a log miss

The CPU profile of the original 512-command miss attributed about 67% of
samples to echo matching and 28% to ConPTY rendering. Matching now sanitizes
each candidate row once and skips terminal replay for plain UTF-8 rows.

On the same Windows host, three interleaved before/after runs at `-cpu=1`
and `-benchtime=350ms` gave these medians for the 512-command fixture:

| Sub-benchmark  |  Before |   After |   B/op before → after | allocs/op before → after |
| -------------- | ------: | ------: | --------------------: | -----------------------: |
| Render         | 2.62 ms | 2.67 ms | 1,195,713 → 1,195,713 |          19,492 → 19,492 |
| LastOutputHit  | 3.25 ms | 3.22 ms | 1,671,837 → 1,671,063 |          20,599 → 20,577 |
| LastOutputMiss | 8.49 ms | 3.77 ms | 3,870,141 → 1,973,141 |          61,527 → 24,650 |

Run `-bench '^BenchmarkConPTY(Size)?$'` to include the 64- and 2,048-command
fixtures. In separate three-run sets, median misses fell from 1.32 to 0.77 ms
and from 35.24 to 15.13 ms respectively. These are synthetic measurements,
not end-to-end shell latency.

## Unix interactive key input

The terminal adapter now uses `golang.org/x/term` instead of launching `stty`
to save, set and restore the terminal mode for every key. Reproduce the full
mode/read/restore path on Linux or macOS with:

```sh
go test ./internal/system -run=NoTests -bench=BenchmarkGetKeyOnTerminal -benchmem -benchtime=100x -count=3
```

On Ubuntu WSL, Linux amd64, Go 1.27.4 and a Ryzen 7 7730U, the same PTY
benchmark before and after the adapter change gave these medians of three runs:

| Implementation            |  Time/op |   B/op | allocs/op |
| ------------------------- | -------: | -----: | --------: |
| Three `stty` subprocesses | 5.082 ms | 62,740 |       205 |
| `x/term`                  | 80.53 µs |     52 |         2 |

PTY setup is excluded; each timed iteration writes one key to the PTY master
and calls `GetKey` on the slave, including raw mode and restoration. This is
about 63× faster for this particular key-input path on this host, not for the
whole program or rule matching. The small three-run sample is descriptive,
not a statistical confidence claim; timings vary with host and load.
The CLI remains a single binary and no longer needs `stty` for key input.

## Unicode grapheme-aware rendering

An initial isolated Windows/amd64 Go 1.27.4 prototype compared the legacy ConPTY
renderer with `github.com/rivo/uniseg` v0.4.7 (Unicode 15.0 tables). The library is
now a runtime dependency of the Windows renderer, with cluster-preserving cells
rather than a per-rune width substitution. Grapheme-aware width improves important cases:

| Text | Legacy width calculation | `uniseg.StringWidth` |
| --- | ---: | ---: |
| `中文Ａ` | 6 | 6 |
| `👨‍👩‍👧‍👦` | 8 | 2 |
| `👍🏽` | 4 | 2 |
| `🇺🇸` | 2 | 2 |
| Ten U+200B command-marker characters | 10 synthetic cells | 0 |

These are algorithm outputs, not measurements of every terminal/font. Replacing
`runeWidth` alone is unsafe: applying the library per rune makes the flag occupy
four columns rather than two, while zero-width filtering would drop command
markers. The legacy `screenLine []rune` model could not preserve a whole grapheme
cluster, and its wide-cell repair assumed one or two columns. The library also
returns three/four columns for some dash characters.

The integrated renderer stores complete grapheme clusters and repairs whole
clusters when cursor-based editing touches any occupied column. U+200B command
markers retain their explicit synthetic one-cell behavior rather than inheriting
Unicode zero-width filtering. Styling-only SGR sequences do not split a cluster;
cursor movement, other controls and resize events remain layout boundaries.
Width-only microbenchmarks are not a renderer performance comparison: this change
primarily improves Unicode correctness and removes locally maintained width tables,
not the rule-matching hot path or whole-CLI latency.

### Final renderer allocation/time trade-off

The final Windows/amd64 Go 1.27.4 comparison used the unchanged 512-command
fixture at baseline commit `99da5c658bb15775a27db23adc3d5846965ca8a9` on a Ryzen 7
7730U. Isolated test binaries ran 12 alternating AB/BA pairs in one quiet window,
with one excluded warmup per binary and identical TEMP/TMP. Each invocation used:

```sh
-test.run=^$ -test.bench=^BenchmarkConPTY$ -test.benchmem -test.cpu=1 -test.benchtime=200ms -test.count=1
```

Pinned benchstat `v0.0.0-20261117185222-4febdb082b2c` analyzed 12 samples per
revision. Its nonparametric distribution tests are not paired effect estimators.

| Case | Median time baseline → final | Time result | Bytes/op change | Allocs/op baseline → final |
| --- | ---: | --- | ---: | ---: |
| Render | 3.380 → 3.783 ms | p=.068; inconclusive | -28.11% | 19,492 → 8,421 (-56.80%) |
| LastOutputHit | 4.126 → 4.549 ms | +10.25%, p=.017 | -20.11% | 20,576 → 9,504 (-53.81%) |
| LastOutputMiss | 4.494 → 5.029 ms | p=.198; inconclusive | -18.49% | 22,600 → 11,529 (-48.99%) |

All allocation/byte reductions had p<.001. Timing dispersion was substantial
(roughly ±10–33%); non-significant timing differences do **not** establish parity.
The Hit case still has a significant timing regression. This is a correctness
and allocation trade-off, not a whole-CLI speedup or a claim of no regressions.
The old renderer does not preserve the same Unicode graphemes.

A Render CPU profile guided narrow changes: safe ASCII width prefixes, shared
uniseg segmentation, strings.Join for row cells, bounded retired-row reuse and
builders only for actual wrapped-line joins. The final profile attributed 8.31%
cumulative CPU samples to cellWidth (previously 21.53%) and 2.29% to malformed
UTF-8 normalization. Profile shares are diagnostic, not measured speedup ratios.
Earlier preoptimization measurements ran in another window, where even the
baseline was slower; their timing differences must not be attributed entirely
to these changes. No local Unicode tables, caches or row metadata were added.
