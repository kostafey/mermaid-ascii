<!-- SPDX-License-Identifier: GPL-2.0-or-later -->

# Baseline before the grid layout work

Recorded 2026-12-11 on branch `gridlayout`, created from fork `master` at
`17ba896` (equal to `upstream/master`, "Merge pull request #111").

## Toolchain

- Go 1.25.6 linux/amd64 locally; `go.mod` says `go 1.21`, CI uses Go 1.22.
- `golangci-lint` (named in `.pre-commit-config.yaml`) is not installed
  locally, so the lint hook was not run.

## Results

| Check | Result |
|---|---|
| `go build` | ok |
| `go test ./...` | all packages ok |
| `go vet ./...` | clean |
| `gofmt -l .` | no files |
| `go list -m all \| wc -l` | 56 modules (before §5.6 removes `gin`) |

`go test ./...` (timings dropped):

```
?   	github.com/AlexanderGrooff/mermaid-ascii	[no test files]
ok  	github.com/AlexanderGrooff/mermaid-ascii/cmd
ok  	github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram
ok  	github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram/testutil
ok  	github.com/AlexanderGrooff/mermaid-ascii/pkg/er
ok  	github.com/AlexanderGrooff/mermaid-ascii/pkg/graph
ok  	github.com/AlexanderGrooff/mermaid-ascii/pkg/render
ok  	github.com/AlexanderGrooff/mermaid-ascii/pkg/sequence
```

892 test results, all `pass` (166 top-level tests, the rest subtests, mostly
one per golden file):

| Package | Results |
|---|---|
| `cmd` | 1 |
| `pkg/diagram` | 20 |
| `pkg/diagram/testutil` | 1 |
| `pkg/er` | 196 |
| `pkg/graph` | 293 |
| `pkg/render` | 29 |
| `pkg/sequence` | 352 |

The full sorted list is in [`baseline-tests.txt`](baseline-tests.txt). To
compare a later tree against it:

```bash
go test -count=1 -json ./... 2>/dev/null \
  | jq -r 'select(.Test and (.Action=="pass" or .Action=="fail" or .Action=="skip"))
           | "\(.Action)\t\(.Package | ltrimstr("github.com/AlexanderGrooff/mermaid-ascii/"))\t\(.Test)"' \
  | LC_ALL=C sort -t$'\t' -k2,2 -k3,3 -u \
  | diff docs/gridlayout/baseline-tests.txt -
```

## Size

- 8,056 lines of non-test Go, 5,164 lines of tests.
- 324 golden files: 145 graph (`pkg/graph/testdata/`: 94 ascii,
  48 extended-chars, 3 multibyte), 96 sequence and 83 ER (`cmd/testdata/`).
