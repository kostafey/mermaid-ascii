<!-- SPDX-License-Identifier: GPL-2.0-or-later -->

# The `easy` layout: Go design

Status: reviewed; the user accepted every proposal of §13 on 2026-12-11. [ALGORITHM.md](ALGORITHM.md)
describes what Graph::Easy does; this document says what the Go code does,
where it keeps Graph::Easy's behaviour and where it departs from it.
[SEAM.md](SEAM.md) defines how the existing code is split to make room;
the types it introduces (`pkg/graphmodel`) are used here as they are.
Section 13 lists the decisions taken at review.

## 1. Packages

```
pkg/graphmodel        Model, Placed, Options, Diagnostic, Layout (SEAM.md §2)
pkg/graph             Mermaid parser, Properties.Model(), Classic layout (upstream + seam)
pkg/dot               DOT subset parser → Model                          (new)
pkg/grapheasy         Graph::Easy's own notation → Model                 (new, §9.4)
pkg/gridlayout        the easy engine: Place(Model, Options) → Placed     (new)
pkg/gridlayout/verify property checker over Model + Placed + text        (new)
pkg/render            picks syntax and layout, draws, maps diagnostics
cmd                   --layout, --from, --diagnostics, --partial, --timeout, --verify
```

`pkg/gridlayout` imports only `graphmodel`, the standard library and
`go-runewidth` (already a dependency). No new module is added anywhere.

Inside `pkg/gridlayout`, one file per phase of ALGORITHM.md:

| File | Phase | ALGORITHM.md |
|---|---|---|
| `engine.go` | `Place`, options, the width ladder (§7) | — |
| `prepare.go` | node sizes in cells | §1 |
| `rank.go` | ranks | §2 |
| `chain.go` | chains | §3 |
| `queue.go` | the action queue | §4 |
| `run.go` | running it, undo log, backtracking | §5 |
| `place.go` | node placement, hints | §6 |
| `route.go`, `astar.go`, `heap.go` | shortcuts, self-loops, A* | §7 |
| `straighten.go` | straightening | §8 |
| `label.go` | edge label cells | new |
| `group.go` | group blocks | replaces §10 |
| `size.go` | grid cells to character cells → `Placed` | §11.1 |
| `compact.go` | squeezing `Placed` | new (§3.10) |
| `draw.go` | `Placed` → text | §11.2 |

Licence (NOTICE): every file added from the licence commit on starts with
`// SPDX-License-Identifier: GPL-2.0-or-later`; the seam's files keep
`MIT`. A file translated from Graph::Easy says in its first comment which
Perl modules and subs it comes from, e.g. `// Translated from Graph::Easy
0.76, Layout/Scout.pm: _astar, _astar_distance.` Changes to upstream's
files stay MIT, and no ported code goes into them.

## 2. Data model

### 2.1 Rules

- **Records by index, no pointers between them.** Nodes, edges, groups and
  chains are slices; a reference is an `int` index (`-1` for none).
  Index order is `Model` order (SEAM.md §2: first appearance after edge
  expansion), the one total order every tie is broken by.
- **Maps are for lookup only.** No `range` over a map decides anything. A
  test type-checks `pkg/gridlayout` with `go/types` (standard library) and
  fails on any `range` whose operand is a map, so this cannot regress.
- **Every sort is total.** Comparators end with an index, and `sort.Slice`
  is never given a comparator with ties (`slices.SortStableFunc` where the
  input order is itself the tie-break).
- **The heap is FIFO on ties** by an insertion counter in its key, so its
  order is explicit rather than an accident of the implementation.

### 2.2 The cell grid

```go
type Coord struct{ X, Y int }          // grid cell; may be negative while laying out

type Grid struct {
    at map[Coord]Occupant              // lookup only
}

type Occupant struct {
    Node  int        // node index, or -1
    Edges [2]EdgeRef // up to two edge pieces: one, or two at a crossing/joint
    Group int        // group whose border runs here, or -1 (§5)
}

type EdgeRef struct {
    Edge  int        // edge index, or -1
    Piece int        // index into that edge's Path
}
```

A node occupies all `cx × cy` cells of its block (Graph::Easy's filler
cells become plain references to the same node). Ordered iteration, when a
phase needs one, goes through a row-major sorted slice of the occupied
coordinates (ALGORITHM.md §12, item 12).

### 2.3 Node, edge, chain records

```go
type node struct {
    cx, cy     int     // size in cells (§3.1)
    pos        Coord   // top-left, valid if placed
    placed     bool
    rank       int     // §3.2
    chain      int     // chain index
    next       int     // next node in its chain, -1
    try        int     // candidates to skip on re-placement (§3.6)
    placedStep int     // undo-log position of its placement
    group      int     // innermost group, -1
}

type edge struct {
    from, to   int
    path       []Piece // in order from source to target
    labelPiece int     // index into path, -1 (§3.8)
    routed     bool
    hidden     bool    // DOT style=invis: takes part in placement, not routed
}

type Piece struct {
    At    Coord
    Sides Sides   // which neighbours the line continues to: N|E|S|W
    Start Sides   // side facing the source node, if this is the first piece
    End   Sides   // side facing the target node (arrowhead), if last
    Label bool
}

type Sides uint8 // bit set: N=1, E=2, S=4, W=8
```

`Sides` replaces Graph::Easy's numbered cell types (ALGORITHM.md §7.1):
`E|W` is `HOR`, `N|S` is `VER`, two adjacent bits a corner, three bits a
joint or a loop piece. A crossing is a grid cell whose `Occupant` holds two
pieces with `E|W` and `N|S`. A self-loop is a single piece whose `Sides`
point back into the node on two sides (Graph::Easy's `LOOP_*`).

### 2.4 `Placed`, in character cells

`Placed` (SEAM.md §2) is filled by `size.go` and is the only input of the
drawing and the checker:

```go
type Rect struct{ X, Y, W, H int }      // characters, border included

type NodeBox struct {
    Rect  Rect
    Lines []TextAt                      // label lines with their positions
}

type EdgeCells struct {
    Cells []EdgeCell                    // every character of the line, source to target
    Label []TextAt                      // label lines, on the edge's own cells (§3.8)
}

type EdgeCell struct {
    X, Y  int
    Kind  CellKind                      // Segment, Corner, Crossing, Joint, Arrowhead, UnderLabel
    Sides Sides                         // directions the line continues; for an arrowhead, the side it points to
}

type GroupBox struct {
    Rect  Rect
    Label TextAt                        // on the top border, a blank either side
}

type TextAt struct{ X, Y int; Text string }   // X, Y of the first column; width by go-runewidth
```

A character position appears in at most one `EdgeCell` per edge; two edges
share a position only as a `Crossing` (perpendicular straight segments) or
a `Joint`. A `Segment` with one side is the end of a line on a box border;
an `UnderLabel` cell is a straight position covered by the edge's own label
text (a label inside a vertical line, §3.8). These are the facts the
checker (`pkg/gridlayout/verify`) verifies.

## 3. The engine, phase by phase

`Place(m Model, o Options) (Placed, []Diagnostic)` converts `Model` into
records, runs §3.1–§3.10, and on success the width ladder (§7). Each phase
is a function over the records; none reads source text.

### 3.1 Node sizes in cells

As Graph::Easy `_grow` (ALGORITHM.md §1): a node with four or more edge
ends grows to a multi-cell block, so that every edge gets its own port.
Without this a node with a fan-out of four or more cannot be routed, and
fan-out is a shape this layout is for. The `rows`/`columns` attributes
are not ported (neither syntax has them). **Decided (§13 Q1):**
multi-cell nodes set by the user are out of scope; the automatic growth
stays and only the user-set sizes are dropped. A node with edges routed late, across
a group frame (§5), keeps one free port beyond its ends.

**A fan, top to bottom (not in Graph::Easy).** Graph::Easy grows a block
across the flow and along it in turn, until all four sides together have
a port for each edge; the side the flow leaves by gets two or three, and
the other children go beside the node and above it, against the flow:
`r -> {a b c d e f g}` came out as a star with `g` above `r`. When the
flow is south or north, a node with four edges out or more first grows
across the flow until that side has a port for each, then as before;
the children then come out in a row below it (`cases/packages`,
`9_flow_south`), and on the random graphs fewer edges stay unrouted (55
of 17123, 66 before). Graph::Easy draws `9_flow_south` as such a row
only because the file sets `edge { start: south; }`, which this layout
ignores; the rule gives the row without it. East or west the same rule made tall boxes with
empty rows, a row of a grown node taking three lines at least
(`4_nodes_6_edges` 23 rows high, half of the box empty; `7_star` 28×33
instead of 45×21), so there the growth stays Graph::Easy's; so it does
for edges in, which widened a fan-in node and pushed its sources under
it (`fan-in-diamond`).

### 3.2 Ranks

`_assign_ranks` with the orders of ALGORITHM.md §12. Graph::Easy's heap
quirk (ALGORITHM.md §2, D1) makes ranks depth-first. Ranks only order
chains and predecessors (and nothing visible depends on their exact value)
unless hints are given. **Decided (§13 Q2):** rank by longest path from
the sources, which `@same-rank` and `rank=min|max` need anyway (§6),
instead of keeping the quirk. Edges with `constraint=false` do not count
as predecessor links here.

### 3.3 Chains

`_find_chains`, `_follow_chain`, `merge` as described, with name tie-breaks
replaced by index (ALGORITHM.md §12, items 7–9). Graph::Easy's chain
merging has a stale `len` on partially absorbed chains (ALGORITHM.md §3);
the Go chain recounts. `constraint=false` edges are not followed.

### 3.4 The action queue

As ALGORITHM.md §4, with the two hash-ordered sorts made total (§12,
items 1–2). Actions are values in a slice:

```go
type action struct {
    kind   actionKind // place, chain, trace
    node   int
    parent int        // chain parent, -1
    edge   int        // orienting edge for place/chain; the edge for trace
}
```

There is no `SPLICE`: groups are handled during placement (§5).

### 3.5 Running the queue: undo log and backtracking

Every change to the grid goes through an undo log: place a node, add an
edge's pieces, turn a cell into a crossing. Each entry can be reverted.

```
for each action in the queue:
    place/chain: place the node (never fails, §3.6)
    trace:       place unplaced ends, then route (§3.7)
                 on failure → backtrack(edge)
backtrack(e):
    snapshot := current state
    for n in ends of e that were placed by an earlier place/chain action,
            most recently placed first:
        while n has untried candidates and the budget is not spent:
            revert the log to just before n was placed
            n.try++
            requeue n's action, then the actions undone, in their order
            replay up to and including e's trace
            if e routed and no edge that routed before fails now: return ok
    restore snapshot; report edge-unroutable for e; leave e unrouted; continue
```

- **Budget:** at most `len(candidates(n))` tries per node and `4 × nodes`
  re-placements in all. Both are counts, so the result does not depend on
  timing; `--timeout` (§8) is a separate safety net.
- **Never drop silently:** an edge that stays unrouted is an `error`
  diagnostic; the queue goes on so that everything else is placed, and the
  CLI exits 4.
- Graph::Easy has no working backtracking (ALGORITHM.md §5); this is new,
  and it is where `try` and the candidate order of §3.6 start to matter.

### 3.6 Node placement

`_find_node_place` as ALGORITHM.md §6, with D2–D4 fixed, and with these
additions:

- **Candidates are a list** built once per call: user-rank/hint positions,
  chained positions, `(0,0)`, near predecessors and successors, then the
  fallback column walk. `try` skips that many *positions* (D2).
- **The fallback walk** goes down the column of the first predecessor,
  or without one down column 0, as in Graph::Easy, whatever the flow.
  Top to bottom that is along the flow, and the chains of several
  sources of one graph came out one under the other (`a -> x -> m`,
  `b -> y -> m` as a, x, b, y, m in one column), which reads as one
  chain. So a node without a predecessor that edges join to a node
  already placed goes across the flow on the first rank: along row 0
  when the flow is south or north, down column 0 (as before) when it is
  east or west. A part of the graph joined to nothing placed still goes
  down column 0, under the others, as in Graph::Easy.
- **Hints** (§6) filter and order the list; the fallback walk respects the
  rank coordinate of a node with a same-rank hint.
- **Group blocks** (§5): a node outside a group cannot be placed inside the
  group's reserved rectangle, and a member cannot be placed outside it.
- `_clear_tries` (no node in the 8-neighbourhood) is kept: it guarantees
  the free channel between nodes that edges and labels run in.

### 3.7 Edge routing

As ALGORITHM.md §7: self-loop table, the straight and one-bend shortcuts,
then A*. Kept: the cost model (step 1, bend +6, crossing +30), the
heuristic (Manhattan +1 for a bend), the neighbour order (right, down,
left, up), crossing only straight through a plain straight piece, the
search box of the occupied area plus one cell, straightening (§8 of
ALGORITHM.md, rewritten on an explicit step list, D8–D9). With the
cheapest-path A* below, straightening finds nothing on an A* path (the
straightened path would have been cheaper); it is kept for fidelity and
as a guard. The shortcuts and the self-loop table use only free cells
outside the reserved ports.

Changed: D6, D7 (cost bookkeeping) and D11 (an exhausted search is a
failure, not an empty success). **D5, decided (§13 Q3):** proper A*
relaxation; it finds cheaper paths but departs further from Graph::Easy's
choices. Since the cost of a step depends on the direction the path came
in, a search state is a cell *and* that direction, and a cheaper way to a
state replaces the known one even after it was expanded; the heuristic is
admissible but not consistent, so this is what makes the result the
cheapest path (a test compares it with Dijkstra on random grids). Also
changed: turning into the target costs a bend, so a path arriving straight
wins a tie; a crossing is entered and left straight (Graph::Easy only
restricts the exit), and never lies on a start or stop cell, which carry
the edge's ends.

**Ports in reserve (new).** When a placed node has no more free cells
beside it than edge ends still to be routed, those cells are closed to
other edges. Graph::Easy routes past such a node and later finds no free
cell beside it, the commonest way it loses an edge (§11.3 of
ALGORITHM.md). On 200 random graphs this and backtracking (§3.5) together
cut the edges left unrouted from 163 to 63 of 2344, most of the rest a
second self-loop at a node, which the self-loop table removes.

**A toll on ports (new).** A* charges 12, two bends, for entering a free
cell beside a node that still waits for edges of its own, so that a line
passing by takes such a cell only when going round costs more. The reserve
above closes a node's cells only once there are no more of them than
edges waiting; until then a line passing by took them, and one going round
a corner took two at once. On the 1000 random graphs of `TestRandom` the
toll cuts the edges left unrouted from 120 to 72 of 17123, and in the
corpus it routes the edge `F -> C` of `dense-self-loops`.

**Joints.** Graph::Easy makes joints only for edges sharing a numbered port
(ALGORITHM.md §7.6), which neither Mermaid nor our DOT subset can express.
The engine therefore makes no joints in v1; `Placed` and the drawing keep
the `Joint` kind so that automatic bundling (several edges from one node
side sharing a trunk, as classic does with fan-outs) can come later without
a format change (§13 Q4, decided).

### 3.8 Edge labels

A label gets cells of its own on its edge's path, and the sizing step
(§3.9) makes that grid cell big enough, the way Graph::Easy sizes its
label cells (ALGORITHM.md §11.1). Where the text goes inside the cell
(§13 Q10, decided):

- on a **horizontal** piece, above the line, as Graph::Easy does: the line
  stays whole and multi-line labels stack upward; the row grows by the
  number of lines;
- on a **vertical** piece, in the line itself, as classic does
  (`│` / `yes` / `│`): the column grows only to the label's width and a
  blank either side, instead of twice the label beside a centred line,
  which in a top-down graph would widen every box in that column
  (ALGORITHM.md §11.1). The blanks keep the label off a box or a line
  in the next column (`rollback│ Merge` before them) and off another
  label there (`render.pyexit 1`).

Choice of the piece:

1. candidates: pieces of the path that are straight (`E|W` or `N|S`) and
   not a crossing, the end pieces included: above a horizontal line the
   label keeps a character clear of each end, and in a vertical one it
   sits between the end's port and arrowhead, so neither is in the way
   (without the ends, the common one-bend path between two diagonal
   neighbours on the lattice would have no candidate);
2. prefer a horizontal piece (a label beside a vertical line costs a whole
   column of width), then the one nearest the middle of the path, then the
   lower index;
3. no candidate: search again with A* for a path that has one (a bit in
   the search state says whether the path has had a straight free piece);
   still none: `label-unplaced` (error, exit 4), and the edge keeps its
   first path.

A labelled self-loop goes above or below its node only: its run between
the legs is as long as the label, which goes over the run above a node and
between the legs below it. Sizes: a horizontal label piece takes the label
width + 2 and 2 × lines + 1 rows (the line on the middle row); a vertical
one the label width + 2 (a blank either side) and lines + 2 rows.

A label is never drawn over a line or another label because its cells are
reserved in the grid like any other piece, and sizing makes the cell big
enough (§3.9). The checker verifies it.

### 3.9 Sizing: grid cells to character cells

`_prepare_layout` (ALGORITHM.md §11.1) with D13 fixed and text measured by
`go-runewidth` (Cyrillic one column, CJK two, combining marks zero, as
classic does in `draw.go:textCells`):

- each occupied grid column gets the width of its widest single-cell
  occupant, each row the height of its tallest; empty columns and rows get
  zero;
- multi-cell nodes and merged runs spread their size with `_balance_sizes`,
  visited in row-major order;
- plain straight pieces take no width (horizontal) or height (vertical),
  as in Graph::Easy, so long runs collapse;
- `Options.PaddingX` and `PaddingY` set the minimum width of a horizontal
  and height of a vertical piece that ends at a node, i.e. the gap between
  two boxes. Graph::Easy's values are 5 and 3 (ALGORITHM.md §11.1); the
  CLI defaults are 5 and 5, so when `-y` is not given the easy layout uses
  3. `Options.BorderPadding` is the space left and right of a label inside
  its box (Graph::Easy: 1), with no blank rows above and below unless
  `-p` is given, then `p − 1`;
- every node in a column is stretched to the column's width and every node
  in a row to the row's height, as in Graph::Easy, so boxes line up;
- every column and row of a grown node takes 3 characters at least, so a
  line meeting the box in the middle of one misses its corners;
- the columns between two nodes in one grid row take `PaddingX` together
  at least, the rows between two nodes in one grid column `PaddingY`, so
  that boxes without an edge between them do not touch (Graph::Easy lets
  them); when nothing at all lies in the columns between two side by
  side, the first of them takes the gap (two chains side by side touched
  before, `┌───┐┌───┐`). Rows with nothing in them are left as they are:
  the parts of a graph that share no edge go one under the other, box on
  box, as in Graph::Easy;
- a self-loop is a three-sided loop against the node's border, out and
  back in two characters apart: its cell takes 5×2 above or below a node,
  3×5 beside it (the box is then 5 rows high). A label goes over the loop
  above a node, as wide as its run; below a node it goes between the
  legs, with a blank either side (`│ retry ▲`);
- lines run on the **centre** of their grid column and row, the left or
  upper of two middles (Graph::Easy: column 2 and row h−2 of the cell), so
  a vertical edge leaves a box under its middle, as in classic;
- a piece that turns and ends in a head at a node keeps one straight
  character between its middle and the head, so the line meets the head
  in line: it is 3 characters wide with the head on its left, 2 with it
  on its right, 3 high with it at the top, 2 with it at the bottom.
  Otherwise, at `-x 1` (the `--max-width` ladder's smaller spacing), the
  line would turn on the head itself, which the checker rejects;
- the result is `Placed`: boxes, every character of every line with its
  kind, label positions, group rectangles, the canvas size, with the
  drawing's top-left at (0,0).

### 3.10 Squeeze

Grid columns and rows are shared by the whole drawing, so sizing leaves
slack Graph::Easy keeps as well: a group frame takes in the width of every
column it spans, which other rows made wide (`6_nested_groups` was 36
columns, its content needs 23); a line is as long as the widest thing
beside it; the canvas may keep a blank margin. Taking out whole character
columns cannot fix the first: the columns a frame does not need are taken
by boxes in other rows. `compact.go` squeezes `Placed` instead, one axis at
a time, columns then rows, the one-dimensional compaction of VLSI layout:

- **What moves, what stretches.** Boxes, the two sides of a frame across
  the axis, the cells of each line that do not run along the axis (joined
  where they are next to each other across it), and labels keep their
  shape and move. The cells of a line along the axis and the frame lines
  along it stretch between them and are redrawn, with a crossing where the
  line it crossed has moved to. A port or arrowhead moves with its box. A
  label in its line moves with the line; one above a horizontal piece
  moves with it in rows and slides along it in columns, between the
  piece's ends or crossings.
- **Gaps.** Two hard characters next to each other in a row, or one row
  apart, keep a blank between them, and two labels of different edges on
  one row keep two, whatever lies between, so as not to read as one;
  squeezing rows, two labels less than that apart across stay on
  different rows. Two boxes or frames side by side keep
  the padding (`-x`, `-y`), or a blank when one is inside the other, also
  when they are up to the padding apart across the axis, so that what was
  beside each other diagonally does not end up too close above each other.
  Each gap is the smaller of that and what there is now, so the present
  places satisfy every one of them. The gaps hold within a cluster: the
  parts of the graph (nodes joined by edges or by a group) whose
  characters share a row (a column, squeezing rows), directly or through
  other parts. Parts in rows of their own, one under the other as
  Graph::Easy stacks the parts that share no edge, keep no gap to each
  other, since no squeeze of columns can make them meet; with one, a
  group under a longer chain stayed as wide as the chain (`8_align`).
- **Solving.** These are difference constraints; their least solution,
  found by relaxation, puts everything as near the left (top) as they
  allow. It exists, because the present places satisfy them, and it moves
  nothing right (down), so things side by side stay in their order. A
  label that may slide then goes to the middle of its room, as Graph::Easy
  centres a label in its cell.
- When a placement does not have the shape the squeeze relies on, the axis
  is left as it was; the tests require that this never happens on the
  corpora.

On the corpora this takes 12% off the drawings' area, up to 45% off those
with nested groups, and the checker passes on every one.

## 4. Drawing from `Placed`

`draw.go` renders `Placed` into a rune canvas: group frames first, then
lines, crossings, arrowheads, boxes, labels. Glyphs come from the
`Kind`, the `Sides` and the stroke:

| Stroke | Unicode | ASCII |
|---|---|---|
| solid | `─ │ ┌ ┐ └ ┘ ┼ ├ ┤ ┬ ┴` | `- | + + + + + + + + +` |
| dotted (`-.->`, DOT dashed/dotted) | `┄ ┆` | `. :` |
| thick (`==>`, DOT bold) | `━ ┃ ┏ ┓ ┗ ┛ ╋` | `= I + + + + +` |

Arrowheads: `► ◄ ▲ ▼` / `> < ^ v`; Mermaid's `--o` and `--x` heads use the
glyphs classic uses (`●`, `✕` / `o`, `x`). A crossing of a thick and a
light line is `┿` or `╂`. Dotted lines in ASCII are `.` and `:` on every
position, where classic leaves every other position of a horizontal one
blank: a blank would break the line for the checker. Group frames are
light, with the label on the top border and a blank either side of it.
The glyph tables are copied from
`pkg/graph` (`arrow.go`, `draw.go`) so both layouts look alike; no drawing
*code* is shared (SEAM.md §3).

Where an edge leaves a box, the border character becomes a junction
(`├ ┤ ┬ ┴`), as in classic; Graph::Easy leaves the border whole and keeps a
one-character gap before horizontal lines. In `Placed` this is the edge's
first cell, lying on the source box's border; the arrowhead is the last
cell, just outside the target's border.

Because every character position is decided in `Placed`, the drawing does
no merging: there is no "later layer overwrites earlier" rule to get
wrong, which is how classic's label defect arises (SEAM.md §1).

## 5. Groups (`subgraph`)

Graph::Easy adds groups after placement and gets irregular outlines that
can contain other nodes (ALGORITHM.md §10, D14). Here a group is a
rectangle containing exactly its members, so groups take part in
placement:

1. **Inside out.** Each group, innermost first, is laid out on its own with
   the same engine: its member nodes, its nested groups as blocks, and the
   edges whose both ends are inside. Graph::Easy's `_layout` has exactly
   this step as a commented-out TODO (`Layout.pm:563`–`:580`).
2. The result is a **block**: the occupied rectangle plus a one-cell ring
   for the border and a row for the label. In the parent layout the block
   is placed like a multi-cell node (it has `cx × cy` cells), with its
   members at fixed offsets inside.
3. **Edges crossing the border** (one end inside, one outside) are routed
   in the parent, where the block's free inner cells are passable for them
   only; edges between two outside nodes treat the whole rectangle as an
   obstacle. A crossing of the border line is a normal cell of the edge.
4. Members of a group with no edges inside are laid out in a row along the
   cross axis, in index order (the shape upstream already draws for
   edge-less declared members).

As built in step 7:

- A block is the box around its content, a ring of two free cells, and
  the frame on the outer ring. Frame cells are two characters across or
  high (the line outside, a blank inside); the label goes on the top line,
  `┌─ label ─┐`, in the first gap between edges crossing it, and the group
  grows at its right end when there is none.
- Edges between two direct members of one level are routed in that
  level's layout. Every other edge counts at its level for ranks, chains
  and placement only (towards the child block it leads into) and is
  routed at the end on the grid of the whole graph, in edge index order
  and without backtracking: a frame is crossed straight, only by an edge
  with exactly one end inside, and the inside of a group is open only to
  edges with an end in it. A member counts these edges for its growth and
  its reserved ports.
- Those edges found the cells beside their ends taken: by lines routed
  before them passing by, by the node's own edges, by a neighbour's edges
  where two nodes one cell apart share that cell. Three changes keep
  them: the toll on ports (§3.7); a node with edges routed late keeps one
  free port beyond its ends (§3.1); and an edge still without a path then
  takes the place of one routed edge in its way, beside its ends first,
  then in the box between them, at most 16 tried, which is routed again
  after it, both put back when either fails. On 300 random graphs with
  nested groups the edges left unrouted went from 168 to 72, 31 and 5 of
  3852 with each change; none in the upstream fixtures or the corpora.
  Point 3 above, routing these edges in the common parent's layout with
  backtracking, is then not needed: in that layout every node is already
  fixed, so backtracking there could only re-place blocks.

This guarantees the checker's group property by construction. It costs
Graph::Easy fidelity for graphs with groups, which is unavoidable given
D14. Nested groups are handled by the recursion. A node in two
non-nested groups cannot occur: both parsers give each node one innermost
group.

## 6. Placement hints

### 6.1 In `Model`

```go
type Hints struct {
    SameRank []RankSet  // nodes on one rank
    Beside   []Pair     // B next to A on the same rank
    Order    []NodeList // order along the cross axis
}
type RankSet struct {
    Nodes []int
    Place RankPlace     // Any, First (DOT min/source), Last (max/sink)
    Line  int
}
type Pair struct{ A, B, Line int }
type NodeList struct{ Nodes []int; Line int }
```

plus two edge fields: `NoConstraint bool` (ignored by ranks and chains,
still routed; named so that the zero value is the usual edge) and
`Hidden bool` (DOT `style=invis`).

### 6.2 From Mermaid

Comment lines, so the source stays valid Mermaid:

```
%% @same-rank A B C
%% @beside X Y
%% @order A B C
```

They are read by a small scanner in `pkg/render` over the raw source (the
Mermaid parser strips comments, and the seam does not change that), and
node ids are resolved against `Model.Nodes`. An unknown id is a
`hint-ignored` warning naming the line.

### 6.3 From DOT

`{ rank=same; A; B; C }` (also in an anonymous or
non-cluster `subgraph`) gives a `RankSet` and an `Order` in writing order;
`rank=min|source` and `rank=max|sink` give `First`/`Last`; an edge with
`constraint=false` gets `Constraint=false`; an edge with `style=invis`
between two nodes of one `rank=same` set gives `Beside` and is hidden; an
invisible edge elsewhere is hidden and still counts for placement. The
`%% @…` comments are not read in DOT.

### 6.4 In the engine

- **Same rank** = same coordinate along the flow (the same row in `TB`/`BT`,
  the same column in `LR`/`RL`). The first member placed fixes the
  coordinate; the others take only candidates on it, walking along the
  cross axis in steps of two, which is what Graph::Easy's `_rank_pos` was
  meant to do (ALGORITHM.md §6, D16).
- **First/Last:** with longest-path ranks (§3.2) the set's rank is set to
  0 or the maximum before placement; its coordinate is then that rank's
  coordinate along the flow, `2 × rank` from the root.
- **Beside:** B's candidates are only the two cells at distance 2 from A on
  the cross axis, the side given by an `Order` if any, else after A.
- **Order:** among nodes of one rank, a candidate that puts a node on the
  wrong side of an already placed one is dropped, and so is one that
  leaves too little room between them for the members listed between
  and not placed yet (each its size across the flow and a free cell):
  otherwise the first two placed of `{ rank=same; a; b; c }` could take
  neighbouring cells, and the third would find no place between.
- A hint that cannot be met (conflicting hints, a cycle that forces a
  member onto another rank, no free candidate) is dropped for that node
  with a `hint-ignored` warning, and placement goes on without it.

As built (`hints.go`):

- Placement in Graph::Easy is near parents and predecessors, not by rank
  coordinates, so a hint is a filter on a node's candidates (`hinted`):
  the cells that break it are dropped, and cells on the node's rank
  are added after the usual ones, from the member placed, two cells at a
  time either way across the flow. When no candidate keeps the hints,
  those that keep the node's rank count, the order across it (beside,
  order) dropped; when none does, the node is placed as if it had no
  hints. So an order that cannot be kept, such as two lists at odds,
  costs the order and not the rank.
- **Same rank** is the cell's coordinate along the flow, the member
  placed first fixing it. The members also share one rank number, the
  highest among them, which orders the chains.
- **First/Last:** the members' place actions go to the front of the queue
  (their rank set to 0), or to its end with the traces of their edges
  (rank set to the highest): the first rank is taken before any other
  node is placed, the last after all; a node outside such a set may not
  go before the first rank or after the last, and gets candidates down
  (up) the flow from it.
- **Beside:** the two cells one free cell away from the partner across
  the flow, after it, then before it; an `Order` may rule one out.
- **Hidden** edges count for growth no port, for ranks, chains and
  placement as any edge, and are never routed, reported or drawn; the
  checker requires them undrawn. **No constraint:** the edge is left out
  of ranks and chains (the engine field existed from §3.2).
- The squeeze (§3.10) moves nodes kept on one rank together along the
  flow, and the nodes of a first or last rank with every node on it, so
  that it does not undo the hint.
- Whether a hint is kept is checked on the final drawing, in characters,
  not on the grid: every member's box on one line along the flow (the
  side the flow comes from), the first or last of all boxes; beside, with
  no box between; in order across the flow among those on one rank. Each
  hint not kept is one `hint-ignored` warning with its line. A hint whose
  nodes are in different groups is passed to no level's layout and is
  reported this way.
- Mermaid: `render.MermaidHints` reads `%% @same-rank`, `%% @beside` and
  `%% @order` (also `%%@…`, ids split at blanks and commas); an unknown
  hint name, an unknown id, `@beside` without two nodes, or a list of
  fewer than two is a `hint-ignored` warning with the line, and the
  hint is dropped.
- Tests: each kind in each direction (`TestHints`), in and across groups,
  200 random graphs with random hints, often at odds with the edges
  (430 of 504 kept, the checker passing on all), DOT end to end with
  `--verify` for every `rank` value, an invisible edge and
  `constraint=false` (`pkg/dot` `TestRankHints`), and the twin
  `same-rank.mmd`/`.dot` in corpus 3, drawn byte-identical.

## 7. Width (`--max-width`)

Placement is in cells and does not depend on label widths, so steps (a)–(c)
re-run only sizing (§3.9), and only (d) re-runs the layout:

1. (a) the natural layout;
2. (b) `PaddingX = PaddingY = 1`, `BorderPadding = 0`;
3. (c) wrap node labels at spaces: repeatedly take the widest node label
   that has a space and lies in a column wider than its share, split it
   into two balanced lines, re-size; stop when it fits or nothing can be
   wrapped;
4. (d) for `LR`/`RL` only: lay out again as `TB`/`BT`, then repeat (b) and (c).

The first that fits is drawn. Each step taken is an `info` diagnostic
(`width-step`). If none fits, the narrowest is drawn, exit 0, with a
`width` warning giving the width reached. `--max-width auto` keeps
upstream's meaning (terminal width, error if stdout is not a terminal).

As built (`fit.go`): `Easy.Fit` returns the model drawn with the
placement, since wrapped labels are part of it and the checker compares
labels with the model; `Easy.Place` is `Fit` without it. The width is the
squeezed drawing's (§3.10). In (c) the candidate is the node whose label
has the widest line with a space, cut at the space that balances the two
halves best; a wrap is kept only when the drawing narrows, else that node
is passed over, so labels are not wrapped for nothing. Only the steps
that shaped the drawing returned are reported: when TB fits after LR did
not, the LR steps tried are not. The `width` warning suggests
`shorten-label` for the widest node label when it takes a third of the
width asked for, else `split-diagram`. Corpus 3's `wide-lr`, 151 columns as
it is, carries `%% max-width: 80` for the corpus test and is drawn top to
bottom, 22 columns; `TestSameAsMermaid` compares the DOT and Mermaid
drawings of corpus 3 also at 80 columns.

## 8. Diagnostics, exit codes, timeout

`[]graphmodel.Diagnostic` from every phase; `pkg/render` turns them into
text lines on stderr, or one JSON object with `--diagnostics json`.
Codes (listed in `docs/gridlayout/DIAGNOSTICS.md`):

| Code | Severity | Raised by |
|---|---|---|
| `syntax` | error (exit 1) | DOT parser; Mermaid lines the parser could not read: a `Fallback` node (SEAM.md §2) whose ID is not a plain node id, such as `A B C`, and is not a `class`/`style`/`linkStyle` line (a lone `A[label]` is a `Fallback` node too, and valid) |
| `ignored-statement` | info | Mermaid `class`, `style`, `linkStyle` in the easy layout |
| `ignored-attribute` | info | DOT or Graph::Easy attribute not drawn, once per name |
| `anonymous-node` | info | Graph::Easy's `[ ]`, drawn as an empty box |
| `number-split` | warning | DOT `123abc`, read as two ids (§9.2) |
| `node-in-two-clusters` | warning | DOT node mentioned in two clusters apart (§9.2) |
| `rejected` | error (exit 3) | DOT or Graph::Easy's notation with `--layout classic`; an empty graph |
| `too-many-nodes` | warning | more than 40 nodes |
| `hint-ignored` | warning | §6 |
| `edge-unroutable` | error (exit 4) | §3.5 |
| `label-unplaced` | error (exit 4) | §3.8 |
| `width-step` | info | §7 |
| `width` | warning | §7 |
| `timeout` | error (exit 4) | §8 below |
| `internal` | error (exit 2) | a recovered panic |
| `verify` | error (exit 2) | `--verify`: the checker finds the drawing wrong |
| `classic` | error (exit 1) | any error of the classic layout or of the sequence and ER renderers |

`fixes` are generated only where the engine knows a cause: for an
unroutable edge next to a self-loop `remove-self-loop:<node>`, for a dense
node `split-diagram`, for a label without a straight piece
`drop-edge-label:<edge>`, for width `shorten-label:<node>`.

As built: `docs/gridlayout/DIAGNOSTICS.md` is the reference for the
codes, the fixes and both output forms. `render.Run` is the one entry
point of the CLI: it picks the syntax and the layout, returns a `Report`
(the output, its size, the diagnostics, the exit code), and the CLI only
prints it. The classic layout and the sequence and ER renderers go
through it unchanged, an error being exit 1 with code `classic`; their
`--max-width` notes became a `width-step` info and a `width` warning.
`ignored-statement` also covers `click`, `direction`, `accTitle` and
`accDescr`. A DOT file needs no `--layout`: a default from
`MERMAID_ASCII_LAYOUT` applies to Mermaid only, and only `--layout
classic` given with DOT is refused.

**Timeout:** `Place` takes a deadline (`--timeout S`, default 10). The run
loop and the A* loop check it every 1024 steps; when it passes, `Place`
stops, reports `timeout`, and returns what it has (exit 4, the partial
drawing only with `--partial`). As built, the deadline is a field of
`gridlayout.Easy`; once it has passed every trace fails at once, nothing
backtracks, and the edges left are counted in the one `timeout`
diagnostic rather than each reported as `edge-unroutable`. A count-based step limit inside A* (as
Graph::Easy's 2,000,000) stays as a second guard.

## 9. DOT subset (`pkg/dot`)

A hand-written lexer and recursive-descent parser; no Graphviz, no new
module.

### 9.1 Grammar

```
graph     = [ "strict" ] ( "graph" | "digraph" ) [ id ] "{" stmts "}" .
stmts     = { stmt [ ";" ] } .
stmt      = attr_stmt | edge_stmt | node_stmt | subgraph | id "=" id .
attr_stmt = ( "graph" | "node" | "edge" ) attrs .
attrs     = "[" [ attr { [ ";" | "," ] attr } ] "]" { attrs } .
attr      = id "=" id .
edge_stmt = operand edge_op operand { edge_op operand } [ attrs ] .
operand   = node_ref | subgraph .
node_stmt = node_ref [ attrs ] .
node_ref  = id [ ":" id [ ":" id ] ] .          ports: rejected
subgraph  = [ "subgraph" [ id ] ] "{" stmts "}" .
edge_op   = "->" | "--" .                        must match graph/digraph
id        = bare | numeral | quoted { "+" quoted } | html .   html: rejected
```

Lexing: `//` and `/* */` comments, `#` at the start of a line; keywords
case-insensitive; bare ids include Unicode letters (Cyrillic); in quoted
strings only `\"` and a backslash-newline are interpreted by the lexer, the
other escapes are kept for labels.

### 9.2 Meaning

- Nodes are created on first mention; `node [...]`, `edge [...]`,
  `graph [...]` defaults apply to what follows in the same scope and its
  sub-scopes (Graphviz semantics).
- Edge expansion fixes the order (SEAM.md §2): operands left to right;
  for `{a b} -> {c d}` tails outer, heads inner: `a→c, a→d, b→c, b→d`.
  A subgraph operand stands for every node mentioned in it.
- Labels: `\n`, `\l`, `\r` break lines; `\N` is the node id, `\G` the
  graph name, `\E` `tail->head` (`--` in an undirected graph), `\T`, `\H`
  the ends; `label=""` on a node shows its id, `label=" "` (how
  Graph::Easy writes an anonymous node) is an empty box.
- Edges: `style=dashed|dotted` → dotted; `style=bold` or `penwidth > 1`
  → thick; `dir=none|back|both` and `arrowhead=none` set the heads
  (`digraph` default forward, `graph` default none); `arrowhead=dot|odot`
  is a circle, `arrowhead=tee` a cross (Graphviz has none, and `--to
  dot` writes tee for one); `style=invis` → hidden; `constraint=false`
  → not ranked.
- `shape`: accepted; every shape is drawn as a box, except `point` (a
  one-character node) and `none`/`plaintext` (the label without a border),
  if the engine supports them by then; until then a box with an `info`.
- Graph: `rankdir=TB|BT|LR|RL`; `label` drawn as a title above the
  drawing, like a Mermaid frontmatter title (§13 Q6); `labelloc=t` says
  so and is taken silently, another `labelloc` is ignored with a note.
- `subgraph cluster_NAME { label=...; }` → a group, nested too; a
  subgraph not named `cluster…` groups nothing and only carries `rank`.
- Rejected with `syntax` and a fix: unbalanced braces or quotes,
  `label=<...>`, ports, `shape=record`/`Mrecord` with `|` or `{}` in the
  label.
- Everything else: ignored with one `ignored-attribute` per name.

As built (the parser came before the hints of §6 and the CLI of §9.3):

- The lexer reads one token at a time, so the first error in reading
  order is the one reported; an unclosed `{` names the line of the
  innermost brace still open at the end.
- `attr` may be a bare name, read as `name=true`, as Graph::Easy reads
  `node [ center ]`; Graphviz rejects it.
- A numeral running into letters, `123abc`, is two ids, as Graphviz and
  Graph::Easy both read it, with a `number-split` warning.
- The `cluster` prefix is matched in any case. A cluster without a
  `label` has no title (Graphviz; Graph::Easy shows its name), and the
  root graph's `label` is not inherited by clusters (Graphviz does that).
  A cluster named twice is one group.
- A node belongs to the deepest cluster it is mentioned in; one mentioned
  in two clusters apart stays in the first, with a `node-in-two-clusters`
  warning, since the model keeps a node in one group.
- `strict`: a repeated edge between the same nodes (either way round in a
  `graph`) only adds its statement's attributes to the first.
- Labels: HTML entities are decoded after `\N` etc. and before the line
  breaks, Graphviz's order. Ids are kept exactly as written, blanks and
  backslashes included; Graph::Easy trims them.
- `arrowhead`/`arrowtail` `dot` and `odot` give the circle head; any other
  name an arrow. `style` is a list: `dashed`/`dotted` win over `bold` and
  `setlinewidth(w > 1)`.
- `rank` in a subgraph (cluster or not) gives a `RankSet` of the nodes
  mentioned in it, in writing order, and with two or more an `Order`;
  `rank` on the root graph, as in Graphviz, means nothing and is
  `ignored-attribute`. `style=invis` hides the edge, and makes a
  `Beside` when both ends are in one `rank` subgraph. `constraint` takes
  Graphviz booleans (`false`, `no`, `0`). `weight` stays ignored.
- Syntax errors carry these `fixes`: `close-brace`, `close-bracket`,
  `close-quote`, `close-comment`, `plain-label` (an HTML label),
  `plain-label:<node>` (record fields), `drop-port:<node>`,
  `quote-id[:<id>]`, `use-edge-op:--|->`, `use-digraph`, `use-graph`.
- Tests: Graph::Easy's `t/in/dot` with the lists Graph::Easy reads
  (`scripts/graph-easy-dot-lists.pl`): 25 files read alike, 12 rejected
  (ports, records, HTML labels, `--` in a digraph, a file in Graph::Easy's
  own syntax), 4 read otherwise, each with its reason in the test; the 54
  cases of `t/parser_dot.t`, 43 alike; every file that parses, and the
  examples of the graph-easy skill, laid out and checked.

### 9.3 Front-end selection

`--from mermaid|dot|graph-easy|auto` (default `auto`): the first line
that is neither blank nor a comment (`%%`, `//`, `#`, `/*`) decides. DOT:
`strict`, `digraph`, or `graph` followed by `{` or by an id and `{`.
Graph::Easy's notation: `[` or `(` first, a class selector (`node {`,
`edge.red, .big {`), or `graph {` whose first block holds `name: value`
with no `=` and no edge. Mermaid: `graph TD|TB|BT|LR|RL`, `flowchart …`,
`sequenceDiagram`, `erDiagram`. DOT and Graph::Easy's notation always use
the easy layout; `--layout classic` with them is `rejected`.

### 9.4 Graph::Easy's notation (`pkg/grapheasy`)

Graph::Easy reads its own notation not by a grammar but by fragments
(Parser.pm `from_text`): it joins the lines, drops comments, and takes off
the front of the text the first of its handlers that matches: a class
selector with attributes (`node.red { … }`), a group's start (`( Name [`)
or end (`) { … }`), a stray attribute block, a node with optional
attributes (`[ A ] { … }`), a comma and a node (a list), an edge with
optional attributes and the node it leads to. A stack of the nodes on the
left, the last edge and a stack of open groups carry a statement over
lines and lists. `pkg/grapheasy` does the same, with the same handlers in
the same order, so that it reads what Graph::Easy reads:

- Edges are `-->`, `==>`, `..>`, `- >`, `~~>`, `.->`, `..->`, `<-->` and
  the like, `--` and the others without `>` undirected, and a label between
  the same pattern on both sides, `-- label -->`. Graph::Easy matches them
  with one regular expression that refers back to the left pattern; Go's
  has no back references, so `edge.go` lists the ways to read an edge in
  the order Perl's backtracking tries them, and the first one after which
  a node follows is taken.
- An edge's style comes from its pattern as in Graph::Easy: without a
  label from the last unit of the pattern (`-->` solid, `.->` dot-dash),
  with one from the whole pattern; its own `style` attribute is over the
  pattern, a class's under it. Dotted, dashed, dot-dash, dot-dot-dash and
  wave are drawn dotted, bold, broad, wide and double thick, invisible as a
  hidden edge.
- Attribute values are stored as Graph::Easy stores them: quotes dropped,
  `\;` and friends unescaped, `%XX` decoded, control bytes dropped;
  hyphenated names (`arrow-style`) are its aliases. A class selector's
  attributes apply by kind (`node`, `edge`, `group`, `graph`), by class
  (`edge.red` for `class: red`, `.red` for any kind).
- Labels: a node's `label` or its name, an edge's `label` over the one in
  its pattern, a group's `label` or its name; `\n`, `\r`, `\l` and `\c`
  break lines; `autolabel` (inherited from the graph) shortens a label to
  its start, ` ... ` and its end, as Graph::Easy does for ASCII output.
- A node mentioned in a group moves into it, the last one winning, as in
  Graph::Easy. An empty name `[ ]` is a new anonymous node, `#<id>`, and an
  unnamed group `Group #<id>`, numbered by Graph::Easy's object counter so
  that the names match; an anonymous node is drawn as an empty box, with
  an `anonymous-node` info.
- The graph's `flow` (`east` by default, so LR) and `label` (the title);
  `rank: same` set on a list of nodes at once, and equal numeric ranks,
  become same-rank hints (§6).
- Rejected (exit 1, `syntax`): nodes of several cells, `[ A | B ]`
  (`escape-pipe:<name>`); an edge to or from a group (`edge-to-node`); an
  unclosed node or attribute block (`close-bracket`, `close-brace`); a
  `)` that closes nothing (`remove-paren`); an edge that cannot be read
  (`edge-label-form`); an attribute without `:` (`attribute-form`).
- Ignored, with one `ignored-attribute` info per name: what places nodes
  by hand (`origin`, `offset`), the sides of edges (`start`, `end`), a
  flow per node or edge, shapes, colours, borders and everything else not
  listed above. `origin`/`offset` and `start`/`end` are the next step.
- Tests: `scripts/graph-easy-txt-lists.pl` dumps what Graph::Easy reads
  from each of its 149 `t/in/*.txt` (copied to `testdata/graph-easy/`):
  the graph's flow and label, nodes with labels, edges with label, line
  and ends, groups with label, parent and members. 129 files read alike,
  20 are rejected (19 with nodes of several cells, one with edges between
  groups), none otherwise. The 125 cases of `t/parser.t` give
  Graph::Easy's summary: 114 alike, 11 rejected for the same reasons.
  Every file read is laid out and checked (`TestDraw`); 2 edges are lost,
  on the nodes with three and four labelled self-loops, as in corpus 1.

### 9.5 Writing DOT (`--to dot`)

`--to dot` writes the graph as DOT instead of drawing it: what
`graph-easy --as=dot` does, from any of the three syntaxes, so that a
graph in Graph::Easy's notation or in Mermaid can go on to Graphviz.
`dot.Write` writes the model (the same one the layout gets, Mermaid
hints included), so that `dot.Parse` reads it back as the same model and
the easy layout draws it byte for byte the same; Graphviz draws it as
close to that as it can:

- A `digraph`, or a `graph` when no edge has a head; `rankdir` unless
  `TB`; the title as `label` with `labelloc=t`; `node [shape=box]`, as
  every node is drawn as a box.
- Every node first, in model order, with a `label` when it is not the
  id: lines joined by `\n`, `\`, `"` and `&` escaped (`&amp;`, as
  labels decode entities); an empty label as `" "`.
- The groups as `subgraph cluster_ID { label=...; }`, nested, each
  listing the nodes in it and not in a group inside it. When the model
  does not list them parent first, depth first, each is written in model
  order inside its reopened parents.
- Each same-rank set as `{ rank=same|min|max; ... }`, inside the
  innermost cluster that holds all its nodes (Graphviz would otherwise
  take them out of the cluster), reopened where needed, in model order.
- The edges in model order: `label`, `style=dashed|bold|invis` (a list
  when hidden too), `dir=both|back|none`, `arrowhead`/`arrowtail` `odot`
  for a circle and `tee` for a cross, `constraint=false`.
- What DOT says only approximately is a `dot-approximation` info. DOT
  reads a `rank=same` set as an order too (§6.3), so a set without one
  is ordered as written, and an `@order` without a set becomes one; an
  `@beside` is an invisible edge in a `rank=same` set. Mermaid's
  `classDef` styles and node shapes are not written: the model has no
  shapes, the easy layout draws boxes. What the parsers ignored
  (Graph::Easy's colours, `origin`, ...) was reported by them.
- Sequence and ER diagrams are `rejected`. `--layout`, `--max-width`,
  padding and `--ascii` do not apply.

Tests (`pkg/render/todot_test.go`): every graph of the corpora (Mermaid,
DOT, Graph::Easy; 318 read) is written, read back as DOT and compared:
the same model and the same drawing at the natural width and at 80
columns. The one known difference is `6_ranks`, whose `rank: 0` set gets
an order. Graph::Easy's own DOT reader takes all of them without an
error or a warning (checked by hand, as CI has no Perl).

## 10. What is reused from `pkg/graph`

| Reused | How |
|---|---|
| Mermaid parser | through `Properties.Model()` (seam) |
| glyph tables (strokes, corners, junctions, arrowheads, ASCII and Unicode) | copied into `pkg/gridlayout/draw.go` |
| display-width handling of label text (grapheme clusters, combining marks) | the approach of `draw.go:textCells`, re-implemented over `TextAt` |
| `--max-width auto` resolution | unchanged, in `cmd` |
| frontmatter title | unchanged, in `pkg/render` |

New: everything from `Model` to text. No classic layout or drawing code
runs for the easy layout.

## 11. Graph::Easy features left out

| Feature | Why |
|---|---|
| its parsers (`Parser.pm`, `Parser/Graphviz.pm`, VCG, GDL) | Mermaid comes from upstream, DOT from a small parser of our own |
| the attribute system (`Attributes.pm`, classes, inheritance) | `Model` carries the few properties the layout and drawing need |
| HTML, SVG, GraphML, VCG, Graphviz output | text only |
| `Layout/Force.pm` | not implemented in Graph::Easy either (`Layout.pm:498`) |
| shapes other than the box | every node is a rectangle |
| user-sized multi-cell nodes (`rows`, `columns`) | no syntax for them; automatic growth is kept (§3.1) |
| relative placement (`origin`, `offset`, node clusters) | no syntax for them |
| autosplit nodes, records | rejected in DOT; no Mermaid syntax |
| HTML-like labels | rejected in DOT |
| numbered ports and the joints they create | no syntax (§3.7) |
| `flow` on single nodes or edges | neither syntax sets it; the graph direction is the flow |
| `minlen` | neither syntax sets it (DOT `minlen` is ignored with an `info`) |
| the score | Graph::Easy computes it and never uses it |

## 12. Testing hooks

- `verify.Check(Model, Placed, text) []Problem`: the properties of a
  correct drawing (every node boxed, every edge a connected path from
  border to border, labels complete and clear, heads where the model puts
  them, groups holding exactly their members, the text agreeing with
  `Placed`); used by every layout test and by `--verify`.
- Phase-level tests port `t/heap.t`, `t/astar.t`, `t/chain.t`, `t/layout.t`,
  `t/path.t` (ALGORITHM.md §14).
- Reference comparison (not a test):
  `scripts/compare-graph-easy.sh` runs `scripts/compare-graph-easy`, which
  draws every graph of the corpora with Graph::Easy (through
  `scripts/graph-easy-boxart.pl`, `PERL_HASH_SEED=0`, counting bends,
  crossings and lost edges on Graph::Easy's own grid) and with the easy
  layout (as `render.Run` does, counting on `Placed`), and writes
  `docs/gridlayout/comparison.md`: totals, the graphs not drawn by one of
  them, those where the easy drawing is more than 30% larger or has more
  crossings, a table of all, and every pair of drawings side by side. On
  174 graphs drawn by both, the easy layout takes 86% of Graph::Easy's
  area, with 8 crossings to 16 and 315 bends to 292; 22 are listed to
  look at.
- Determinism: the no-map-range test (§2.1), and every corpus graph laid
  out twice in one test with byte comparison; the check over 20 runs
  is `scripts/determinism.sh [RUNS]`: 201 Mermaid and DOT files of the
  corpora, each drawn in Unicode, in ASCII and at `--max-width 80` with
  the JSON diagnostics, by a new process every run (about 100 seconds
  for 20 runs).
- Corpus 1: Graph::Easy's `t/in/*.txt` converted to Mermaid by
  `scripts/graph-easy-to-mermaid.pl`, which reads each graph with
  Graph::Easy itself, into `pkg/gridlayout/testdata/graph-easy/`: 128
  graphs, 21 left out with the reason in `skipped.txt` (multi-celled
  nodes `[ A | B ]`, graphs without nodes). Every one passes the checker;
  2 of 438 edges stay unrouted, both on a node with three or four
  labelled self-loops, and the test pins them by name. `t/in/dot` is
  read as DOT in `pkg/dot` (§9.2). Golden files (`NAME.golden`, Unicode)
  are a regression guard only; `UPDATE_GOLDEN=1` rewrites them.
- Corpus 2: every graph fixture of `pkg/graph/testdata/`
  (`TestUpstreamFixtures`), through the checker.
- Corpus 3: `pkg/gridlayout/testdata/cases/*.mmd`: branching three and
  four levels deep with labels, two, three and five back edges, a state
  machine with self-loops, fan-in and a diamond with labels, a chain of
  15, nested subgraphs, Cyrillic labels, edges crossing between branches,
  a graph that needs `--max-width 80`; also a dense graph with two
  labelled self-loops, the case where
  graph-easy loses edges, and `same-rank`, a hint in both syntaxes; each
  has its DOT twin in `pkg/dot/testdata/cases/`, and `pkg/dot`'s
  `TestSameAsMermaid` requires the two drawings to be byte-identical,
  with the Mermaid hints read as `pkg/render` reads them, at
  the natural width and at 80 columns. The dense graph loses
  1 of 14 edges, pinned by name: a labelled self-loop whose node has
  neither its top nor its bottom free. Mermaid puts into a `subgraph` only
  the nodes created inside it, DOT every node mentioned there, so the
  twins declare groups before their edges.
- Corpus 4: generated graphs with fixed seeds, each through the checker:
  `TestRandom` (500 random DAGs and 500 random graphs with cycles, 3 to
  25 nodes, in every direction), `TestRandomGroups` (300 with nested
  groups), `TestRandomHints` (200 with placement hints), each with a
  bound on the edges left unrouted or the hints not kept.

## 13. Decisions

Proposed in step 2; the user accepted every proposal as written on
2026-12-11. The text above is written to these decisions.

| # | Question | Decision |
|---|---|---|
| Q1 | Multi-cell nodes are out of scope, but Graph::Easy grows every node with ≥ 4 edges into one; without it fan-out ≥ 4 cannot be routed | keep automatic growth, drop `rows`/`columns` |
| Q2 | Ranks: keep Graph::Easy's depth-first quirk (D1) or rank by longest path | longest path: needed by `@same-rank`/`rank=min|max`, and nothing visible relies on the quirk |
| Q3 | A*: keep "first path found" (D5) or relax properly | relax properly; layouts are judged by properties, and the cheaper path has fewer crossings and bends |
| Q4 | Joints: Graph::Easy makes them only from numbered ports, which we cannot express | no joints in v1; keep the cell kind for later bundling |
| Q5 | Groups: Graph::Easy's irregular group areas (D14) cannot satisfy "a rectangle containing exactly its members" | inside-out block layout (§5) |
| Q6 | DOT `label` on the graph: first planned as a caption under the drawing; graph-easy and the skill draw it as a title above, and upstream prints a Mermaid frontmatter title above | above, as a title, for one behaviour across syntaxes |
| Q7 | The skill's DOT section and the planned subset differ: graph-easy frames a named non-`cluster` subgraph, draws `shape=record`, `style=rounded`, `arrowhead=empty|vee|dot`; the subset groups nothing for non-cluster subgraphs, as Graphviz, and rejects records | follow the subset: non-cluster subgraphs group nothing, records rejected, the other attributes ignored with `info` |
| Q8 | DOT `style=invis` on a node (render.py rejects it) | `rejected` (exit 3) with the fix "leave the node out" |
| Q9 | SPDX header on the seam's new files, written before the licence change | MIT, so the seam stays offerable upstream; GPL-2.0-or-later from the licence commit on |
| Q10 | Where edge label text goes: Graph::Easy puts it beside the line (above a horizontal, right of a vertical); classic puts it in the line | above horizontal pieces, in vertical ones (§3.8): each is the compact choice for its axis |
| Q11 | The look: Graph::Easy keeps node borders whole and leaves a gap before horizontal lines; classic draws junctions on the border | classic's look (§4), so that both layouts draw alike |
