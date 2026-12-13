# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

`mermaid-ascii` is a Go CLI (cobra) that renders Mermaid flowcharts/graphs,
sequence diagrams and ER diagrams as Unicode box art or plain ASCII (`--ascii`).

This is a fork (branch `gridlayout`) that adds a second graph layout, `easy`,
translated from Perl's Graph::Easy 0.76, and DOT and Graph::Easy's own
notation as input syntaxes.
`easy` is the CLI default; `--layout classic` is upstream's layout. Design and
decisions: `docs/gridlayout/DESIGN.md` (also `ALGORITHM.md`, `SEAM.md`,
`DIAGNOSTICS.md`). Upstream's web UI was removed in this fork.

## Commands

```bash
go build                                   # binary ./mermaid-ascii
go test ./...                              # full suite; fast, run it often (CI runs exactly this)
go test ./pkg/graph -run '^TestASCII$/^ampersand_lhs.txt$' -v   # one graph golden file
go test ./pkg/sequence -run '^TestSequenceDiagramRendering$/^loop_basic.txt$' -v
go test ./pkg/er -run '^TestErDiagramRendering$/^self_relationship.txt$' -v
echo 'graph LR
A --> B' | go run . --ascii                # render from stdin; -f FILE also works
go run . -f x.mermaid --layout classic --coords   # overlay grid/drawing coords (classic debugging)
go run . -f x.mermaid --layout classic -v         # debug logging from the classic layout
go run . -f x.dot --verify --diagnostics json      # DOT; run the checker; diagnostics as JSON on stderr
go run . -f x.txt --from graph-easy                # Graph::Easy's notation ([ A ] --> [ B ])
go run . -f x.txt --to dot                         # write the graph as DOT instead of drawing it
go test ./pkg/gridlayout -run '^TestCases$/^crossing$' -v   # one easy-layout corpus graph
UPDATE_GOLDEN=1 go test ./pkg/gridlayout ./pkg/dot  # rewrite easy-layout golden files, then review them
scripts/determinism.sh                     # 20 runs over the corpora must give the same bytes
GRAPH_EASY=/path/to/Graph-Easy-0.76 scripts/compare-graph-easy.sh   # rewrite docs/gridlayout/comparison.md
```

Pre-commit runs `go fmt`, `golangci-lint` and the unit tests. `make` builds
`build/mermaid-ascii` plus shell completions; `nix build` is also checked in CI.

## Architecture

`main.go` → `cmd/root.go` reads the input, builds a `diagram.Config` from
flags, and calls `render.Run`, which returns a `Report` (output, size,
diagnostics, exit code); the CLI only prints it. `render.Run` detects the syntax
(`--from auto`: DOT, Graph::Easy or Mermaid by the first non-comment line),
sends DOT, Graph::Easy and Mermaid flowcharts with `Layout == "easy"` to the easy path (`render/easy.go`),
and everything else to the upstream path below (`RenderDiagramWithStatus`).

`pkg/render` is the dispatch layer:
- strips YAML frontmatter (`diagram.StripFrontmatter`); a `title` is printed above the output,
- `DiagramFactory` picks the type: `sequence.IsSequenceDiagram`, then
  `er.IsErDiagram`, otherwise **everything falls back to graph**,
- adapters in `render/diagram.go` wrap each package behind the
  `diagram.Diagram` interface (`Parse`, `Render(*Config)`, `Type`).

Adding a diagram type means: a new `pkg/<type>` with `Is…Diagram`/`Parse`/`Render`,
an adapter in `render/diagram.go`, and a check in `DiagramFactory` before the
graph fallback.

`pkg/diagram` holds the shared `Config` (validated; constructors for CLI, web
and tests), frontmatter handling, and `testutil` (golden-file readers).

The three renderers share no layout code:

- **`pkg/graph`** (flowcharts). `Parse` (`parse.go`, line/regex based) produces
  `Properties`; `Properties.Apply(config)` copies padding/charset/style in;
  `Draw` builds a `graph` and runs `createMapping()` then `draw()`.
  Layout works on a coarse **grid**: each node takes 3×3 grid cells with one
  cell between nodes, children are placed one "level" (+4) further along the
  direction (LR or TD). Edges are routed on the grid with A* (`arrow.go`
  `getPath`), then grid coords are converted to **drawing** coords
  (`gridToDrawingCoord`, column widths from `setColumnWidth`). Each edge is
  drawn as separate layers (line, corners, arrowhead, box-start, label) that
  are merged in a fixed order in `graph.draw()`: dotted lines under other lines,
  junction characters merged (`mergeJunctions`), subgraph labels last.
  `fanout.go` handles one-node-to-many edge bundles; subgraph bounding boxes and
  offsets live in `graph.go`. For classic, `--max-width` is a retry in the
  render adapter with `paddingX=paddingY=1` if the output is too wide.
  `StyleType` `"html"` vs `"cli"` controls how `classDef` colors are emitted.
  `Properties.Model()` turns the parse into a `graphmodel.Model` (the seam,
  `docs/gridlayout/SEAM.md`); `Classic` is upstream's layout behind the
  `graphmodel.Layout` interface.
- **`pkg/sequence`**: `parser.go` produces participants plus a flat list of
  `Event`s (messages, notes, fragment start/else/end, activations, create/destroy);
  `renderer.go` computes column positions (`calculateLayout`) and emits the
  output line by line, wrapping nested fragments as frames. Glyph sets are in
  `charset.go`. Uses the `Sequence*` fields of `Config` (not exposed as CLI flags).
- **`pkg/er`**: `parser.go` → `ErDiagram`; `renderer.go` renders each entity
  as a table block; `layout.go` places blocks on a rune canvas and routes each
  relationship in its own lane through an overlay of solid/dashed bits that is
  composited into box-drawing glyphs. `Render` takes only `useAscii`; padding
  flags do not affect ER output.

The fork's packages:

- **`pkg/graphmodel`**: `Model` (nodes, edges, groups, hints, by index in source
  order), `Placed` (every character of the layout), `Options`, `Diagnostic`.
- **`pkg/gridlayout`** (`easy`): `Easy.Fit`/`Place`. Phases: `prepare.go`
  (node growth), `rank.go`, `chain.go`, `queue.go`, `run.go` (backtracking),
  `place.go`, `route.go`/`astar.go`, `group.go` (groups laid out inside out,
  edges across frames routed and repaired last), `size.go` (grid → characters),
  `compact.go` (squeeze), `fit.go` (`--max-width` ladder), `hints.go`,
  `draw.go`. `verify/` is the property checker run by every layout test and by
  `--verify`.
- **`pkg/dot`**: hand-written lexer and recursive-descent parser for a DOT
  subset into `Model`; unsupported input is a `syntax` error with `fixes`.
  `write.go` is the other way, `--to dot`: a `Model` as DOT that `Parse`
  reads back as the same model (`pkg/render/todot_test.go` checks it over
  every corpus).
- **`pkg/grapheasy`**: Graph::Easy's own notation into `Model`, read by
  fragments in the order of Graph::Easy's `Parser.pm` (DESIGN.md §9.4);
  `edge.go` lists edge readings in Perl's backtracking order, as Go's
  regexp has no back references.

Rules for the fork's code: deterministic output (never decide anything by
ranging over a map; `maprange_test.go` checks), never drop an edge or label
silently (report a diagnostic, exit 4), no new Go modules, Go 1.21 language
level. New files start with `// SPDX-License-Identifier: GPL-2.0-or-later`;
files from upstream carry no SPDX line and stay MIT (`NOTICE`). Commit
messages follow upstream's style (`feat(gridlayout): ...`, `fix(graph): ...`).

All renderers measure text by terminal display width (`go-runewidth`), not
bytes or runes; CJK, emoji and combining marks have dedicated golden tests.

## Tests

Most behavior is pinned by golden files: mermaid input, a line containing only
`---`, then the expected output. Every change needs a test (from
`.cursor/rules/tests.mdc`), usually a new golden file. Where they live and how
they are picked up differs per type:

| Type | Directory | Charset | Discovery | Comparison |
|---|---|---|---|---|
| graph | `pkg/graph/testdata/ascii/` | ASCII | every `*.txt` | exact, trailing spaces matter |
| graph | `pkg/graph/testdata/extended-chars/` | Unicode | every `*.txt` | exact |
| graph | `pkg/graph/testdata/multibyte/` | ASCII | every `*.txt` | exact |
| sequence | `cmd/testdata/sequence/`, `sequence-ascii/` | Unicode / ASCII | **explicit list** in `pkg/sequence/renderer_test.go` | trailing whitespace ignored |
| ER | `cmd/testdata/er/`, `er-ascii/` | Unicode / ASCII | every `*.txt` | trailing whitespace ignored |

- A new sequence golden file is not run until its name is added to the lists in
  `pkg/sequence/renderer_test.go` (Unicode list, ASCII list, ASCII smoke list).
- Graph golden files may start with `paddingX = N`, `paddingY = N` or
  `maxWidth = N` lines before the mermaid code (defaults 5/5/none). In expected
  output, `␠` stands for a space (used to keep significant trailing spaces visible).
- Sequence and ER files are split on `\n---\n`, so `---` inside ASCII art is fine
  there.
- `scripts/fix_test.sh <file> [flags]` regenerates a graph golden file from its
  input via `go run main.go` (pass `--ascii` for `testdata/ascii`, and
  `--layout classic`, now that `easy` is the default). It drops any
  `paddingX/paddingY/maxWidth` header lines, so re-add them afterwards, and
  review the regenerated output rather than accepting it blindly.

The easy layout is tested on corpora, each graph through layout + checker
(`check` in `pkg/gridlayout/easy_test.go`):

- `pkg/gridlayout/testdata/graph-easy/`: Graph::Easy's `t/in/*.txt` converted
  to Mermaid (`scripts/graph-easy-to-mermaid.pl`); `skipped.txt` lists the rest.
- `pkg/gridlayout/testdata/cases/`: hand-written set, each with a DOT twin in
  `pkg/dot/testdata/cases/` that must draw byte-identically
  (`pkg/dot/same_test.go`). A `%% max-width: N` line sets the width.
- `pkg/dot/testdata/graph-easy/`: Graph::Easy's `t/in/dot`, compared with what
  Graph::Easy reads (`.ge` lists from `scripts/graph-easy-dot-lists.pl`).
- `pkg/grapheasy/testdata/graph-easy/`: Graph::Easy's `t/in/*.txt` read
  natively, compared with `.ge` lists from `scripts/graph-easy-txt-lists.pl`
  and drawn through the checker; `testdata/parser.txt` holds the cases of
  `t/parser.t`. Files rejected or read otherwise are listed with a reason in
  `corpus_test.go`.
- `TestRandom*`: generated graphs with fixed seeds; thresholds on unrouted
  edges and kept hints.

`NAME.golden` files there are a regression guard only (Unicode, written by
`UPDATE_GOLDEN=1`); edges a corpus graph is known to lose are pinned by name
in `corpus_test.go`.
