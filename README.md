# Mermaid ASCII

Render mermaid diagrams in your terminal:

## This fork: the `easy` layout

This is a fork of [mermaid-ascii](https://github.com/AlexanderGrooff/mermaid-ascii)
that adds a second layout for graphs, `easy`, translated from Perl's
[Graph::Easy](https://metacpan.org/dist/Graph-Easy) 0.76, and DOT and
Graph::Easy's own notation as input syntaxes. `easy` is the default; upstream's layout is
`--layout classic` (or `MERMAID_ASCII_LAYOUT=classic`), and sequence and
ER diagrams are drawn as upstream draws them. The examples after this
section are upstream's, drawn by `classic`.

**Licence.** Graph::Easy is under the GPL, so the fork as a whole is under
the GNU GPL, version 2 or later (`LICENSE`). Files from upstream keep the
MIT License (`LICENSE-MIT`); every new file names its licence in an SPDX
line. `NOTICE` says which is which.

What `easy` does differently from `classic`:

- It places nodes on Graph::Easy's grid, in chains, and routes edges with
  A*, backtracking when an edge finds no way; groups (`subgraph`) are
  laid out inside out as frames that hold exactly their members.
- It never drops an edge or a label silently: what it cannot draw is
  reported, and the exit code is 4.
- It reads DOT (`--from auto` tells the two apart): `digraph`/`graph`,
  chains, `{a b}` operands, clusters, labels, edge styles, heads,
  `rankdir`; colours and the like are ignored with a note.
- It reads Graph::Easy's own notation, `[ A ] -- label --> [ B ]`, as
  Graph::Easy reads it: chains, lists, every edge style, groups, attributes
  and class selectors. Nodes of several cells (`[ A | B ]`) and edges to
  groups are refused with a fix; placement by hand (`origin`, `offset`)
  and edge sides (`start`, `end`) are ignored with a note.
- `--to dot` writes a graph, in any of the three syntaxes, as DOT
  instead of drawing it, as `graph-easy --as=dot` does: to go on to
  Graphviz. It reads back as the same graph; node shapes and colours are
  not carried.
- It keeps placement hints, from DOT or from Mermaid comments.
- `--max-width` holds where it can: smaller spacing, wrapped node labels,
  then top to bottom instead of left to right.
- It squeezes the drawing: frames hug their content, no blank margins.

```bash
$ mermaid-ascii -f flow.mermaid                  # easy; --layout classic for upstream's
$ cat deps.dot
digraph {
  a -> b -> c
  a -> d
  { rank=same; c; d }
}
$ mermaid-ascii -f deps.dot
┌───┐
│ a ├───────┐
└─┬─┘       │
  │         │
  │         │
  ▼         │
┌───┐       │
│ b │       │
└─┬─┘       │
  │         │
  │         │
  ▼         ▼
┌───┐     ┌───┐
│ c │     │ d │
└───┘     └───┘
$ cat trip.txt
[ Bonn ] -- train --> [ Berlin ]
( Ostsee [ Kiel ] [ Rostock ] )
[ Berlin ] ..> [ Rostock ], [ Kiel ]
$ mermaid-ascii -f trip.txt
┌──────┐ train ┌────────┐     ┌─ Ostsee ─────┐
│ Bonn ├──────►│ Berlin ├┄┐   │              │
└──────┘       └───┬────┘ ┆   │  ┌─────────┐ │
                   ┆      └┄┄┄┄┄►│  Kiel   │ │
                   ┆          │  └─────────┘ │
                   ┆          │              │
                   ┆          │              │
                   ┆          │              │
                   ┆          │  ┌─────────┐ │
                   └┄┄┄┄┄┄┄┄┄┄┄┄►│ Rostock │ │
                              │  └─────────┘ │
                              │              │
                              └──────────────┘
```

### Placement hints

Mermaid has no syntax for them, so they are comment lines and the source
stays valid Mermaid:

```
%% @same-rank A B C        keep these on one rank
%% @beside X Y             put Y next to X on its rank
%% @order A B C            left to right (top to bottom in LR) on a rank
```

In DOT they come from the language: `{ rank=same; A; B }` (also
`min`, `source`, `max`, `sink`), `constraint=false` on an edge, and
`style=invis` for an edge that counts for placement but is not drawn
(between two nodes of one `rank=same` set: put them side by side). A
hint that cannot be kept, or names an unknown node, is a `hint-ignored`
warning; the drawing is made without it.

### Diagnostics and exit codes

Diagnostics go to stderr, one line each, or with `--diagnostics json` as
one object:

```bash
$ printf 'graph LR\n  A --> A\n  A -->|x| A\n  A -->|y| A\n  A -->|z| A\n' | mermaid-ascii --layout easy --diagnostics json
{"ok":false,"width":10,"height":9,"diagnostics":[{"severity":"error","code":"edge-unroutable","subject":{"edge":"A->A","line":5},"message":"edge A -> A cannot be routed: no free cell beside the target","fixes":["drop-edge-label:A->A","remove-self-loop:A"]}]}
```

| Exit | Meaning |
|---|---|
| 0 | drawn (warnings allowed) |
| 1 | the source cannot be read |
| 2 | internal error, or `--verify` found the drawing wrong |
| 3 | rejected before layout (DOT or Graph::Easy with `--layout classic`, an empty graph, a sequence or ER diagram with `--to dot`) |
| 4 | an edge, a label or time is missing; the drawing only with `--partial` |

`--timeout S` (default 10) stops a layout that takes too long (exit 4);
`--verify` runs the property checker over the drawing. The codes and the
`fixes` they suggest are listed in
[docs/gridlayout/DIAGNOSTICS.md](docs/gridlayout/DIAGNOSTICS.md).

### More

- [docs/gridlayout/DESIGN.md](docs/gridlayout/DESIGN.md): how the layout
  works and what was decided, with the DOT subset (§9), Graph::Easy's
  notation (§9.4) and writing DOT (§9.5).
- [docs/gridlayout/ALGORITHM.md](docs/gridlayout/ALGORITHM.md): Graph::Easy's
  layout as read from its source, with the defects found in it.
- [docs/gridlayout/comparison.md](docs/gridlayout/comparison.md): every
  test graph drawn by Graph::Easy and by `easy`, side by side
  (`scripts/compare-graph-easy.sh`).
- The web interface of upstream (`mermaid-ascii web`) is removed in this
  fork, with its dependency on gin.

## Installation

Every push to the `gridlayout` branch is tested and built by GitHub Actions
(`.github/workflows/gridlayout-build.yaml`), and the binaries replace those
of the release
[`gridlayout-latest`](https://github.com/kostafey/mermaid-ascii/releases/tag/gridlayout-latest),
so the URL stays the same:

```bash
# Linux and macOS; on 64-bit ARM Linux, where uname -m says aarch64, write arm64
$ curl -LO "https://github.com/kostafey/mermaid-ascii/releases/download/gridlayout-latest/mermaid-ascii_$(uname)_$(uname -m).tar.gz"
$ tar xzf mermaid-ascii_*.tar.gz
$ ./mermaid-ascii --help
```

On Windows, take `mermaid-ascii_Windows_x86_64.zip` from the same release.

You can also build it yourself, with Go 1.21 or later:

```bash
$ git clone -b gridlayout https://github.com/kostafey/mermaid-ascii
$ cd mermaid-ascii
$ go build        # ./mermaid-ascii; go install . puts it into ~/go/bin
$ ./mermaid-ascii --help
```

`go install github.com/...@latest` does not work for the fork: its module
path is still upstream's.

`mermaid-ascii --version` tells which binary is on `PATH`; upstream's has
no such flag:

```bash
$ mermaid-ascii --version
mermaid-ascii 1.6.2-36-g1a2b3c4 (gridlayout fork, commit 1a2b3c4, 2026-12-13)
```

A release build is numbered by `git describe` against upstream's release
tags; a local build says `devel`, with its commit, and `+dirty` when the
tree had changes not committed.

Or using Nix, in the same clone:

```bash
$ nix build
$ ./result/bin/mermaid-ascii --help
```

## Usage

You can render graphs directly from the command line.

```bash
$ cat test.mermaid
graph LR
A --> B & C
B --> C & D
D --> C
$ mermaid-ascii --file test.mermaid
┌───┐     ┌───┐     ┌───┐
│   │     │   │     │   │
│ A ├────►│ B ├────►│ D │
│   │     │   │     │   │
└─┬─┘     └─┬─┘     └─┬─┘
  │         │         │  
  │         │         │  
  │         │         │  
  │         │         │  
  │         ▼         │  
  │       ┌───┐       │  
  │       │   │       │  
  └──────►│ C │◄──────┘  
          │   │          
          └───┘          

# Increase horizontal spacing
$ mermaid-ascii --file test.mermaid -x 8
┌───┐        ┌───┐        ┌───┐
│   │        │   │        │   │
│ A ├───────►│ B ├───────►│ D │
│   │        │   │        │   │
└─┬─┘        └─┬─┘        └─┬─┘
  │            │            │  
  │            │            │  
  │            │            │  
  │            │            │  
  │            ▼            │  
  │          ┌───┐          │  
  │          │   │          │  
  └─────────►│ C │◄─────────┘  
             │   │             
             └───┘             

# Increase box padding
$ mermaid-ascii -f ./test.mermaid -p 3
┌───────┐     ┌───────┐     ┌───────┐
│       │     │       │     │       │
│       │     │       │     │       │
│       │     │       │     │       │
│   A   ├────►│   B   ├────►│   D   │
│       │     │       │     │       │
│       │     │       │     │       │
│       │     │       │     │       │
└───┬───┘     └───┬───┘     └───┬───┘
    │             │             │
    │             │             │
    │             │             │
    │             │             │
    │             ▼             │
    │         ┌───────┐         │
    │         │       │         │
    │         │       │         │
    │         │       │         │
    └────────►│   C   │◄────────┘
              │       │
              │       │
              │       │
              └───────┘

# Labeled edges
$ cat test.mermaid
graph LR
A --> B
A --> C
B --> C
B -->|example| D
D --> C
$ mermaid-ascii -f ./test.mermaid
┌───┐     ┌───┐         ┌───┐
│   │     │   │         │   │
│ A ├────►│ B ├─example►│ D │
│   │     │   │         │   │
└─┬─┘     └─┬─┘         └─┬─┘
  │         │             │  
  │         │             │  
  │         │             │  
  │         │             │  
  │         ▼             │  
  │       ┌───┐           │  
  │       │   │           │  
  └──────►│ C │◄──────────┘  
          │   │              
          └───┘              

# Top-down layout
$ cat test.mermaid
graph TD
A --> B
A --> C
B --> C
B -->|example| D
D --> C
$ mermaid-ascii -f ./test.mermaid
┌─────────┐          
│         │          
│    A    ├───────┐  
│         │       │  
└────┬────┘       │  
     │            │  
     │            │  
     │            │  
     │            │  
     ▼            ▼  
┌─────────┐     ┌───┐
│         │     │   │
│    B    ├────►│ C │
│         │     │   │
└────┬────┘     └───┘
     │            ▲  
     │            │  
  example         │  
     │            │  
     ▼            │  
┌─────────┐       │  
│         │       │  
│    D    ├───────┘  
│         │          
└─────────┘          

# Other edge types
Besides the default `-->` arrow, flowchart edges also accept `-.->` (dotted), `==>` (thick), `---` (open, no arrowhead), `--o` (circle head), and `--x` (cross head):
$ cat test.mermaid
graph TD
A -.-> B
A ==> C
B --- C
B --o|example| D
D --x C
$ mermaid-ascii -f ./test.mermaid
┌──────────┐          
│          │          
│    A     │━━━━━━━┓  
│          │       ┃  
└─────┬────┘       ┃  
      ┆            ┃  
      ┆            ┃  
      ┆            ┃  
      ┆            ┃  
      ▼            ▼  
┌──────────┐     ┌───┐
│          │     │   │
│    B     ├─────┤ C │
│          │     │   │
└─────┬────┘     └───┘
      │            ✕  
      │            │  
   example         │  
      │            │  
      ●            │  
┌──────────┐       │  
│          │       │  
│    D     ├───────┘  
│          │          
└──────────┘          

# Limit graph output to terminal columns
$ mermaid-ascii --file test.mermaid --max-width 30
# Use the detected width when stdout is an interactive terminal
$ mermaid-ascii --file test.mermaid --max-width auto

`--max-width` accepts a positive terminal-column number or `auto`. `auto`
detects stdout's terminal width and requires an interactive terminal; invalid
and non-positive values are rejected. If a graph exceeds the limit, rendering
retries with compact spacing (`paddingX=1` and `paddingY=1`). Content is never
wrapped, truncated, cropped, or removed. The CLI notes when compact spacing
fits and warns when it does not. The flag affects only graph and flowchart
diagrams.

# Read from stdin
$ cat test.mermaid | mermaid-ascii
┌───┐     ┌───┐     ┌───┐
│   │     │   │     │   │
│ A ├────►│ B ├────►│ D │
│   │     │   │     │   │
└─┬─┘     └─┬─┘     └─┬─┘
  │         │         │  
  │         │         │  
  │         │         │  
  │         │         │  
  │         ▼         │  
  │       ┌───┐       │  
  │       │   │       │  
  └──────►│ C │◄──────┘  
          │   │          
          └───┘          

# Only ASCII
$ cat test.mermaid | mermaid-ascii --ascii
+---+     +---+     +---+
|   |     |   |     |   |
| A |---->| B |---->| D |
|   |     |   |     |   |
+---+     +---+     +---+
  |         |         |
  |         |         |
  |         |         |
  |         |         |
  |         v         |
  |       +---+       |
  |       |   |       |
  ------->| C |<-------
          |   |
          +---+

# Using Docker
$ docker build -t mermaid-ascii .
$ echo 'sequenceDiagram
Alice->>Bob: Hello
Bob-->>Alice: Hi' | docker run -i mermaid-ascii -f -
┌───────┐     ┌─────┐
│ Alice │     │ Bob │
└───┬───┘     └──┬──┘
    │            │
    │ Hello      │
    ├───────────►│
    │            │
    │ Hi         │
    │◄┈┈┈┈┈┈┈┈┈┈┈┤
    │            │

# Graph diagrams work too
$ echo 'graph LR
A-->B-->C' | docker run -i mermaid-ascii -f -
┌───┐     ┌───┐     ┌───┐
│   │     │   │     │   │
│ A ├────►│ B ├────►│ C │
│   │     │   │     │   │
└───┘     └───┘     └───┘
```

### Sequence Diagrams

Sequence diagrams are also fully supported! They visualize message flows between participants over time.

```bash
# Simple sequence diagram
$ cat sequence.mermaid
sequenceDiagram
Alice->>Bob: Hello Bob!
Bob-->>Alice: Hi Alice!
$ mermaid-ascii -f sequence.mermaid
┌───────┐     ┌─────┐
│ Alice │     │ Bob │
└───┬───┘     └──┬──┘
    │            │
    │ Hello Bob! │
    ├───────────►│
    │            │
    │ Hi Alice!  │
    │◄┈┈┈┈┈┈┈┈┈┈┈┤
    │            │

# Solid arrows (->>) and dotted arrows (-->>)
$ cat sequence.mermaid
sequenceDiagram
Client->>Server: Request
Server-->>Client: Response
$ mermaid-ascii -f sequence.mermaid
┌────────┐     ┌────────┐
│ Client │     │ Server │
└───┬────┘     └───┬────┘
    │              │
    │   Request    │
    ├─────────────►│
    │              │
    │   Response   │
    │◄┈┈┈┈┈┈┈┈┈┈┈┈┈┤
    │              │

# Multiple participants
$ cat sequence.mermaid
sequenceDiagram
Alice->>Bob: Hello!
Bob->>Charlie: Forward message
Charlie-->>Alice: Got it!
$ mermaid-ascii -f sequence.mermaid
┌───────┐     ┌─────┐     ┌─────────┐
│ Alice │     │ Bob │     │ Charlie │
└───┬───┘     └──┬──┘     └────┬────┘
    │            │              │
    │   Hello!   │              │
    ├───────────►│              │
    │            │              │
    │            │ Forward message
    │            ├─────────────►│
    │            │              │
    │         Got it!           │
    │◄┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┤
    │            │              │

# Self-messages
$ cat sequence.mermaid
sequenceDiagram
Alice->>Alice: Think
Alice->>Bob: Hello
$ mermaid-ascii -f sequence.mermaid
┌───────┐     ┌─────┐
│ Alice │     │ Bob │
└───┬───┘     └──┬──┘
    │            │
    │ Think      │
    ├──┐         │
    │  │         │
    │◄─┘         │
    │            │
    │ Hello      │
    ├───────────►│
    │            │

# Explicit participant declarations with aliases
$ cat sequence.mermaid
sequenceDiagram
participant A as Alice
participant B as Bob
A->>B: Message from Alice
B-->>A: Reply to Alice
$ mermaid-ascii -f sequence.mermaid
┌───────┐     ┌─────┐
│ Alice │     │ Bob │
└───┬───┘     └──┬──┘
    │            │
    │ Message from Alice
    ├───────────►│
    │            │
    │ Reply to Alice
    │◄┈┈┈┈┈┈┈┈┈┈┈┤
    │            │

# Loop and opt blocks are drawn as labelled frames (and can be nested)
$ cat sequence.mermaid
sequenceDiagram
Alice->>Bob: Hello
loop every minute
Alice->>Bob: Ping
Bob-->>Alice: Pong
end
$ mermaid-ascii -f sequence.mermaid
┌───────┐     ┌─────┐
│ Alice │     │ Bob │
└───┬───┘     └──┬──┘
    │            │
    │ Hello      │
    ├───────────►│
  ┌─[loop every minute]─┐
  │ │            │      │
  │ │ Ping       │      │
  │ ├───────────►│      │
  │ │            │      │
  │ │ Pong       │      │
  │ │◄┈┈┈┈┈┈┈┈┈┈┈┤      │
  │ │            │      │
  └─────────────────────┘
    │            │

# ASCII mode for sequence diagrams
$ cat sequence.mermaid | mermaid-ascii --ascii
+-------+     +-----+
| Alice |     | Bob |
+---+---+     +--+--+
    |            |
    | Hello Bob! |
    +----------->|
    |            |
    | Hi Alice!  |
    |<...........+
    |            |

```

### Entity Relationship Diagrams

Entity relationship diagrams render entities as tables and relationships as crow's-foot connectors, with each relationship label on its own line so they never collide.

```bash
# Relationships with cardinality and labels
$ cat er.mermaid
erDiagram
    CUSTOMER ||--o{ ORDER : places
    ORDER ||--|{ LINE_ITEM : contains
    CUSTOMER }|..|{ DELIVERY_ADDRESS : uses
$ mermaid-ascii -f er.mermaid
┌──────────┐                 ┌───────┐
│ CUSTOMER │                 │ ORDER │
└───┬───┬──┘                 └──┬───┬┘
    └||─┼──────places─────────o{┘   │
       ┌}|────────contains────────||┘
       │└}|┈┈┈┈┈┈┈┈┈┈┈uses┈┈┈┈┈┈┈┈┈┈┈|{┐
┌──────┴────┐                ┌─────────┴────────┐
│ LINE_ITEM │                │ DELIVERY_ADDRESS │
└───────────┘                └──────────────────┘

# Entities with typed attributes, keys and comments
$ cat er.mermaid
erDiagram
    CUSTOMER {
        string name PK
        string email
        int loyaltyPoints
    }
    ORDER {
        int id PK
        decimal(10,2) total
    }
    CUSTOMER ||--o{ ORDER : places
$ mermaid-ascii -f er.mermaid
┌─────────────────────────────┐            ┌────────────────────────────┐
│          CUSTOMER           │            │           ORDER            │
├────────┬───────────────┬────┤            ├───────────────┬───────┬────┤
│ string │ name          │ PK │            │ int           │ id    │ PK │
│ string │ email         │    │            │ decimal(10,2) │ total │    │
│ int    │ loyaltyPoints │    │            └──────────────┬┴───────┴────┘
└────────┴──────┬────────┴────┘                           │
                └||───────────────places────────────────o{┘

```

Identifying relationships (`--`) are drawn solid, non-identifying ones (`..`) dashed. All crow's-foot cardinalities are supported (`||`, `|o`, `}o`, `}|` on either side), as well as the numeric (`1`, `0+`, `1+`) and word (`only one`, `zero or more`, …) forms.

```bash
$ mermaid-ascii --help
Generate ASCII diagrams from mermaid code.

Usage:
  mermaid-ascii [flags]

Flags:
  -a, --ascii                Don't use extended character set
  -p, --borderPadding int    Padding between text and border (default 1)
  -c, --coords               Show coordinates
      --diagnostics string   Diagnostics on stderr: text, one per line, or json, one object (default "text")
  -f, --file string          Mermaid, DOT or Graph::Easy file to parse (use '-' for stdin)
      --from string          Input syntax: mermaid, dot, graph-easy or auto (default "auto")
  -h, --help                 help for mermaid-ascii
      --layout string        Graph layout: classic or easy (default $MERMAID_ASCII_LAYOUT, else easy; DOT and Graph::Easy are always easy)
      --max-width string     Maximum graph width in terminal columns (positive number or auto)
  -x, --paddingX int         Horizontal space between nodes (default 5)
  -y, --paddingY int         Vertical space between nodes; the easy layout uses 3 unless given (default 5)
      --partial              Print the drawing even when an edge or label is missing from it (exit 4)
      --timeout float        Seconds the easy layout may take, 0 for no limit (default 10)
      --to string            Output: drawing, or dot to write a graph as DOT instead of drawing it (default "drawing")
  -v, --verbose              Verbose output
      --verify               Check the easy layout's drawing and report what is wrong in it (exit 2)


# And some ridiculous example
$ mermaid-ascii -f complex.mermaid
┌───┐     ┌───┐     ┌───┐     ┌───┐     ┌───┐     ┌───┐
│   │     │   │     │   │     │   │     │   │     │   │
│ A ├────►│ B ├──┬─►│ E ├──┬─►│ M ├──┬─►│ U ├──┬─►│ W │
│   │     │   │  │  │   │  │  │   │  │  │   │  │  │   │
└─┬─┘     └─┬─┘  │  └─┬─┘  │  └─┬─┘  │  └─┬─┘  │  └─┬─┘
  │         │    │    │    │    │    │    ▲    │    │  
  │         │    │    │    │    │    │    │    │    │  
  │    ┌────┘    ├────┘    │    ├────┘    ├────┼────┘  
  │    │         │         │    │         │    │       
  │    │         │         │    ▼         ▼    │       
  │    │  ┌───┐  │  ┌───┐  │  ┌─┴─┐     ┌───┐  │  ┌───┐
  │    │  │   │  │  │   │  │  │   │     │   │  │  │   │
  ├────┼─►│ C ├──┼─►│ F │  ├─►│ Q ├────►│ Y │◄─┼─►│ V │
  │    │  │   │  │  │   │  │  │   │     │   │  │  │   │
  │    │  └─┬─┘  │  └─┬─┘  │  └───┘     └───┘  │  └─┬─┘
  │    │    │    │    │    │                   │    ▲  
  │    │    │    │    │    │                   │    │  
  │    └────┼────┤    └────┤                   │    │  
  │         │    │         │                   │    │  
  │         ▼    │         │                   │    │  
  │       ┌─┴─┐  │  ┌───┐  │  ┌───┐     ┌───┐  │    │  
  │       │   │  │  │   │  │  │   │     │   │  │    │  
  └──────►│ D │  ├─►│ G │  ├─►│ L ├──┬─►│ T ├──┼────┤  
          │   │  │  │   │  │  │   │  │  │   │  │    │  
          └─┬─┘  │  └─┬─┘  │  └─┬─┘  │  └─┬─┘  │    │  
            │    │    │    │    │    │    ▲    │    │  
            │    │    │    │    │    │    │    │    │  
            │    │    ├────┼────┘    │    ├────┤    │  
            │    │    │    │         │    │    │    │  
            │    │    ▼    │         │    ▼    │    │  
            │    │  ┌─┴─┐  │  ┌───┐  │  ┌───┐  │    │  
            │    │  │   │  │  │   │  │  │   │  │    │  
            │    ├─►│ H │  ├─►│ J │  ├─►│ X │◄─┼────┤  
            │    │  │   │  │  │   │  │  │   │  │    │  
            │    │  └─┬─┘  │  └─┬─┘  │  └───┘  │    │  
            │    │    │    │    │    │         │    │  
            │    │    │    │    │    │         │    │  
            │    └────┼────┤    └────┤    ┌────┤    │  
            │         │    │         │    │    │    │  
            │         ▼    │         │    │    │    │  
            │       ┌─┴─┐  │  ┌───┐  │  ┌─┴─┐  │    │  
            │       │   │  │  │   │  │  │   │  │    │  
            └──────►│ I │  ├─►│ K │  ├─►│ R ├──┼────┘  
                    │   │  │  │   │  │  │   │  │       
                    └───┘  │  └─┬─┘  │  └───┘  │       
                           │    │    │         │       
                           │    │    │         │       
                           │    ├────┼────┬────┤       
                           │    │    │    │    │       
                           │    ▼    │    │    │       
                           │  ┌─┴─┐  │  ┌─┴─┐  │       
                           │  │   │  │  │   │  │       
                           ├─►│ N │  ├─►│ O │  │       
                           │  │   │  │  │   │  │       
                           │  └───┘  │  └─┬─┘  │       
                           │         │    │    │       
                           │         │    │    │       
                           ├────┬────┤    ├────┘       
                           │    │    │    │            
                           │    ▼    │    ▼            
                           │  ┌─┴─┐  │  ┌─┴─┐          
                           │  │   │  │  │   │          
                           └─►│ P │  └─►│ S │          
                              │   │     │   │          
                              └───┘     └───┘          

```

Colored output is also supported (given that your terminal supports it) using the `classDef` syntax:

```bash
graph LR
classDef example1 color:#ff0000
classDef example2 color:#00ff00
classDef example3 color:#0000ff
test1:::example1 --> test2
test2:::example2 --> test3:::example3
```

This results in the following graph:

![](docs/colored_graph.png)

## How it works

We parse a mermaid file into basic components in order to render a grid. The grid is used for mapping purposes, which is eventually converted to a drawing.
The grid looks a bit like this:

```
There are three grid-points per node, and one in-between nodes.
These coords don't have to be the same size, as long as they
can be used for pathing purposes where we convert them to drawing
coordinates.
This allows us to navigate edges between nodes, like the arrow in this
drawing taking the path [(2,1), (3,1), (3,5), (4,5)].
    0      1      2  3  4      5      6
    |      |      |  |  |      |      |
    v      v      v  v  v      v      v
                                       
0-> +-------------+     +-------------+
    |             |     |             |
1-> |  Some text  |---  |  Some text  |
    |             |  |  |             |
2-> +-------------+  |  +-------------+
                     |                 
3->                  |                 
                     |                 
4-> +-------------+  |  +-------------+
    |             |  |  |             |
5-> |  Some text  |  -->|  Some text  |
    |             |     |             |
6-> +-------------+     +-------------+
```

You can show these coords in your graph by enabling the `--coords` flag:

```bash
$ mermaid-ascii -f ./test.mermaid --coords
   01  23    45  67  89       0
   0123456789012345678901234567
0 0+---+     +---+   +--------+
  1|   |     |   |   |        |
1 2| A |-123>| B |-->|   D    |
  3|   |     |   |   |        |
2 4+---+     +---+   +--------+
  5  |         |          |
3 6  |         2          |
  7  |         v       123456
4 8  |       +---+        |
  9  |       |   |        |
510  ------->| C |<--------
 11          |   |
612          +---+
```

Note that with `--coords` enabled, the grid-coords shown show the starting location of the coord, not the center of the coord. This is why `(1,0)` is next to `(0,0)` instead of in the center of the `A` node.

## Supported Diagram Types

### Graphs / Flowcharts ✅
- [x] Graph directions (`graph LR` and `graph TD`)
- [x] Labelled edges (like `A -->|label| B`)
- [x] Multiple arrows on one line (like `A --> B --> C`)
- [x] `A & B` syntax
- [x] `classDef` and `class` for colored output
- [x] Prevent arrows overlapping nodes
- [x] `subgraph` layout, including edge-less declared members in distinct frames
- [ ] Shapes other than rectangles
- [ ] Diagonal arrows

### Sequence Diagrams ✅
- [x] Basic message syntax (`A->>B: message`)
- [x] Solid and dotted arrows, with or without an arrowhead (`->>`, `-->>`, `->`, `-->`)
- [x] Cross (`-x`, `--x`), async point (`-)`, `--)`) and bidirectional (`<<->>`, `<<-->>`) arrows
- [x] Central connections (`A ()->>() B`) on any arrow type
- [x] Participant names with spaces, dashes and equals (`cron job->>customer-notifier`)
- [x] Self-messages (`A->>A: think`)
- [x] Participant declarations (`participant Alice`)
- [x] Participant aliases (`participant A as Alice`)
- [x] Unicode support (emojis, CJK characters, etc.)
- [x] Both ASCII and Unicode rendering modes
- [x] `loop` and `opt` blocks (incl. nesting)
- [x] `autonumber`
- [x] Notes (`Note over A`, `Note over A,B`, `Note left of A`, `Note right of A`)
- [ ] Activation boxes
- [x] `alt`/`else` blocks (incl. multiple else, nesting)
- [x] `par`/`and`, `critical`/`option`, `break`, `rect` blocks

### Entity Relationship Diagrams ✅
- [x] Relationships with all crow's-foot cardinalities (`||--o{`, `}|..|{`, …)
- [x] Numeric (`1`, `0+`, `1+`) and word (`one or more`, `zero or one`, …) cardinalities
- [x] Identifying (solid) and non-identifying (dashed) relationships
- [x] Relationship labels, collision-free (one routing lane per relationship)
- [x] Entity attribute tables: type, name, keys (PK/FK/UK) and comments
- [x] Entity aliases (`CUSTOMER c {`, `CUSTOMER["Customer"]`)
- [x] Self-relationships (`EMPLOYEE ||--o{ EMPLOYEE : manages`)
- [x] Both ASCII and Unicode rendering modes
- [ ] `MD_PARENT` (`u--`) cardinality
- [ ] `style` / `classDef` styling directives (parsed and ignored)

## TODOs

The baseline components for Mermaid work, but there are a lot of things that are not supported yet. Here's a list of things that are not yet supported:

### Syntax support

- [x] Labelled edges (like `A -->|label| B`)
- [x] Graph directions like `graph LR` and `graph TD`
- [x] `classDef` and `class`
- [x] `A & B`
- [x] Multiple arrows on one line (like `A --> B --> C`)
- [x] `subgraph` layout, including edge-less declared members in distinct frames
- [ ] Shapes other than rectangles
- [ ] Whitespacing and comments

### Rendering

- [x] Prevent arrows overlapping nodes
- [ ] Diagonal arrows
- [ ] Place nodes in a more compact way
- [x] Limit graph output to terminal width with `--max-width`

### Sequence Diagram Improvements

- [ ] Activation boxes (activate/deactivate)
- [x] Notes (`Note over`/`left of`/`right of`)
- [x] `loop` and `opt` blocks
- [x] `alt`/`else` blocks
- [x] `par`, `critical`, `break`, and `rect` blocks

### General

- [ ] Support for more diagram types (class diagrams, state diagrams, etc.)
