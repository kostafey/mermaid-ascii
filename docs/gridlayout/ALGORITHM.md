<!-- SPDX-License-Identifier: GPL-2.0-or-later -->

# The Graph::Easy 0.76 layout

How Graph::Easy lays out a graph, written from the 0.76 sources
(`/usr/share/perl5/site_perl/Graph/Easy*`, identical to the CPAN tarball).
`file:line` references are to `lib/Graph/Easy/` of 0.76. This is the
reference for `pkg/gridlayout`; [DESIGN.md](DESIGN.md) says what the Go
code does with it.

Scope: the `adhoc` layout (`Layout.pm` and `Layout/*.pm` except `Force.pm`),
the cell sizing in `Layout/Grid.pm` and how cells become characters. The
parsers, the attribute system and the other output formats are left out.

Contents:

0. [Model, order primitives, the 0.73 change](#0-model-order-primitives-the-073-change)
1. [Preparation](#1-preparation)
2. [Ranks](#2-ranks)
3. [Chains](#3-chains)
4. [Building the action stack](#4-building-the-action-stack)
5. [Running the action stack](#5-running-the-action-stack-and-what-backtracking-there-is)
6. [Node placement](#6-node-placement)
7. [Edge routing](#7-edge-routing)
8. [Straightening](#8-straightening)
9. [Compaction](#9-compaction)
10. [Groups: splicing and repair](#10-groups-splicing-and-repair)
11. [From cells to characters](#11-from-cells-to-characters)
12. [Every order dependency, and the order we use](#12-every-order-dependency-and-the-order-we-use)
13. [Defects found while reading](#13-defects-found-while-reading)
14. [Unit tests worth porting](#14-unit-tests-worth-porting)

---

## 0. Model, order primitives, the 0.73 change

**Grid.** Layout happens on an unbounded integer grid of *cells*. The
graph keeps one hash `cells` from `"x,y"` to the object in that cell
(`Layout.pm:705`). A cell is free when the key is absent. An entry is:

- a `Node`: the node's top-left cell;
- a `Node::Cell`: a filler cell of a node spanning several cells;
- an `Edge::Cell`: one piece of an edge, with a `type` (§7, §11);
- a `Group::Cell`: a filler cell belonging to a group, only after §10.

**Node fields used by the layout:** `x`, `y` (top-left cell, undef while
not placed), `cx`, `cy` (size in cells, 1×1 unless grown, §1), `rank`,
`_chain`, `_next` (chain membership, §3), `_todo` (placement still to be
queued), `edges` (hash of all incident edges, in *and* out, keyed by edge
id), `origin`/`children`/`dx`/`dy` (relative placement, not ported).

**Edge fields:** `from`, `to`, `cells` (list of its `Edge::Cell`s in path
order), `_todo`, `bidirectional`, `undirected`, attributes `label`,
`flow`, `minlen`, `start`/`end` (ports).

**Ids.** Every object (node, edge, group, chain, even cells) takes its
`id` from one global counter (`Base.pm:18`), so ids follow creation order,
and node and edge ids interleave.

**Order primitives.** Perl hashes iterate in an order randomised per
process. Release 0.73 (CHANGES, 2013-05-25: "hash traversals are only done
by lexicographical order of the keys") replaced most raw iterations with
two helpers from `Util.pm`:

- `ord_values(\%h)`: the values sorted by key **as strings**. Nodes are
  keyed by name, edges by id, so edges come in the order `"1" < "10" <
  "2"`, not by creation once there are more than nine objects.
- `first_kv(\%h)`: the pair with the lexicographically smallest key.

0.69, the version of the GitHub mirror, predates this: there almost every
loop of the layout depended on hash order. In 0.76 a few raw iterations
remain; §12 lists them all. They are why the user's layouts still change
from run to run.

Other derived orders:

- `successors()` / `predecessors()` (`Node.pm:1826`, `:1842`): neighbour
  nodes, deduplicated, sorted by the neighbour's **id as a string**.
- `sorted_nodes('id')` (`Easy.pm:484`): numeric id, i.e. creation order.
- `groups()` (`Easy.pm:2193`): by name.
- `Graph::Easy::Heap` (`Scout.pm:416`): a sorted list, smallest key first;
  equal keys come out first-in, first-out (§2 explains what it ignores).

**Directions** are numbers: 0 north, 90 east, 180 south, 270 west. A
graph's `flow` (Mermaid `TD`=180, `LR`=90, `BT`=0, `RL`=270) is inherited
by nodes and edges (`Node.pm:1078`, `Edge.pm:407`) unless they set their
own.

---

## 1. Preparation

`layout()` (`Layout.pm:470`) arms a timeout (`alarm`, default 5 s, the CLI
passes `--timeout`), seeds `srand` (unused by the adhoc layout), calls
`_edges_into_groups` and `_layout`. `_layout` (`:552`) first does:

1. `_drop_caches` (`:527`): every node and group becomes unplaced
   (`x = y = undef`) and gets `_todo` set.
2. `_grow` on every node (`Node.pm:1169`): **a node with four or more
   edges becomes a multi-cell node.** It counts the edge ends at the node
   (a self-loop counts once), and when there are at least four, it grows
   `cx`/`cy` by 2 at a time, alternating, starting across the flow (`cy`
   first for east/west flow), until the free ports suffice:

   ```
   free = Σ over north,south: 1 + floor((cx − used_on_side) / 2)
        + Σ over east,west:   1 + floor((cy − used_on_side) / 2)
   ```

   For a sink (no outgoing edges) the side facing the incoming flow is not
   counted, so sinks grow more. Explicit ports (`start: south, 2`) reserve
   their own slots first. A 1×1 node therefore takes at most three edges;
   a node with 5 edges in a top-down graph becomes 3×1 cells wide.
3. `_edges_into_groups` (`Repair.pm:23`): an edge whose two ends are in the
   same group is registered with that group. Only drawing uses this.

- **In:** nodes, edges, groups with attributes.
- **Out:** every node unplaced, `_todo` set, `cx`/`cy` final.
- **Invariant:** `cx`, `cy` are odd or 1 unless set by `rows`/`columns`.
- **Order:** `_grow` iterates `ord_values(edges)`; the result is a count,
  so the order does not matter.

---

## 2. Ranks

`_assign_ranks` (`Layout.pm:43`). A rank is a depth used to order chains
(§3) and, for user ranks, to align nodes (§6). User ranks (`rank: 3`)
become `1..∞`, automatic ranks `−1..−∞`, so `abs(rank)` compares both.

```
todo := Heap                       # smallest key first, FIFO on ties
for n in nodes sorted by numeric id, then groups by name:
    if n has attribute rank:       # 'same' counts as 0
        n.rank := rank + 1;  todo.add(n.rank, n)
    elif n has no predecessors:
        n.rank := −1;        todo.add(−1, n)
    else:
        also.append(n)
loop:
    while (r, n) := todo.extract_top():
        l := (n.rank > 0 ? −n.rank : n.rank) − 1
        for s in n.successors():   # by successor id string
            if s.rank undefined: s.rank := l; todo.add(l, s)
    if also is empty: break
    pop from also until a node without rank is found; give it −1, add it
```

The comment at `:55` says the heap orders by `abs(rank)`, and the code
installs such a comparator with `sort_sub`, but `Heap::add` never calls
it (`Scout.pm:432`): it compares the raw keys. Automatic ranks are
negative, so **the deepest rank found so far is extracted first**, and the
walk is depth-first. Checked on 0.76: with `S1→X→Y→Z` and `S2→Z`, Z gets
rank −4 through S1, not −2 through S2.

- **In:** nodes, edges, `rank` attributes.
- **Out:** every node has a non-zero `rank`.
- **Invariants:** a node is ranked once, by the first parent extracted;
  every node of a cycle without a source gets one through `also`.
- **Order:** the result depends on the order of sources (numeric id), the
  order of successors (id string) and FIFO ties in the heap. All are
  deterministic in 0.76.

Ranks feed: the order chains are started in (§3), the order chains are laid
out in (§4, only via the root), the order placed predecessors are tried in
(§6), and the row/column of user-ranked nodes (§6).

---

## 3. Chains

A chain is a path of nodes `start → … → end` linked by `_next`
(`Chain.pm`). Chains are what makes the layout straight: a chain's nodes
are placed one after another in the direction of flow (§6).

### Finding chains

`_find_chains` (`Layout.pm:335`):

```
for n in nodes ∪ groups: n._chain := undef
p[n] := (has_predecessors(n), has_origin(n), abs(n.rank))
order := [attribute root] + nodes sorted by
         abs(rank) asc, has_origin asc, has_predecessors asc, name asc
root := first of order
for n in order:
    stop when all nodes are done
    if n not in a chain: done += follow_chain(n)
return root
```

### Following a chain

`_follow_chain(node)` (`:169`) starts a new chain at `node` and extends it:

```
chain := new Chain(start = node)
loop:
    mark node as "on the current branch" (_c)
    suc := {}                       # keyed by node name
    for e in ord_values(node.edges):  # edge id string order
        skip self-loops and edges from/to groups
        to := e.to, or e.from if e is bidirectional and points at node
        skip if to == node            # incoming edge
        if e has a flow attribute: suc := {to}; break
        skip if to is on the current branch (_c) or in this chain
        skip if to and node share a grandparent (relative placement)
        suc[to.name] := to
    if suc is empty: break
    if suc has one node s and s has no chain:
        chain.add(s); node := s; continue    # straight on, no recursion
    best := none
    for s in ord_values(suc):         # by name
        if s has no chain: done += follow_chain(s)   # recursion
        skip if s.chain == chain
        if s.chain.len > best.len: best := (s.chain, s)   # strict >, first wins
    if best: chain.merge(best.chain, from = best.s) unless best.s is root
             drop best.chain if it became empty
    break
```

### Merging

`Chain::merge(other, where)` (`Chain.pm:361`) appends `other` from node
`where` to the end of this chain and stops at the first node that already
belongs to this chain (a loop). The lengths are recounted; when `where`
was `other.start`, `other` is emptied and the caller deletes it. When
`where` is in the middle, `other` keeps its start and its old `len`
(stale), while the nodes from `where` on now belong to this chain.

- **In:** ranked nodes, edges.
- **Out:** a set of chains covering every node exactly once; `root`.
- **Invariants:** a node is in one chain; chains are acyclic; the chain
  through the root is not merged into another (`:319`).
- **Order:** `ord_values(node.edges)` decides which flow edge stops a
  chain; `suc` is iterated by name and ties of equal `len` go to the first
  name. Deterministic in 0.76. The single-key `keys(%suc)` at `:249` is
  harmless.

---

## 4. Building the action stack

The layout is a queue (`@todo`, used FIFO despite the name "stack") of
actions:

| Action | Meaning |
|---|---|
| `NODE(n, try, edge?)` | place `n` anywhere (§6) |
| `CHAIN(n, try, parent, edge)` | place `n` next to `parent` (§6) |
| `TRACE(e)` | route edge `e` (§7) |
| `SPLICE` | add group cells (§10) |

`_action` (`Layout.pm:450`) clears `n._todo` when it creates a node action,
so each node is queued once.

`_layout` (`:552`) builds the queue:

```
todo := [NODE(root, 0)]
for chain in chains sorted by
        starts at root desc, len desc, start has origin asc, start.name asc:
    todo += chain.layout()           # skips chains already laid out
for n in ord_values(nodes):          # by name
    todo += NODE(n, 0)               # no-op later if already placed
    for e in values(n.edges) sorted by e.to.name:   # ← raw hash order on ties
        if e still _todo and not to/from a group:
            todo += TRACE(e); e._todo := false
if there are groups: todo += SPLICE
```

`Chain::layout(edge?)` (`Chain.pm:120`) returns, in this order:

1. the first node: `CHAIN(start, 0, edge.from, edge)` if it is reached by
   an edge with a flow or ports, else `NODE(start, 0, edge)`;
2. `CHAIN(n, 0, prev, first edge prev→n)` for each following node;
3. `TRACE` of every edge `prev → next` along the chain
   (`ord_values(prev.edges)`);
4. for each node, the other edges inside the chain (forward over more than
   one node, or backward), **shortest first** by chain distance (stable
   sort, ties in `ord_values` order);
5. the self-loops of each node;
6. for each node, edges `n → m` sorted by `m.name` (**raw hash order on
   ties**): if `m`'s chain is not laid out yet, recurse into
   `m.chain.layout(e)` and then `TRACE(e)`. Edges into chains already laid
   out are left for the leftover pass above.

So the queue lays out the longest chain, its internal edges, then the
chains hanging off it depth-first, then everything else node by node.

- **In:** chains, root.
- **Out:** the queue; every node has one node action; every edge between
  two nodes has one `TRACE`, except edges from/to groups.
- **Order:** see §12, items 1–2: two places sort by target name and leave
  ties (all edges *into* the same node, parallel edges) in hash order.

---

## 5. Running the action stack, and what backtracking there is

`_layout` (`:723`):

```
cells := {}; score := 0; tries := 16
rank_pos := {}                      # per abs(rank): a coordinate of its first node
rank_coord := 'x' if flow is north or south, else 'y'
while todo not empty:
    a := todo.shift(); done.push(a)
    NODE/CHAIN: mod := 0 if placed, else _find_node_place(n, try, parent, edge)
    TRACE:      place e.from / e.to first if unplaced (try 0)
                mod := _trace_path(e.from, e.to, e)
    SPLICE:     _fill_group_cells(); mod := 0
    if mod undefined:
        if NODE/CHAIN: unplace n, a.try++, tries--, stop if 0, todo.unshift(a)
        else (TRACE):  tries--, stop if 0          # the edge is dropped
        continue
    score += mod
if placed nodes < all nodes or routed edges < all edges:
    warn "Layouter could only place N nodes/M edges out of …"
else:
    _optimize_layout()              # §9
```

What actually happens:

- **Node placement never fails.** Every path of `_find_node_place` ends in
  `return 0`, the last one after an unbounded search (§6). So `mod` is
  never undefined for `NODE`/`CHAIN`, and the "rewind" branch with
  `try++` never runs. There is no backtracking in 0.76; the rewinding of
  earlier actions is commented out (`:816`–`:829`).
- **A failed `TRACE` drops the edge.** The action has already been moved to
  `done`, and nothing re-queues it.
- **After 16 failures the loop stops**, and every action still queued is
  skipped: nodes queued after that point are never placed, edges never
  routed.
- **An A\* search that finds nothing counts as success.** `_find_path_astar`
  returns an empty list when A* exhausts its open set (`Scout.pm:1266`),
  and `_trace_path` treats an empty path as "a joint, nothing to draw"
  (`Path.pm:745`) and returns score 1. Only "no free slot at the start or
  end node" returns undef.
- The final count catches both (an edge with no cells is not counted) but
  only **warns**; `graph-easy` still prints the drawing and exits 0. This
  is the "silently loses edges" the user sees; the skill's `render.py`
  catches it by text search.

- **In:** the queue.
- **Out:** `cells`, node positions, edge cell lists, `score` (sum of path
  costs).
- **Invariants:** a cell holds one object (crossings are one cell shared,
  §7); a placed node's cells are all its own.
- **Order:** the queue order (§4) is the whole order.

---

## 6. Node placement

`_find_node_place(node, try, parent, edge)` (`Path.pm:394`). Positions are
tried in the order below; each is first filtered by `_clear_tries` and then
taken by `_do_place` if the node's cells are free. `try` would skip the
first `try` candidates of the parent and predecessor lists (it is always 0,
§5).

```
1. user rank: if node.rank ≥ 0 (a user rank) and rank_pos[rank] is set:
       c := rank_coord; pos := {x: 0, y: 0}; pos[c] := rank_pos[rank]
       loop: return if _do_place(pos); pos[c] += 2   # see below
min_dist := edge.minlen + 1          # minlen defaults to 1 → 2
edge := edge or the incident edge with the smallest id string (first_kv)
dir := edge.flow
2. shared ports (only with explicit start/end ports, see §7.6): if another
   node sharing this port is placed, walk from it along the flow in steps
   of 2 (from distance 2) until placed; min_dist ≥ 3, +1 with a label; return
3. chained: if parent is placed:
       tries := parent._near_places(min_dist, dir)
       tries := _clear_tries(tries); drop the first `try`
       take the first that _do_place accepts; return
4. if try == 0: try (0,0); return if it works
5. near predecessors: placed predecessors, sorted by rank desc (stable):
       one:  its near places at min_dist, then at min_dist+2
       two:  not on a line → (p0.x, p1.y), (p0.y, p1.x) [sic, §13 D3];
             on a line → the midpoint; then the near places of both
       more: nothing here
   near successors: for each placed successor, near places at min_dist
       and min_dist+2
   tries := _clear_tries(tries); drop the first `try`; take the first that fits
6. fallback: column := x of the first placed predecessor, else 0;
   y := first even row free in that column (+1 if the row above is taken);
   then y += 2 until _clear_tries and _do_place accept; return
```

**User ranks do not align.** `_place` records `rank_pos[abs(rank)] :=
node.{rank_coord}` for the first node of a rank (`Node.pm:377`); step 1
then fixes the *other* coordinate at 0 and walks along the recorded one.
In an east flow (`rank_coord = 'y'`) the later nodes of a rank go to
column 0 from the first node's row downward, in a south flow to row 0 from
its column rightward. Checked on 0.76: `{ rank: 5; }` on `C` and `Z` in
`A→B→C`, `A→X→Y→Z` puts them neither on one column (east) nor on one row
(south). The task's "Graph::Easy ignores `rank=same`" holds for its own
`rank` attribute too (§13 D16).

**`_near_places(n, d, flags?, loose, dir)`** (`Path.pm:59`): the cells at
distance `d` from the node's border, one per side for a 1×1 node, one per
cell of each side for a multi-cell node, in an order rotated by the flow
(`_shuffle_dir`, `:22`):

| flow | order of sides |
|---|---|
| east (90) | right, down, left, up |
| south (180) | down, left, right, up |
| west (270) | left, up, down, right |
| north (0) | up, right, left, down |

So a chained node is put *forward in the flow* first, then to the side.
Without `loose`, occupied cells are left out.

**`_clear_tries`** (`Path.pm:302`) rejects a position if any of the 4
neighbours at distance 1 or the 4 diagonal corner cells holds another
node (other than relatives in an `origin` cluster). So nodes never touch,
not even corner to corner, and **there is always at least one free cell
between two nodes**, the channel edges run in. Combined with distance 2,
nodes sit on a lattice of every other cell, and edges in between.

**`_do_place`** (`Node.pm:445`) checks all `cx×cy` cells, places the
node, fillers for the other cells (`Node::Cell`), records
`rank_pos[abs(rank)]` if it is the first of its rank, and widens the A*
bounding box (`_update_boundaries`, `Node.pm:2182`).

- **In:** the node, a parent or none, the edge that led here.
- **Out:** the node placed; score 0.
- **Invariants:** nodes do not overlap or touch (8-neighbourhood free);
  user ranks share a row/column coordinate.
- **Order:** `first_kv(node.edges)` (smallest id string) chooses the edge
  whose flow orients the search; predecessors and successors come in
  id-string order, sorted by rank with a stable sort. Deterministic in 0.76.

---

## 7. Edge routing

`_trace_path(src, dst, e)` (`Path.pm:727`) calls `_find_path`, then turns
the returned `[x, y, type]` triples into cells (`_create_cell`) and scores
them: 1 per cell, +1 per bend or crossing, +3 more per crossing.

### 7.1 Edge cell types (only what routing needs)

A cell `type` is a base type plus flag bits (full table in §11):

- base: `HOR`, `VER`, `CROSS`, the corners `N_E`, `N_W`, `S_E`, `S_W`, the
  joints (`S_E_W`, `N_E_W`, `E_N_S`, `W_N_S`), the three-sided loops
  `N_W_S`, `S_W_N`, `E_S_W`, `W_S_E`, the self-loop pieces `LOOP_*`, and
  `HOLE` (a placeholder, never drawn);
- flags: `START_E/W/N/S` (the edge leaves a node on that side of the
  cell), `END_E/W/N/S` (an arrowhead into a node on that side),
  `LABEL_CELL` (this cell carries the label), `SHORT_CELL`.

`_astar_edge_type(prev, cur, next)` (`Scout.pm:624`) gives the base type
from three consecutive positions.

### 7.2 Shortcuts in `_find_path`

`_find_path` (`Scout.pm:110`):

1. **Self-loop** (`src == dst`): `_find_path_loop` (§7.3); if no place,
   fall through to A*.
2. **A\* at once** if either node is multi-cell or the edge has ports.
3. **Same row or column** (`dx == 0 || dy == 0`):
   - nodes exactly 2 apart and the cell between free: one `SHORT_*` cell
     (`SHORT_E/W/N/S`, `SHORT_BD_*` bidirectional, `SHORT_UN_*`
     undirected) with `LABEL_CELL`;
   - else walk straight from src to dst; the **first** cell gets
     `LABEL_CELL`; if any cell is occupied, give up the shortcut (it never
     crosses).
4. **One bend** (`dx ≠ 0 && dy ≠ 0`): try horizontal-then-vertical, then
   vertical-then-horizontal; each must find every cell free (no
   crossings). The first horizontal cell gets `LABEL_CELL`.
5. Otherwise A*.

Shortcut paths get start/end flags from `_end_points` (`:75`): the first
cell gets `START_x` facing the source, the last `END_x` facing the target
(`END` on both for bidirectional, none for undirected).

### 7.3 Self-loops

`_find_path_loop` (`Scout.pm:333`): candidates are the four neighbours at
distance 1 with types `LOOP_EAST/SOUTH/WEST/NORTH`, tried in a
flow-dependent order (east flow: north, south, west, east; west: south,
north, east, west; north: west, east, south, north; south: east, west,
north, south). The first free one is the whole path: one cell. A
multi-cell node uses the cells along each side.

### 7.4 A\*

`_find_path_astar(e)` (`Scout.pm:891`) and `_astar` (`:1078`).

**Stop set B:** the cells at distance 1 around `dst` with `END_x` flags
(`_near_places(..., loose)`, so occupied cells are included and filtered
later), restricted to the port if `e` has an end port. Empty → return
undef ("no free slot").

**Start set A:** the cells at distance 1 around `src`, with `START_x`
flags, in the side order of `flow − 90°`, restricted to the start port;
each with the node cell it leaves (`px, py`). Empty → undef.

**Search space:** the bounding box of every cell placed so far, grown by 1
on each side (`_astar_boundaries`, `:714`). The box is cached on the graph
and only ever grows (`_update_boundaries`); unplacing a node does not
shrink it. So an edge can go around the outside of the drawing by one cell
at most.

**Start cells** (`:1113`): a start cell that holds a node is skipped; one
that holds an edge cell is kept only if it is a plain `HOR` or `VER` (it
will become a crossing). Its heap key is the heuristic `h` alone; its
`g` is stored as `malus + h` where malus is 1, +30 if it is a crossing.

**Heuristic** `_astar_distance` (`:586`): Manhattan distance to the
nearest stop cell, +1 if both `dx` and `dy` are non-zero (one bend is
unavoidable).

**Neighbours** `_astar_near_nodes` (`:644`): in the order right, down,
left, up. If the current cell is a plain `HOR` edge cell (we are crossing
it), only up and down; if plain `VER`, only right and left. Outside the
box or closed: skip. An edge cell that is plain `HOR` or `VER` (no flags)
can be entered (a crossing); any other occupied cell cannot.

**Cost** of the step `cur → next` (`_astar_modifier`, `:557`): 1, +30 if
the **previous** cell (`parent`) is an edge cell, +6 if the step changes
direction. (The argument order makes the crossing test look at the cell
before `cur`, not at `next`: §13 D7.)

**Main loop:**

```
open := Heap of (f, x, y, parent, type, is_start); open_by_pos := {pos → g}
while (f, x, y, parent, …) := open.extract_top():
    g := open_by_pos[x,y]; closed[x,y] := (parent, f−g, g, type, is_start)
    if (x,y) is a stop cell: add its END flag; break
    for each neighbour n:
        skip if n is already open           # no cost update (§13 D5)
        g' := g + cost(parent, cur, n)
        open.add(h(n) + g', n, parent = cur); open_by_pos[n] := g'
```

A limit of 2,000,000 steps returns an empty path with a warning.

**Path reconstruction** (`:1269`): from the stop cell back along
`parent` links to a start cell. Start/stop cells get their base type from
their neighbours and the node side they touch. **The label cell is the
first plain `HOR`/`VER` cell met going back, i.e. nearest the target**,
that is not a crossing; a path with no such cell has no label cell, and
the label is not drawn (§13 D10). Bends are collected for §8.

**Crossings** (`_create_cell`, `Path.pm:765`): when a cell of the new path
is already an edge cell, that cell becomes a crossing
(`_make_cross`, `Edge/Cell.pm`) shared by both edges, and the new edge
gets a `HOLE` cell instead, removed in §9.

### 7.5 Score

Each placed path adds its score (§7 intro). The total is kept in
`graph.score` and not used to choose anything in the adhoc layout.

### 7.6 Joints (shared ports)

Joints exist only for edges that name the **same port with a number**
(`start: south, 0` on several edges). Then `_find_node_place` keeps the
other ends at distance ≥ 3 in one line (§6 step 2), and A* starts or stops
on the cells beside an already routed sibling edge (`_get_joints`,
`Scout.pm:778`; `_join_edge`, `:828`): the sibling's cell becomes a joint
(`S_E_W` etc.) and the new edge runs from there. Without numbered ports,
two edges never share a cell except at a crossing. **Neither Mermaid nor
our DOT subset can express numbered ports** (DOT ports are rejected,
§5.2a of the task), so the joint code would never run (see DESIGN.md,
"Joints").

---

## 8. Straightening

`_straighten_path` (`Scout.pm:1447`) runs on A* paths with three or more
bends. For each three consecutive bends `a, b, c` it matches eight
patterns (`:1419`, four shapes × two directions): an inward "step"
`a → b → c` where the corner `b` can be replaced by a corner at
`(a.x, c.y)` or `(c.x, a.y)`. If every cell of the new two-segment route
is free, the path is rewritten in place.

```
 1:      |            |        3:  ----+            ------+
    +----+   =>       |                |       =>         |
    |                 |                +----+             |
----+           ------+                     |             |
```

Defects: only the first match per run is reliable (a TODO says so), the
bend list compares `type == S_E` including flags while the others mask
them, and the in-place index arithmetic is fragile (§13 D8, D9).

- **In:** the path, its bends. **Out:** the same number of cells or fewer,
  fewer bends. **Invariant:** the endpoints and their flags do not move.

---

## 9. Compaction

`_optimize_layout` (`Layout.pm:888`) runs only when every node and edge
was placed (§5). For each edge, consecutive cells of the same plain type
`HOR` or `VER` are merged into one cell with `cx` (or `cy`) = the run's
length; flags of the absorbed cell (label, short) are carried over; the
freed grid positions get an `Edge::Cell::Empty` placeholder. `HOLE` cells
are removed from edge lists. This only changes how many cells there are,
not where lines run; it matters for sizing (§11), since a merged cell is
multi-cell.

---

## 10. Groups: splicing and repair

Groups (Mermaid `subgraph`, DOT `cluster`) play **no part in placement**:
§6 places group members like any other node. Groups are only added
afterwards, by the `SPLICE` action, `_fill_group_cells`
(`Repair.pm:407`):

1. **Double the grid:** every cell `(x,y)` moves to `(2x, 2y)`
   (`sort keys` order, irrelevant).
2. `_splice_edges` (`:102`): edges now have one-cell holes at odd
   positions; insert `HOR`/`VER` cells between two pieces of the same edge
   or a crossing, and next to joints. Cells are visited sorted by `x`
   then `y`.
3. `_repair_nodes` (`:39`): multi-cell nodes become `2c−1` cells; fill
   the odd cells with node fillers.
4. **Group cells:** for each cell that belongs to a group (a member node,
   or an edge of the group, §1), put a `Group::Cell` into each of its 8
   neighbours that is still free. Visited in `ord_values(cells)`, i.e. by
   the string `"x,y"`; **the first group to claim a cell keeps it.**
5. Close one-cell gaps between two cells of the same group (vertical and
   horizontal).
6. `Group::_set_cell_types` decides for each group cell which borders it
   draws (Group/Cell.pm, §11), and `_find_label_cell` picks the top-left
   cell for the label.
7. `_repair_edges` (`:384`): an edge end that now stops one cell short of
   its node across a group border row/column gets an extra cell, so the
   arrow reaches the node. Only `END_S` is handled outside groups
   (`:380`, TODO for the others).

Consequences:

- **A group's area is the union of 3×3 blocks around its cells, not a
  rectangle.** It can be L-shaped, have holes, or include cells next to a
  non-member, and nothing prevents a non-member node from sitting inside
  the outline. Two groups next to each other split the border cells by
  key order.
- Nested groups are not handled: a node has one group.

- **In:** the placed layout. **Out:** the doubled layout with group cells.
- **Order:** step 4's first-come rule follows the string order of `"x,y"`;
  deterministic in 0.76, but it decides drawing when two groups touch.

---

## 11. From cells to characters

### 11.1 Sizes

`_prepare_layout` (`Grid.pm:70`), used by `as_ascii`/`as_boxart`:

1. Ask every cell for its size in characters (`_correct_size`, per cell
   class; table below).
2. Each column's width is the maximum width of the single-cell objects in
   it; each row's height likewise. **Columns and rows with no cell do not
   exist and take no space**, so the empty lattice positions of §6 cost
   nothing.
3. Multi-cell objects (grown nodes, compacted edge runs) then spread their
   size over the columns/rows they span with `_balance_sizes` (`:21`):
   grow the smallest non-zero entry by 1 until the sum suffices (§13 D13
   for an index bug). They are visited in `ord_values(cells)` order, which
   matters when two of them overlap the same columns.
4. Prefix sums give every column's `x` and every row's `y` in characters;
   each cell's `w`/`h` is stretched to the full column/row (`minw`/`minh`
   keep the natural size).

**Minimum sizes** (`_correct_size`, `Edge/Cell.pm:1200`, `Node.pm:238`,
`Group/Cell.pm:277`), in characters:

| Cell | w | h |
|---|---|---|
| node, solid border | label width + 4 | label lines + 2 |
| node, no border | label width + 2 | label lines + 2 |
| node filler (`Node::Cell`) | 0 | 0 |
| plain `HOR` (no flags) | **0** | 3 |
| plain `VER` (no flags) | 5 | **0** |
| `HOR`/`VER`/corner with start or end flags, crossing, joint | 5 | 3 |
| label cell | base + label width | base + lines − 1 |
| self-loop above/below (`N_W_S`, `S_W_N`) | 8 (+ label) | 3 (+ lines − 1) |
| self-loop left/right (`E_S_W`, `W_S_E`) | 7 (+ label) | 5 (+ lines − 1) |
| group side cell | 2 (left/right) | 2 (top/bottom) |
| group label cell | 2 + label width | 2 + lines |

A plain straight piece takes no width (horizontal) or height (vertical),
so a long straight run costs nothing in columns or rows that hold nothing
else. **A label widens its whole grid column**, and every node in that
column is stretched with it: a labelled vertical edge or a labelled
self-loop makes the node boxes above and below as wide as the label.

**Text width is `length()`**, code points (`Node.pm:1603`): right for
Cyrillic, wrong for CJK, whose boxes come out too narrow (checked).

### 11.2 Drawing

`_as_ascii` (`Easy.pm:1576`): prepare sizes, add the graph label (on top
by default, centred, with an empty line around it), make a framebuffer of
spaces, then **each cell draws its own rectangle** and the rectangles are
copied in `ord_values(cells)` order. Rectangles are disjoint, so the order
only matters for text that overruns its cell (no bounds checks in
`_printfb*`). Trailing spaces and empty lines are stripped. Boxart and
ASCII differ only in the character tables.

There is **no character merging**: a crossing or a joint is one cell kind
with its own drawing, and edges meet node borders without a junction
(`└─────┘` stays unbroken above a vertical edge).

**Inside an edge cell of size w×h** (`As_ascii.pm:204`–`:659`): the
vertical line is always on column 2 and the horizontal one on row h−2, so
pieces in neighbouring cells line up (a column shares `w`, a row shares
`h`). Hence a vertical edge leaves a node at column 2 of the node's
column, not under the middle of the box.

- `HOR`: a 1-character gap at a start or end side (`│ ───▶ │`), the
  arrowhead next to the gap. Label above the line, bottom-aligned,
  starting at column 1.
- `VER`: full height; the arrowhead at the end row; start flags are not
  drawn. Label to the right of the line from column 4, centred vertically.
- corners: the two half-lines and the corner glyph at `(2, h−2)`; never a
  label.
- crossings and joints (`_draw_cross`): both lines in their own styles;
  the centre glyph from a table of style pairs (`┼`, `┿`, `╂`, …; joints
  `┬ ┴ ├ ┤`); never a label.
- self-loops: a three-sided loop beside the node, arrowhead on one stub,
  the label beside it.

Line styles map onto mermaid-ascii's three: `solid` (`─ │`) → solid;
`dotted` (`· :`) and `dashed` (`╴ ╵`) → dotted; `bold` (`━ ┃`) → thick.
Graph::Easy's `double` (`═ ║`, its own `==>`) has no counterpart.
Arrowheads default to open `> < ∧ ∨` in boxart; we use mermaid-ascii's.

**Nodes:** a box over the node's full rectangle (stretched to the column
and row), label lines centred. Multi-cell nodes draw one box over their
span; fillers draw nothing. **Groups:** each `Group::Cell` draws the
border sides it got in §10 (dashed by default), so a group adds a band two
characters wide around its cells. The label goes into the top-left cell
whose only border is the top one; when there is none, the label is not
drawn.

### 11.3 How labels and edges get lost

Found by reading and by 30 random graphs with `PERL_HASH_SEED=0`, of which
8 drawings miss a label and all exit 0:

| # | Mechanism | Where |
|---|---|---|
| L1 | the layouter gives up on an edge: no cells, a warning on stderr, exit 0 | §5, D11, D12 |
| L2 | an edge whose every cell became a crossing of other edges owns no grid cell (only `HOLE`s); its lines show inside the other edges' crossings, its label is dropped silently | `Path.pm:765`, D17 |
| L3 | `_make_joint` replaces the cell type and drops its `LABEL_CELL` flag (only with numbered ports) | `Edge/Cell.pm:326` |
| L4 | a one-bend path whose horizontal run is empty has no label cell | `Scout.pm:250`, D10 |
| L5 | an edge crossing a group border can stop one cell short of its node after splicing | `Repair.pm:240`, §10 step 7 |
| L6 | a group without a top-only border cell loses its label | `Group.pm:436` |

---

## 12. Every order dependency, and the order we use

Our rule (task §3): every node, edge and group has an **index**, its
position in `Model` (SEAM.md §2: first appearance after expanding each
edge statement, tails outer, heads inner; the same for Mermaid and DOT
when they list the same statements in the same order).
Wherever Graph::Easy uses a name, an id string or a hash order as a
tie-break, we use the index instead. This keeps the layout independent of
how nodes are named, and lets the author's order decide what Graph::Easy
left to chance.

**Still hash-ordered in 0.76** (the real source of the varying layouts):

| # | Where | What ties | Effect | Our order |
|---|---|---|---|---|
| 1 | `Layout.pm:659` leftover pass | `values %{$n->{edges}}` sorted by `to.name`: every edge *into* `n`, and parallel edges `n→m` | order of `TRACE` for fan-in and back edges, so which edge gets the free route | target index, then edge index |
| 2 | `Chain.pm:308` chain recursion | same sort, ties among parallel edges `n→m` | which parallel edge is traced first; which edge is passed to `m.chain.layout` | target index, then edge index |

Checked: over six runs without `PERL_HASH_SEED`, none of the 149
`t/in/*.txt` and 41 `t/in/dot/*.dot` inputs changed its drawing; 5 of 30
random graphs did, and each of the five has parallel edges.

**Deterministic in 0.76 but by string order** (we change the key):

| # | Where | Perl order | Our order |
|---|---|---|---|
| 3 | `ord_values(nodes)`: `_layout` leftovers `:653`, `_count_done_things`, `_drop_caches` | node name | node index |
| 4 | `ord_values(edges)` of the graph and of a node: `_follow_chain :199`, `Chain::layout :181 :218 :281`, `_grow`, `_unplace` | edge id as string (`"10" < "2"`) | edge index |
| 5 | `successors()`, `predecessors()`: ranks, placement near neighbours | neighbour id as string | neighbour node index |
| 6 | `first_kv(node.edges)`: the orienting edge in `_find_node_place :440` | smallest edge id string | smallest edge index |
| 7 | `_find_chains :368` start order | abs rank, origin, has predecessors, **name** | same keys, then node index |
| 8 | `_follow_chain :278` successors in `%suc`; ties of equal chain length | name; first by name wins | node index; first by index wins |
| 9 | chain order in `_layout :622` | root first, len desc, origin, **start name** | same keys, then start node index |
| 10 | `sorted_nodes('id')` in `_assign_ranks :67` | numeric id = creation order | node index (the same idea) |
| 11 | `groups()` | group name | group index |
| 12 | `ord_values(cells)`: `_get_joints :821` (A* start order), `_fill_group_cells` (first group claims a cell), `_prepare_layout` (multi-cell balancing), `_repair_nodes`, the draw loop `Easy.pm:1638`, `_find_label_cell` (`Group.pm:452`) | `"x,y"` as string | row-major: `y`, then `x` |
| 13 | `Heap` ties (ranks, A* open set) | FIFO | FIFO, made explicit by an insertion counter in the key |
| 14 | stable `sort` with partial keys: intra-chain edges by distance `Chain.pm:267`, predecessors by rank `Path.pm:604` | input order on ties | explicit secondary key: edge index / node index |

Already total, kept as they are: `_splice_edges` and `_repair_edges` (sort
by `x`, `y`), `_astar_boundaries` (min/max), the side orders of
`_near_places` and `_find_path_loop` (fixed tables), A* neighbour order
(right, down, left, up).

**Consequence:** with these orders, a Go layout cannot reproduce a
Graph::Easy drawing byte for byte even with `PERL_HASH_SEED` fixed; the
comparison in task §6 is visual, as the task says.

---

## 13. Defects found while reading

Behaviour we would carry over unchanged if we ported line by line. The
"Port" column is the proposal; items marked **ask** need a decision.

| # | Where | Defect | Port |
|---|---|---|---|
| D1 | `Scout.pm:432`, `Layout.pm:56` | the heap ignores `sort_sub`; ranks are depth-first, not by distance from a source | **ask**: keep (it shapes chain order, no visible defect) or rank by longest path, which `@same-rank` needs anyway (DESIGN.md) |
| D2 | `Path.pm:572`, `:679` | `splice(@tries, 0, $try)` removes `try` scalars from an `x,y` list, misaligning pairs when `try` is odd; dormant because `try` stays 0 | skip `try` *positions*; it becomes live with real backtracking |
| D3 | `Path.pm:629` | second crossing-point candidate is `(p0.y, p1.x)`, x and y swapped | `(p1.x, p0.y)` |
| D4 | `Path.pm:703` | `col := rank*2` is overwritten on the next line | drop |
| D5 | `Scout.pm:1227` | a neighbour already in the open set is never updated with a cheaper cost, so A* returns the first path found, not the cheapest | **ask**: fix (proper relaxation, deterministic ties) or keep |
| D6 | `Scout.pm:1140`, `:1151` | start cells: heap key is `h` only, stored `g` already contains `h`, so `h` of the start is counted twice along the path | `g(start) = malus`, key `g + h` |
| D7 | `Scout.pm:560`, `:1222` | the crossing penalty tests the parent cell, one step late; a crossing on the last cell is free | test the cell entered |
| D8 | `Scout.pm:1373` | `S_E` bends are compared with flags, the others without, so a flagged `S_E` bend is never straightened | mask flags for all four |
| D9 | `Scout.pm:1539` | `$a->[3] - $c->[3] ? -3 : 3` is always `-3`; in-place rewrite by index | rewrite on an explicit list of path steps |
| D10 | `Scout.pm:1367`, `:211`, `:253` | label cell: first cell of a straight path, first horizontal cell of a bend path, the cell nearest the target for A*; none if the path has only corners and crossings, and then the label is lost | label placement as its own step (task §5.2.6), `label-unplaced` when impossible |
| D11 | `Scout.pm:1266`, `Path.pm:745` | A* exhausted returns `[]`, which `_trace_path` takes for a joint: success with no cells | distinguish; `edge-unroutable` |
| D12 | `Layout.pm:809`–`:832` | a failed trace is dropped, not retried; after 16 failures the remaining queue (nodes too) is skipped; the result is only a warning | real backtracking, then diagnostics (DESIGN.md) |
| D13 | `Grid.pm:44`–`:62` | `_balance_sizes` counts the index only over non-zero sizes, so with a zero before the smallest it grows the wrong column | index over all entries |
| D14 | `Repair.pm:407` | group areas are irregular, may hold non-members, first-come between groups; nested groups unsupported | rectangles reserved during placement (DESIGN.md) |
| D15 | `Scout.pm:714`, `Node.pm:2182` | the A* box only grows, never shrinks after an unplace | compute from the current occupancy, same margin of 1 |
| D16 | `Path.pm:408`, `Node.pm:377` | user-ranked nodes walk along the recorded coordinate with the other fixed at 0, so a rank is not aligned (§6) | ranks replaced by the hint mechanism (DESIGN.md) |
| D17 | `Path.pm:765` | a path made only of crossings leaves the edge without cells of its own; its label is lost (§11.3 L2) | every edge keeps its own pieces, a crossing cell references both; label placement needs a straight non-crossing piece (DESIGN.md §3.8) |
| D18 | `Node.pm:1603` | text width is code points; CJK boxes are too narrow | `go-runewidth` |
| D19 | `Repair.pm:240`, `Group.pm:436` | after splicing an edge can stop short of its node; a group can lose its label (§11.3 L5, L6) | groups as blocks (DESIGN.md §5) avoid splicing altogether |

---

## 14. Unit tests worth porting

| Test | Covers | Asserts | Use |
|---|---|---|---|
| `t/heap.t` | Heap order, FIFO ties | 7 | port as table tests |
| `t/astar.t` | `_find_path_astar` on small grids, `_astar_distance`, `_astar_modifier`, edge types | 20 | port the cases, adjusted for D5–D7 |
| `t/layout.t` | `_find_path` shortcuts, `_near_places`, `_shuffle_dir`, `_balance_sizes` | 28 | port; `_balance_sizes` cases check D13 |
| `t/chain.t` | chain building and merging | 38 | port |
| `t/path.t` | `_path_is_clear` | 4 | port |
| `t/layouter.t`, `t/layouter/*.txt` | whole layouts as text | 3 | reference drawings only |
| `t/in/*.txt` (149), `t/in/dot/*.dot` (41), `t/txt/` (139 + 42 for DOT) | corpus | — | task §6 corpus; expected drawings are a visual reference |
