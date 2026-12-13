# Diagnostics and exit codes

What `mermaid-ascii` reports about a diagram besides drawing it (DESIGN.md
§8). The `code` values and the fix names below are stable: a
program reading them may rely on them. A new one may be added; one is not
renamed or given another meaning.

## Where they go

Diagnostics go to stderr, the drawing to stdout.

- By default, one line each:

  ```
  error: edge-unroutable: line 13: edge D -> D cannot be routed: no path (fixes: drop-edge-label:D->D)
  info: ignored-attribute: line 4: edge attribute color is ignored
  ```

  `severity: code: [line N: ]message[ (fixes: a, b)]`.

- With `--diagnostics json`, one JSON object on one line, and nothing else
  on stderr:

  ```json
  {"ok": false, "width": 29, "height": 37,
   "version": "1.6.2-36-g1a2b3c4 (gridlayout fork, commit 1a2b3c4, 2026-12-13)",
   "diagnostics": [
     {"severity": "error", "code": "edge-unroutable",
      "subject": {"edge": "D->D", "line": 13},
      "message": "edge D -> D cannot be routed: no path",
      "fixes": ["drop-edge-label:D->D"]}]}
  ```

  `ok` is true exactly when the exit code is 0. `version` is what
  `mermaid-ascii --version` prints after the program's name: the version
  (`git describe` against upstream's release tags for a release build,
  `devel` for a local one), then the fork, the commit (`+dirty` when the
  tree had changes not committed) and its date. `width` and `height` are
  the drawing's, title included, also when it is withheld (exit 4 without
  `--partial`); 0 when nothing was drawn. `subject` holds whichever of
  `node`, `edge` (`From->To` by node id), `group` and `line` (1-based, in
  the file as given, frontmatter included) apply, and may be empty.
  `fixes` is always a list, maybe empty.

## Exit codes

| Code | Meaning | stdout |
|---|---|---|
| 0 | drawn; warnings and infos allowed | the drawing |
| 1 | the source cannot be read (`syntax`, `classic`) | nothing |
| 2 | a fault of the program (`internal`, `verify`) | nothing |
| 3 | read, but not laid out (`rejected`) | nothing |
| 4 | laid out with something missing (`edge-unroutable`, `label-unplaced`, `timeout`) | the partial drawing with `--partial`, else nothing |

With the classic layout and for sequence and ER diagrams the codes are
upstream's: 0, or 1 with a `classic` error.

## Codes

| Code | Severity | Exit | When |
|---|---|---|---|
| `syntax` | error | 1 | DOT that does not parse, or uses what the subset rejects (ports, records, HTML labels; DESIGN.md §9.2); Graph::Easy's notation that does not parse, or uses nodes of several cells or edges to groups (DESIGN.md §9.4); a Mermaid line that is neither an edge nor a node (`A B C`); a Mermaid parser error. `line` is set where known. |
| `classic` | error | 1 | Any error of the classic layout or of the sequence and ER renderers, with upstream's message. |
| `rejected` | error | 3 | DOT or Graph::Easy's notation with `--layout classic` (they are drawn only by the easy layout); a graph without nodes; a sequence or ER diagram with `--to dot`. |
| `too-many-nodes` | warning | | More than 40 nodes. |
| `ignored-statement` | info | | A Mermaid `class`, `style`, `linkStyle`, `click`, `direction`, `accTitle` or `accDescr` line: the easy layout does not draw it. |
| `ignored-attribute` | info | | A DOT attribute outside the subset, or a Graph::Easy attribute not drawn (`origin`, `offset`, `start`, `end`, colours...), once per name and kind (graph, node, edge, group). |
| `anonymous-node` | info | | Graph::Easy's anonymous node `[ ]`, drawn as an empty box where Graph::Easy leaves a blank. |
| `dot-approximation` | info | | `--to dot`: what DOT says only approximately: a same-rank set without an order (`rank=same` orders it as written), an `@order` without a set (it becomes one), an `@beside` (an invisible edge), Mermaid `classDef` styles (not written). DESIGN.md §9.5. |
| `number-split` | warning | | A DOT numeral running into letters, `123abc`, read as two ids, as Graphviz does. |
| `node-in-two-clusters` | warning | | A DOT node mentioned in two clusters, neither inside the other: it stays in the first. |
| `hint-ignored` | warning | | A placement hint not kept in the drawing, or written wrong (an unknown hint or node id, too few nodes); `line` is the hint's. The drawing is made without it. |
| `edge-unroutable` | error | 4 | The layout found no path for an edge; the edge is not drawn. `subject.edge` names it. |
| `label-unplaced` | error | 4 | An edge's path has no straight piece for its label; the edge is drawn, its label is not. |
| `timeout` | error | 4 | The easy layout did not finish within `--timeout` seconds (default 10); the edges not routed by then are counted in the message, not reported one by one. |
| `width-step` | info | | A step that shaped the drawing to fit `--max-width`: smaller spacing, a node label wrapped, the direction turned from LR (RL) to TB (BT); the message ends with the width reached. Classic: compact spacing. |
| `width` | warning | | The drawing is wider than `--max-width` after every step; the narrowest one is drawn, exit 0. |
| `verify` | error | 2 | With `--verify`, the checker (`pkg/gridlayout/verify`) finds the drawing wrong: a fault of the layout. What it finds about an edge or label already reported is left out. |
| `internal` | error | 2 | A panic, recovered. |

## Fixes

A fix names a change to the source that the program has reason to think
helps. `<node>` is a node id, `<edge>` is `From->To`.

| Fix | Suggested with | Change |
|---|---|---|
| `split-diagram` | `edge-unroutable` at a node with five or more edges, `too-many-nodes`, `timeout`, `width` when no label is to blame | draw the diagram as several |
| `shorten-label:<node>` | `width`, when the widest node label takes more than a third of `--max-width` | shorten that label, or put spaces in it to wrap at |
| `remove-self-loop:<node>` | `edge-unroutable` at a node that also has a self-loop | drop that self-loop, which takes two sides of the node |
| `drop-edge-label:<edge>` | `label-unplaced`; `edge-unroutable` of a labelled self-loop, which may go only above or below its node | drop the label |
| `layout:easy` | `rejected` for DOT with `--layout classic` | use `--layout easy`, or none |
| `close-brace`, `close-bracket`, `close-quote`, `close-comment` | DOT or Graph::Easy `syntax` | close what is open |
| `escape-pipe:<node>` | Graph::Easy `syntax`: a node of several cells, `[ A \| B ]` | write separate nodes, or escape the bar in the name with a backslash |
| `edge-to-node` | Graph::Easy `syntax`: an edge to or from a group | draw it to or from a node in the group |
| `remove-paren` | Graph::Easy `syntax`: a `)` that closes no group | remove it |
| `edge-label-form` | Graph::Easy `syntax`: an edge that cannot be read | write `-->`, `==>`, `..>`, ..., and a label as `-- label -->`, the same pattern on both sides, with blanks |
| `attribute-form` | Graph::Easy `syntax`: an attribute without a colon | write `name: value;` |
| `plain-label` | DOT `syntax`: an HTML label `<...>` | write the label as a quoted string |
| `plain-label:<node>` | DOT `syntax`: record fields in a label | write the label without `\|` and `{}` |
| `drop-port:<node>` | DOT `syntax`: a port `a:p` | name the node alone |
| `quote-id`, `quote-id:<id>` | DOT `syntax`: an id that needs quotes | quote it |
| `use-edge-op:--`, `use-edge-op:->` | DOT `syntax`: the other kind of edge for the graph | use this one |
| `use-digraph`, `use-graph` | DOT `syntax`: the same | change the graph's kind instead |
