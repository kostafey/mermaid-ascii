<!-- SPDX-License-Identifier: MIT -->

# The seam: a layout interface for `pkg/graph`

Status: reviewed in step 2, implemented in step 3. Code references in §1
and §7 are to `4490283` on branch `gridlayout`, before the seam. This
document covers §5.1: what changes in upstream's code so that a second
layout can sit beside the existing one. Where the implementation differs
from the plan reviewed in step 2, the text says so.
Field-level detail of `Placed` cells and of the hints belongs to
`DESIGN.md`; here they appear only as far as the seam needs them.

## 1. How `pkg/graph` works today

```
graph.Parse(src, styleType) -> *Properties      parse.go:530
Properties.Apply(*diagram.Config)               parse.go:723
graph.Draw(*Properties) string                  draw.go:253
  mkGraph -> setStyleClasses -> setSubgraphs -> createMapping -> draw -> drawingToString
```

`pkg/render/diagram.go:66-111` (`GraphDiagram`) calls these three and wraps
`--max-width`: draw once, measure, and if too wide draw again with
`PaddingBetweenX = PaddingBetweenY = 1` (diagram.go:94-104).

### What the parser produces (`Properties`, parse.go:25-40)

| Field | Content |
|---|---|
| `data` | `orderedmap[name][]textEdge`: every node as a key in first-appearance order, each key holding the edges that leave it, in creation order |
| `nodeSpecs` | `map[name]graphNodeSpec`: label (`graphLabel`: lines and display width), explicit-label flag, style class name |
| `styleClasses` | `*map[name]styleClass` from `classDef` |
| `subgraphs` | `[]*textSubgraph` in `subgraph` line order: id, name, label, member names, parent and children pointers |
| `graphDirection` | `"LR"` or `"TD"` only: RL is stored as LR and BT as TD (parse.go:615-625) |
| `paddingX`, `paddingY`, `boxBorderPadding`, `styleType`, `useAscii`, `ShowCoords` | layout and drawing settings, set by `Parse` defaults, by `paddingX = N` lines at the top of the source (parse.go:570-592), and by `Apply` |

The parser keeps no source line numbers. `splitGraphLines` (parse.go:130)
joins lines inside `[...]` and also splits on a literal `\n` outside brackets,
so one logical line is not always one physical line.

### What each phase writes into `graph` (graph.go:32-50)

| Field | Written by | Phase |
|---|---|---|
| `nodes`, `edges` (from, to, text, stroke, head, isBidirectional) | `mkGraph` graph.go:77 | model |
| `styleClasses`, `styleType`, `boxBorderPadding`, `graphDirection`, `paddingX/Y` | `setStyleClasses` graph.go:118, `Draw` draw.go:256-258 | settings |
| `useAscii` | `Draw` draw.go:258 | settings |
| `subgraphs` tree (node pointers) | `setSubgraphs` graph.go:134 | model |
| `grid`, `node.gridCoord` | `reserveSpotInGrid` mapping_node.go:90 from `createMapping` graph.go:185-307 | layout |
| `columnWidth`, `rowHeight` | `setColumnWidth` mapping_node.go:33, `layoutFanouts` fanout.go:9, `increaseGridSizeForPath` mapping_node.go:79, `determineLabelLine` mapping_edge.go:203, `ensureLabelLineClear` mapping_edge.go:325 | layout |
| `edgeCounts`, `edge.path`, `startDir`, `endDir` | `determinePath` mapping_edge.go:46, `layoutFanouts` | layout |
| `edge.labelLine`, `edge.fanout` | `determineLabelLine`, `layoutFanouts` | layout |
| `offsetX`, `offsetY` | `layoutFanouts` fanout.go:37, `offsetDrawingForSubgraphs` graph.go:557 | layout |
| `node.drawingCoord`, `node.drawing` | graph.go:327-329 (`setCoord`, `setDrawing` → `drawBox`) | layout **and** drawing |
| `subgraph.minX..maxY` | `calculateSubgraphBoundingBox` graph.go:497, `ensureSubgraphSpacing` graph.go:444, offset | layout |
| `drawing` | `setDrawingSizeToGridConstraints` draw.go:477, then `draw` graph.go:601 | drawing |

### Where layout and drawing are interleaved

- **Boxes are drawn during layout.** `createMapping` renders every node box,
  label text and colour escapes included, at graph.go:329 (`drawBox`,
  draw.go:270). Subgraph bounding boxes are then measured from those drawings
  (graph.go:520-529), not from grid sizes.
- **Label placement uses drawing coordinates.** `determineLabelLine` checks
  candidates with `labelBoundsAvailable` (mapping_edge.go:239), which converts
  grid lines to drawing coordinates, computes arrowhead positions and node
  border rows. It then widens columns, which moves everything already
  converted.
- **The canvas is sized twice.** First from column and row sums
  (draw.go:477), then `draw` grows it to cover cells of routed paths that fall
  outside (graph.go:612-618), and `drawText` grows it again for labels
  (draw.go:117).
- **Grid-to-drawing conversion happens at draw time.** Paths are stored as
  merged grid vertices (`mergePath`, arrow.go:150). `drawPath` converts them
  with `edgeDrawingCoord` (fanout.go:77, which special-cases fan-out rows) and
  `drawLine` with offsets 1 and -1 (arrow.go:192). Corners, arrowheads and the
  `├┬┤┴` box-start glyphs are derived from the drawn lines, not stored.
- **Crossings and joints are not modelled.** They emerge from glyph merging
  (`mergeJunctions`, draw.go:491) in a fixed layer order (graph.go:634-651):
  dotted lines, other lines, corners, arrowheads, box starts, labels, then
  subgraph labels last (graph.go:654).
- **A space in a label layer is transparent.** `mergeDrawings` skips `" "`
  cells (draw.go:542), so an edge line shows through the spaces of a label
  drawn over it: `A -->|a long label| B` renders `-a-long-label->` with `--ascii`. This is
  the first of three defects of the classic layout reported upstream (pull
  request #113).

## 2. The target

```
Mermaid text --graph.Parse--> Properties --Properties.Model()--+
                                                               +--> Model --Layout.Place--> Placed --draw--> text
DOT text ----dot.Parse-----------------------------------------+
```

### Where the types live: a new package `pkg/graphmodel`

`graphmodel` holds `Model`, `Placed`, `Options`, `Diagnostic` and the
`Layout` interface, and imports only the standard library.

| Package | Imports | Why |
|---|---|---|
| `pkg/graphmodel` | stdlib | the shared vocabulary |
| `pkg/graph` | `graphmodel` | `Properties.Model()` and the `Classic` layout |
| `pkg/gridlayout`, `pkg/gridlayout/verify` | `graphmodel` | the new engine and the checker never see the Mermaid parser |
| `pkg/dot` | `graphmodel` | the DOT front end |
| `pkg/render` | all of the above | parses, picks the layout, draws |

Putting the types in `pkg/graph` would also be free of cycles, but then the
DOT parser, the engine and the checker would all import upstream's parser and
classic layout (with `logrus`, `gookit/color`, `orderedmap`) just to name a
node. It would also put fork-only code into upstream's package and make every
upstream change to `pkg/graph` touch packages that only want the types.

### `Model`

```go
type Model struct {
	Direction Direction                    // TB, BT, LR, RL: as written, not collapsed
	Nodes     []Node
	Edges     []Edge
	Groups    []Group
	Classes   map[string]map[string]string // classDef name -> style properties; lookup only, never iterated
}

type Node struct {
	ID       string
	Label    []string // display lines (after <br> and \n splitting)
	Class    string   // classDef name or ""
	Line     int      // 1-based source line of the first mention
	Fallback bool     // created from a line taken whole as a node (parse.go:684-686)
}

type Edge struct {
	From, To int    // indexes into Nodes
	Label    string // source text; line splitting is the layout's job
	Stroke   Stroke // Solid, Dotted, Thick
	Head     Head   // at To: HeadNone, HeadArrow, HeadCircle, HeadCross
	Tail     Head   // at From: HeadNone unless the edge is bidirectional, then as Head
	Line     int
}

type Group struct {
	ID      string // may be ""
	Label   []string
	Members []int  // every node declared inside, nested groups included, in node order
	Parent  int    // index into Groups, -1 at top level; a parent precedes its children
	Line    int
}
```

Notes on the choices:

- **Order is part of the model.** `Nodes` are in `data` key order, which is
  first appearance with statements in source order, each edge statement
  expanded into edges (tails outer, heads inner, chains left to right), and
  each edge contributing `From` before `To`. `A & B --> C` gives `A, C, B`.
  `Edges` are in creation order, which the parser does not keep today
  (`data` groups edges by source node, so `A-->B; C-->D; A-->E` comes out as
  `A->B, A->E, C->D`); the seam adds a sequence number (move 2). The DOT
  parser must follow the same rule, otherwise §8's "byte-identical from
  Mermaid and from DOT" cannot hold.
- **Node labels are lines; edge labels are text.** The parser has already
  split node labels (`newGraphLabel`, label.go:19), but keeps edge labels raw.
  Classic measures and draws them raw (`len(e.text)`, mapping_edge.go:138),
  `<br>` included. `Model` keeps what each needs, so the round trip in move 3
  is exact.
- **Membership is the parser's decision.** A node joins every open
  `subgraph` only on its first mention (parse.go:694-716). A node mentioned
  before a `subgraph` and referenced inside it stays outside. `Model`
  carries this as is.
- **`Fallback`** marks nodes made from a line that is not an edge
  statement and was taken whole as one node. That covers a lone node
  declaration (`A`, `A[label]:::cls`), which is valid, and lines the parser
  did not understand: `class A foo`, `style B fill:#f00` and
  `linkStyle 0 ...` each become a node named after the whole line today.
  The easy layout tells them apart by `ID`: it ignores
  `class`/`style`/`linkStyle` lines with an `info`, accepts a plain node
  id, and reports anything else as a `syntax` error (DESIGN.md §8).
  Classic ignores the mark. The mark is set only where the node is created,
  so a later `A[new label]` line does not set it on an existing `A`.
- **Added later, not in the seam:** `Edge.Constraint`, `Edge.Hidden`,
  `Node.Shape`, `Model.Caption`, and `Model.Hints` with its types
  (DESIGN.md §6.1, §9.2). Each arrives with the step that first fills it.
- **Not in `Model`:** padding, border padding, charset, colour output
  (`styleType`) and the coordinate overlay are `Options`. The
  `paddingX = N` lines that `Parse` reads from the source stay a
  `Properties` feature for upstream's tests; `Apply` overrides them on every
  path through `pkg/render`.

### `Options`, `Diagnostic`, `Layout`

```go
type Options struct {
	PaddingX, PaddingY int    // -x, -y
	BorderPadding      int    // -p
	ASCII              bool   // -a
	StyleType          string // "cli" or "html": how classDef colours are emitted
	MaxWidth           int    // 0: no limit
	ShowCoords         bool   // classic only
}

type Diagnostic struct {
	Severity Severity // Info, Warning, Error
	Code     string   // stable codes, docs/gridlayout/DIAGNOSTICS.md
	Subject  Subject  // Node, Edge ("From->To"), Group and Line; empty fields do not apply
	Message  string
	Fixes    []string
}

type Layout interface {
	Place(Model, Options) (Placed, []Diagnostic)
}
```

There is no direction override in `Options`. `diagram.Config.GraphDirection`
exists but `Apply` never copies it, so graphs always take their direction from
the source. §5.4(d), switching LR to TD to fit a width, is internal to the
easy layout.

### `Placed`

```go
type Placed struct {
	Width, Height int
	Nodes  []NodeBox   // index-aligned with Model.Nodes: a Rect in character cells
	Edges  []EdgeCells // index-aligned with Model.Edges: ordered cells with kinds, label cells
	Groups []GroupBox  // index-aligned with Model.Groups: a Rect and the label position
	Text   string      // set by a layout that draws itself (classic); empty otherwise
}
```

The cell kinds (segment, corner, crossing, joint, arrowhead) and how a cell
records which sides it connects are defined in `DESIGN.md` §2.4; the seam
adds those types to `graphmodel` as they are written there, so that
`Placed` is complete from the start.

## 3. Decision: classic keeps its own drawing

Classic's drawing cannot consume `Placed` without a rewrite, so §5.1's
fallback applies: **classic keeps drawing as it does now, and easy gets its
own drawing from `Placed`.** Classic returns its text in `Placed.Text`.

Why a rewrite would be needed:

1. Classic has no notion of a crossing or a joint. Which glyph ends up in a
   shared cell depends on `mergeJunctions` and on the layer order of
   graph.go:634-651. To express that as cell kinds, `Placed` would have to be
   produced by replaying the merge, which is the drawing itself.
2. Overwrite semantics carry meaning: labels overwrite lines except at their
   spaces (draw.go:542); arrowheads overwrite corners; box-start glyphs
   overwrite box borders unless the stroke is thick or the output is ASCII
   (arrow.go:211-220); dotted lines go under solid ones (graph.go:637-647).
   A drawer from `Placed` would have to reproduce every one of these to keep
   145 golden files byte-identical.
3. Boxes are drawn during layout and their drawings feed the layout
   (subgraph bounds). Splitting that is a change inside `createMapping`,
   which is the function upstream changes most.

What classic's `Placed` contains after the seam: `Width`, `Height`, `Text`,
every node box (`node.drawingCoord` after offsets, size from `node.drawing`),
and every group rectangle (`subgraph.minX..maxY` after offsets; zero for a
group classic does not draw). `Edges` is nil, and the label positions
(`NodeBox.Lines`, `GroupBox.Label`) are empty. With `--coords`, `Text`,
`Width` and `Height` include the overlay and the boxes do not. If the comparison report (§6) later wants bends and crossings for
classic too, an extractor can fill edge cells by calling the same
`drawPath`, `edgeDrawingCoord` and `labelBounds` functions read-only. It
would mark shared cells as crossing or joint by overlap, an approximation of
what the glyph merge did.

Easy never goes through classic's drawing code: `pkg/gridlayout` draws from
`Placed` with its own character sets, which can take the glyph tables from
classic by copying them (`junctionChars`, `mergeJunctions` map, the arrowhead
and stroke glyphs in arrow.go and draw.go).

## 4. The moves

Each move is one small change that keeps every golden test byte-identical.
The guards are listed per move; the full check after every move is in §6.
To keep upstream merges cheap, nothing in `pkg/graph` is moved between files.
Existing files change only where a move says so, and new code goes into new
files.

1. **Add `pkg/graphmodel`** with the types of §2 and no logic.
   Guard: `go build ./...`, `go vet ./...`. `go test ./...` gains one line,
   `? .../pkg/graphmodel [no test files]`.

2. **Record what the parser loses** (parse.go, additive only):
   - `graphLineStarts` (in the new `model.go`) returns the physical line
     each logical line of `splitGraphLines` starts on, by walking the
     logical lines and the separators between them. *Changed from the plan:*
     the plan made `splitGraphLines` a wrapper of a numbered copy, which
     would have rewritten an upstream function; this leaves it untouched.
   - `Parse` keeps a line number beside each line through the `---` cut and
     comment removal. Padding directives and the header are only ever
     dropped from the front, so one re-slice before the statement loop
     realigns the numbers. The loop stores the current line in `Properties`
     before parsing a statement, so the recursive handlers need no new
     parameter.
   - `textEdge` gains `line` and `seq`; `seq` comes from a counter in
     `Properties` incremented in `setArrowWithStyle`, the one place edges
     are made. The positional literal at parse.go:267 becomes keyed.
   - `graphNodeSpec` gains `line` and `fallback`. After each statement,
     every node that was not in `data` before it gets the statement's line
     (`setNewNodeLines`, reusing the `existingNodes` set the loop already
     builds for subgraph membership); `fallback` is set when the node is
     created at parse.go:685-686 (`markFallback`).
   - `textSubgraph` gains `line`.
   - `Properties` gains `direction` with the token as written (`TD`, `TB`,
     `BT`, `LR`, `RL`, or empty). `graphDirection` is unchanged.

   No layout code reads the new fields. Guard: `parse_test.go` (reads
   `data`, `nodeSpecs`, `subgraphs`, `graphDirection` directly and compares
   `child.name`; no test builds these structs by position or compares them
   whole), all graph golden tests.

3. **`Properties.Model()`** in a new file `pkg/graph/model.go`, and its
   inverse `fromModel(Model) *Properties` (unexported) beside it. `fromModel`
   rebuilds `data` by inserting nodes in `Model.Nodes` order and, for each,
   its outgoing edges in `Model.Edges` order. That restores the grouping
   classic iterates (`mkGraph`, graph.go:85-113) exactly, since a stable
   regrouping by source preserves each source's own order. Labels are rebuilt
   from lines and width with `runewidth.StringWidth`, as `newGraphLabel`
   does, without re-normalising. `textSubgraph.name` is only logged, so it is
   rebuilt from the label.
   Guard: a new test, `TestModelRoundTrip`, renders every file under
   `pkg/graph/testdata/{ascii,extended-chars,multibyte}` both as
   `Draw(p)` and as `Draw(fromModel(p.Model()))` with the file's padding and
   both charsets, and requires equal bytes. It also requires
   `fromModel(m).Model()` to equal `m`. `TestModelFromMermaid` and
   `TestModelNodeOrderFollowsEdgeExpansion` pin lines, order, kinds,
   groups and `Fallback` on hand-written sources.

4. **The `Classic` layout** in a new file `pkg/graph/classic.go`:
   `Classic.Place` runs `fromModel`, applies `Options`, builds and maps the
   graph, draws, and fills `Placed` as in §3. To share the body of `Draw`
   rather than copy it, `Draw` (draw.go:253-268) is split into
   `newMappedGraph(p) *graph` (lines 254-260) and `drawWithOverlay` (the
   rest), both in `classic.go`; `Draw` keeps its signature and is two lines.
   This is the one edit to existing layout code.
   Index alignment: `g.nodes` is not in `Model.Nodes` order (`mkGraph` adds
   children as it meets them: `A-->B; C-->D; A-->E` gives `g.nodes = A B E C D`
   while `data` keys are `A B C D E`), so `Placed.Nodes` is filled by name.
   Guard: `TestModelRoundTrip` extended to compare `Classic.Place(...).Text`
   with `Draw(p)`, and to check that every box lies on the canvas and every
   group rectangle contains its members' boxes.

5. **Route `pkg/render` through the interface.** `GraphDiagram` builds the
   `Model` in `Parse` and keeps only the `Model`: the padding directives
   that `Properties` reads from the source were overridden by `Apply` on
   every render anyway. `Render` maps `diagram.Config` to `Options` and
   calls the layout `config.Layout` names, `Classic{}` for now. The
   `--max-width` retry stays in the adapter around `Place` (same rule:
   compact padding 1/1, same `WidthStatus`). `diagram.Config` gains
   `Layout string` (`""` or `"classic"` accepted; `Validate` rejects anything
   else until the easy layout exists).
   Guard: `pkg/render` tests (`TestGraphMaxWidthGolden` checks output bytes
   and `WidthStatus`), `pkg/diagram` config tests, CLI snapshot (§6).

The CLI flag `--layout` and the env variable `MERMAID_ASCII_LAYOUT` are not
part of the seam: they arrive with the first commit in which `easy` draws
something, so the seam adds no user-visible option that does nothing.

## 5. Layout selection and `--max-width` after the seam

- `cmd/root.go` sets `config.Layout` from `--layout`, defaulting to
  `MERMAID_ASCII_LAYOUT` and then to `classic` (added later, see above).
  Once the comparison with Graph::Easy was accepted, the last default became `easy`; the library's
  `diagram.DefaultConfig` still means `classic`, so upstream's tests are
  unchanged.
- `pkg/render` is where `--from mermaid|dot|auto` (§5.2a) will hook in, before
  `DiagramFactory`. Today `DiagramFactory` sends anything unrecognised to the
  graph parser, and a DOT `graph G {` would reach it as a Mermaid `graph` line
  and fail on "unexpected tokens".
- `--max-width`: for classic, the existing retry in the render adapter, now
  around `Classic.Place`. For easy, `Options.MaxWidth` goes into
  `gridlayout.Place`, which runs the §5.4 ladder itself (smaller spacing,
  wrapping labels and switching direction all need the model) and reports
  each step as an `info` diagnostic. The adapter maps the result to
  `WidthStatus` so the CLI messages stay one code path.
- Diagnostics leave the adapter through an optional interface, like
  `WidthStatus` does today (render.go:55). Line numbers are relative to
  the text after `StripFrontmatter` (render.go:34), so the adapter adds the
  number of stripped lines before reporting.

## 6. The promise

After the seam, for the default (classic) layout:

1. Every test in `docs/gridlayout/baseline-tests.txt` exists and passes. With
   the jq command in `BASELINE.md`, the diff against the baseline shows only
   added lines (`TestModelRoundTrip` and its subtests, and the other new
   tests of §4).
2. `go test ./...` prints the same lines as the baseline, plus one line for
   the new `pkg/graphmodel` package. A literally unchanged output is
   impossible once a package is added; this is the closest equivalent.
3. CLI output is byte-identical. Before move 1, build the baseline binary and
   render the mermaid half of every file under `pkg/graph/testdata/` with each
   of: no flags, `--ascii`, `-x 1 -y 1`, `-p 2`, `--coords`, and
   `--max-width 40` (with and without `--ascii`), keeping stdout, stderr and
   the exit code. Repeat after every move and diff. The script lives in the
   scratchpad, not in the repository.
4. `go vet ./...` and `gofmt -l .` stay clean.

### Result (step 3)

The moves went into one commit, one per step of the work,
so the guards ran on the finished seam rather than after each move.

1. Test list: 0 results removed, 155 added, all `pass` (892 → 1047): 149
   from `TestModelRoundTrip` (one per golden file, three per directory, one
   top level), `TestModelFromMermaid`,
   `TestModelNodeOrderFollowsEdgeExpansion`, `TestModelDirections`,
   `TestGraphLineStarts`, `TestConfigLayoutValidation`,
   `TestGraphLayoutSelection`.
2. `go test ./...` prints the baseline lines plus
   `? .../pkg/graphmodel [no test files]`.
3. CLI: 145 files × 9 flag sets (no flags, `--ascii`, `-x 1 -y 1`,
   `-x 2 -y 1 --ascii`, `-p 2`, `-p 0`, `--coords`, `--max-width 40`,
   `--max-width 40 --ascii`), each run under `timeout 10`. The baseline
   binary was built from `git archive` of the commit before the seam. The
   two snapshots are byte-identical (1305 runs, 596,667 bytes). 1278 runs
   exit 0. The other 27 are `--coords` runs that never finish, before the
   seam as after (§7), so for those only the timeout is compared.
4. `go vet ./...` and `gofmt -l .` are clean.

## 7. Awkward spots in upstream's structure

- **Moving code and merging upstream pull against each other.** §5.1 asks to
  move code, while §3 wants upstream changes to keep merging. Moving
  functions between files guarantees a conflict with every upstream fix to
  them, so the seam adds files and edits existing ones in two places only:
  `parse.go` (move 2) and `Draw` (move 4).
- **Tests reach into the parser's internals.** `parse_test.go` reads
  `Properties.data`, `nodeSpecs`, `subgraphs` and `graphDirection`;
  `graph_test.go:24-27` sets `paddingX`, `paddingY` and `useAscii` directly.
  So `Properties` has to stay, and `Model` is derived from it rather than
  replacing it.
- **Settings live inside the parsed graph.** `Properties` mixes the graph
  with padding, charset and colour mode, and `Parse` reads padding from the
  diagram text. `diagram.Config.GraphDirection` is set by the CLI but never
  reaches the graph.
- **The direction is collapsed at parse time** (RL to LR, BT to TD), so the
  token as written has to be kept separately for the easy layout.
- **Unknown lines become nodes** (parse.go:679-686), so `class`, `style` and
  `linkStyle` lines are drawn as boxes. This is the third upstream defect in
  §7; the seam only marks such nodes (`Fallback`) and leaves the parser's
  behaviour alone.
- **Order is implicit.** Node order is `data` key order, edge order is
  grouped by source, and `g.nodes` differs from both. None of this is
  documented upstream, and the DOT front end has to reproduce the first two
  exactly.
- **Routing failures are neither reported nor safe.** `determinePath` prints
  to stdout with `fmt.Printf` when A* fails (mapping_edge.go:75, :91), which
  corrupts the drawing on stdout. When the preferred path fails it assigns
  `alternativePath` while it is still nil (mapping_edge.go:77-80). An edge
  with an empty path makes `drawArrow` return nil layers (arrow.go:109-111),
  which `mergeDrawings` would dereference (draw.go:519-520). Classic's
  `Place` cannot turn this into an `edge-unroutable` diagnostic without
  changing behaviour, so the seam leaves it.
- **Edge labels are measured in bytes**, not display columns (`len(e.text)`,
  mapping_edge.go:138 and :364, arrow.go:413 and :488), while node labels use
  `go-runewidth`. Classic misplaces Cyrillic edge labels; the easy layout
  must not inherit this.
- **`node.drawn` is never set**, so the check at graph.go:607 is dead.
- **`--coords` never finishes on 27 of the 145 graph fixtures** (20 of the
  21 subgraph fixtures, `cjk_matrix` and `cjk_td` in both charsets,
  `graph_tb_direction`, the two wide TB fan-out label fixtures). The overlay
  loops in `debugCoordWrapper` (draw.go:654 and :662) advance by `columnWidth[x]` and `rowHeight[y]`,
  which are 0 past the last grid column or row. When the drawing is wider
  or taller than the grid's sum, which subgraph offsets and canvas growth
  make it, the loop condition stays true forever. This is a candidate for a
  fourth upstream fix; the seam leaves it as it is.
