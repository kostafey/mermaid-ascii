# The easy layout beside Graph::Easy

Written by `scripts/compare-graph-easy.sh`; do not edit. Every graph of the
corpora (DESIGN.md §12) drawn by Graph::Easy 0.76 (`as_boxart`,
`PERL_HASH_SEED=0`) and by `mermaid-ascii --layout easy`, both in Unicode.

- **t/in**: both read the same file in Graph::Easy's own notation. The
  easy layout ignores what places nodes by hand (`origin`, `offset`), the
  sides edges leave from (`start`, `end`), a flow per edge, shapes and
  colours, and rejects nodes of several cells (`[ A | B ]`).
- **t/in/dot**, **skill**: both read the same DOT file.
- **cases**: Graph::Easy reads the DOT twin, the easy layout the Mermaid
  file, at the width it asks for (`wide-lr`: 80 columns).

Width and height are those of the drawing without trailing blanks. Bends
are corners of edge lines, two for a self-loop. Crossings are crossing
cells. Lost edges are edges without a line: Graph::Easy drops them
without a word, the easy layout reports each one (exit 4).

## Totals

Over the 175 graphs both draw (669 edges):

| | Graph::Easy | easy |
|---|---|---|
| area, characters | 90050 | 76651 (85%) |
| bends | 307 | 325 |
| crossings | 23 | 9 |
| lost edges | 3 | 3 |

Not drawn by one of them:

| graph | Graph::Easy | easy |
|---|---|---|
| [t/in 0_empty_group](#tin-0_empty_group) | drawn | error: rejected: the graph has no nodes |
| [t/in 0_empty_groups](#tin-0_empty_groups) | drawn | error: syntax: line 1: an edge to a group is not supported: draw it to a node in the group (fixes: edge-to-node) |
| [t/in 25_autosplit_empty](#tin-25_autosplit_empty) | drawn | error: syntax: line 1: nodes of several cells, [ \| C \| ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:\| C \|) |
| [t/in 2_autosplit_empty](#tin-2_autosplit_empty) | drawn | error: syntax: line 1: nodes of several cells, [ Siegen \| Siegburg ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:Siegen \| Siegburg) |
| [t/in 2_autosplit_escaped](#tin-2_autosplit_escaped) | drawn | error: syntax: line 2: nodes of several cells, [ A \\| B \| C ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:A \\| B \| C) |
| [t/in 2_split_bug](#tin-2_split_bug) | drawn | error: syntax: line 1: nodes of several cells, [ Some [] \|\| Autosplit ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:Some [] \|\| Autosplit) |
| [t/in 3_autosplit_hang](#tin-3_autosplit_hang) | drawn | error: syntax: line 3: nodes of several cells, [ 2\|3 ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:2\|3) |
| [t/in 3_cluster](#tin-3_cluster) | drawn | error: syntax: line 2: nodes of several cells, [ Husum \| Schleswig \| Flensburg ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:Husum \| Schleswig \| Flensburg) |
| [t/in 3_split_attribute](#tin-3_split_attribute) | drawn | error: syntax: line 3: nodes of several cells, [ Some \|\| Autosplit \|\| Node ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:Some \|\| Autosplit \|\| Node) |
| [t/in 4_autosplit_class](#tin-4_autosplit_class) | drawn | error: syntax: line 6: nodes of several cells, [ A\|B ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:A\|B) |
| [t/in 4_autosplit_empty](#tin-4_autosplit_empty) | drawn | error: syntax: line 4: nodes of several cells, [ 2\| \|3 ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:2\| \|3) |
| [t/in 4_autosplit_offset](#tin-4_autosplit_offset) | drawn | error: syntax: line 2: nodes of several cells, [ 2\|3 ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:2\|3) |
| [t/in 4_autosplit_shape](#tin-4_autosplit_shape) | drawn | error: syntax: line 1: nodes of several cells, [ A\|B ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:A\|B) |
| [t/in 4_bug_basename](#tin-4_bug_basename) | drawn | error: syntax: line 1: nodes of several cells, [ a \| b \| c ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:a \| b \| c) |
| [t/in 4_endless_loop](#tin-4_endless_loop) | drawn | error: syntax: line 4: nodes of several cells, [ 3\|4 ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:3\|4) |
| [t/in 6_autosplit_class](#tin-6_autosplit_class) | drawn | error: syntax: line 7: nodes of several cells, [ A\|B\|C ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:A\|B\|C) |
| [t/in 6_empty_row](#tin-6_empty_row) | drawn | error: syntax: line 1: nodes of several cells, [ A\|\| \|\|B ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:A\|\| \|\|B) |
| [t/in 7_cluster](#tin-7_cluster) | drawn | error: syntax: line 2: nodes of several cells, [ A \| BCD \| E \| F \|\| G \| \| H ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:A \| BCD \| E \| F \|\| G \| \| H) |
| [t/in 8_basename](#tin-8_basename) | drawn | error: syntax: line 1: nodes of several cells, [ A\|B\|C ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:A\|B\|C) |
| [t/in 8_endless_loop](#tin-8_endless_loop) | drawn | error: syntax: line 6: nodes of several cells, [ 3\|4 ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:3\|4) |
| [t/in 9_cross](#tin-9_cross) | drawn | error: syntax: line 3: nodes of several cells, [ B\|I ], are not supported: write separate nodes, or \\| for a \| in the name (fixes: escape-pipe:B\|I) |
| [t/in/dot 0_empty](#tindot-0_empty) | drawn | error: rejected: the graph has no nodes |
| [t/in/dot 16_split](#tindot-16_split) | drawn | error: syntax: line 8: ports are not supported: write 0 instead of 0:f1 (fixes: drop-port:0) |
| [t/in/dot 2_square_bracket_in_attr](#tindot-2_square_bracket_in_attr) | drawn | error: syntax: line 2: HTML labels (label=<...>) are not supported: write a quoted label, with \n for a line break (fixes: plain-label) |
| [t/in/dot 3_empty_record](#tindot-3_empty_record) | drawn | error: syntax: line 2: record fields (\| { } < >) are not supported in node Compositor: write the fields as label lines with \n, or as separate nodes (fixes: plain-label:Compositor) |
| [t/in/dot 3_empty_record_LR](#tindot-3_empty_record_lr) | drawn | error: syntax: line 3: record fields (\| { } < >) are not supported in node Compositor: write the fields as label lines with \n, or as separate nodes (fixes: plain-label:Compositor) |
| [t/in/dot 3_output_lone](#tindot-3_output_lone) | drawn | error: syntax: line 3: ports are not supported: write c instead of c:w (fixes: drop-port:c) |
| [t/in/dot 4_compass](#tindot-4_compass) | drawn | error: syntax: line 8: ports are not supported: write bonn instead of bonn:S (fixes: drop-port:bonn) |
| [t/in/dot 4_html_like](#tindot-4_html_like) | drawn | error: syntax: line 5: HTML labels (label=<...>) are not supported: write a quoted label, with \n for a line break (fixes: plain-label) |
| [t/in/dot 4_record](#tindot-4_record) | drawn | error: syntax: line 6: ports are not supported: write node1 instead of node1:a1 (fixes: drop-port:node1) |
| [t/in/dot 5_scopes_uni](#tindot-5_scopes_uni) | drawn | error: syntax: line 2: -- in a digraph: write -> or make it a graph (fixes: use-edge-op:->, use-graph) |
| [t/in/dot 6_group_align](#tindot-6_group_align) | Graph::Easy fails: ' ( Left:  [ A ]  -> [ B ]) { align: left; } ( Right: [ C ] -> [ D ]) { align: right; } ( Center: [ E ] -> [ F ]) { align: center; }' not recognized by Graph::Easy::Parser::Graphviz at scripts/graph-easy-boxart.pl line 34. | error: syntax: line 1: unexpected character '(' |
| [t/in/dot 7_record](#tindot-7_record) | drawn | error: syntax: line 6: record fields (\| { } < >) are not supported in node a: write the fields as label lines with \n, or as separate nodes (fixes: plain-label:a) |
| [t/in/dot 9_tree](#tindot-9_tree) | drawn | error: syntax: line 6: ports are not supported: write node0 instead of node0:f0 (fixes: drop-port:node0) |

## To look at

The graphs where the easy drawing is more than 30% larger than
Graph::Easy's, or has more crossings.

| graph | Graph::Easy | easy | why |
|---|---|---|---|
| [t/in 10_repair](#tin-10_repair) | 61×51 | 74×42 | crossings 1 > 0 |
| [t/in 1_empty_group](#tin-1_empty_group) | 11×3 | 11×6 | 200% of the area |
| [t/in 2_group_no_border](#tin-2_group_no_border) | 23×6 | 27×7 | 136% of the area |
| [t/in 2_invisible_right](#tin-2_invisible_right) | 12×3 | 17×3 | 141% of the area |
| [t/in 3_edge_start](#tin-3_edge_start) | 15×6 | 15×9 | 150% of the area |
| [t/in 3_empty_group](#tin-3_empty_group) | 15×7 | 19×10 | 180% of the area |
| [t/in 3_list_attr](#tin-3_list_attr) | 49×3 | 29×9 | 177% of the area |
| [t/in 3_lists](#tin-3_lists) | 35×3 | 23×9 | 197% of the area |
| [t/in 4_endless_loop_2](#tin-4_endless_loop_2) | 15×6 | 15×9 | 150% of the area |
| [t/in 4_flow_chain](#tin-4_flow_chain) | 26×9 | 38×9 | 146% of the area |
| [t/in 5_flow](#tin-5_flow) | 41×9 | 56×9 | 136% of the area |
| [t/in 5_joint_bug2](#tin-5_joint_bug2) | 20×12 | 35×11 | 160% of the area |
| [t/in 5_long_edge_labels](#tin-5_long_edge_labels) | 45×8 | 70×8 | 155% of the area |
| [t/in 5_tree_joint](#tin-5_tree_joint) | 16×15 | 28×15 | 175% of the area |
| [t/in 6_chain_10_edges](#tin-6_chain_10_edges) | 82×17 | 57×19 | crossings 2 > 1 |
| [t/in 8_points](#tin-8_points) | 71×2 | 75×3 | 158% of the area |
| [t/in 9_flow_south](#tin-9_flow_south) | 48×9 | 83×9 | 172% of the area |
| [t/in/dot 2_linewidth](#tindot-2_linewidth) | 4×8 | 7×9 | 196% of the area |
| [cases nested-subgraphs](#cases-nested-subgraphs) | 35×47 | 38×57 | 131% of the area |
| [cases wide-lr](#cases-wide-lr) | 165×3 | 22×33 | 146% of the area |
| [skill cluster](#skill-cluster) | 15×26 | 27×26 | 180% of the area |

21 of 175 graphs.

## All graphs

| graph | size | bends | crossings | lost | size | bends | crossings | lost |
|---|---|---|---|---|---|---|---|---|
| | **Graph::Easy** | | | | **easy** | | | |
| [t/in 0_empty_group](#tin-0_empty_group) | 0×1 | 0 | 0 | 0 | — | — | — | — |
| [t/in 0_empty_groups](#tin-0_empty_groups) | 0×1 | 0 | 0 | 2 | — | — | — | — |
| [t/in 10_repair](#tin-10_repair) | 61×51 | 10 | 0 | 0 | 74×42 | 20 | 1 | 0 |
| [t/in 10borders](#tin-10borders) | 31×15 | 0 | 0 | 0 | 31×15 | 0 | 0 | 0 |
| [t/in 18_multiples](#tin-18_multiples) | 74×36 | 9 | 0 | 0 | 74×35 | 9 | 0 | 0 |
| [t/in 1_bidi_loop](#tin-1_bidi_loop) | 20×10 | 8 | 0 | 0 | 12×9 | 8 | 0 | 0 |
| [t/in 1_empty_group](#tin-1_empty_group) | 11×3 | 0 | 0 | 0 | 11×6 | 0 | 0 | 0 |
| [t/in 1_selfloop](#tin-1_selfloop) | 8×6 | 2 | 0 | 0 | 7×5 | 2 | 0 | 0 |
| [t/in 1_selfloop_2](#tin-1_selfloop_2) | 62×10 | 8 | 0 | 0 | 25×10 | 8 | 0 | 1 |
| [t/in 1_selfloop_label](#tin-1_selfloop_label) | 25×6 | 2 | 0 | 0 | 21×6 | 2 | 0 | 0 |
| [t/in 1_undirected_loop](#tin-1_undirected_loop) | 20×10 | 8 | 0 | 0 | 9×9 | 8 | 0 | 0 |
| [t/in 1node](#tin-1node) | 7×3 | 0 | 0 | 0 | 7×3 | 0 | 0 | 0 |
| [t/in 25_autosplit_empty](#tin-25_autosplit_empty) | 39×18 | 0 | 0 | 0 | — | — | — | — |
| [t/in 2_autolabel](#tin-2_autolabel) | 76×3 | 0 | 0 | 0 | 67×3 | 0 | 0 | 0 |
| [t/in 2_autosplit_empty](#tin-2_autosplit_empty) | 21×3 | 0 | 0 | 0 | — | — | — | — |
| [t/in 2_autosplit_escaped](#tin-2_autosplit_escaped) | 13×3 | 0 | 0 | 0 | — | — | — | — |
| [t/in 2_bidi_astar](#tin-2_bidi_astar) | 38×3 | 0 | 0 | 0 | 31×3 | 0 | 0 | 0 |
| [t/in 2_bidi_endpoint](#tin-2_bidi_endpoint) | 38×3 | 0 | 0 | 0 | 31×3 | 0 | 0 | 0 |
| [t/in 2_class](#tin-2_class) | 15×3 | 0 | 0 | 0 | 15×3 | 0 | 0 | 0 |
| [t/in 2_classes](#tin-2_classes) | 24×3 | 0 | 0 | 0 | 21×3 | 0 | 0 | 0 |
| [t/in 2_cluster](#tin-2_cluster) | 26×3 | 0 | 0 | 0 | 26×3 | 0 | 0 | 0 |
| [t/in 2_cluster_2](#tin-2_cluster_2) | 26×6 | 0 | 0 | 0 | 26×5 | 2 | 0 | 0 |
| [t/in 2_cluster_3](#tin-2_cluster_3) | 26×9 | 2 | 0 | 0 | 26×7 | 4 | 0 | 0 |
| [t/in 2_dot](#tin-2_dot) | 31×6 | 0 | 0 | 0 | 31×5 | 0 | 0 | 0 |
| [t/in 2_dot_dot_dash](#tin-2_dot_dot_dash) | 29×6 | 0 | 0 | 0 | 28×6 | 0 | 0 | 0 |
| [t/in 2_edges](#tin-2_edges) | 19×6 | 2 | 0 | 0 | 19×5 | 2 | 0 | 0 |
| [t/in 2_flow](#tin-2_flow) | 22×6 | 2 | 0 | 0 | 22×3 | 0 | 0 | 0 |
| [t/in 2_graph_label](#tin-2_graph_label) | 29×6 | 0 | 0 | 0 | 29×5 | 0 | 0 | 0 |
| [t/in 2_group](#tin-2_group) | 27×9 | 0 | 0 | 0 | 27×7 | 0 | 0 | 0 |
| [t/in 2_group_labelpos](#tin-2_group_labelpos) | 37×8 | 0 | 0 | 0 | 37×7 | 0 | 0 | 0 |
| [t/in 2_group_multicell](#tin-2_group_multicell) | 42×10 | 0 | 0 | 0 | 40×8 | 0 | 0 | 0 |
| [t/in 2_group_no_border](#tin-2_group_no_border) | 23×6 | 0 | 0 | 0 | 27×7 | 0 | 0 | 0 |
| [t/in 2_invisible_left](#tin-2_invisible_left) | 18×3 | 0 | 0 | 0 | 19×3 | 0 | 0 | 0 |
| [t/in 2_invisible_right](#tin-2_invisible_right) | 12×3 | 0 | 0 | 0 | 17×3 | 0 | 0 | 0 |
| [t/in 2_label](#tin-2_label) | 15×3 | 0 | 0 | 0 | 15×3 | 0 | 0 | 0 |
| [t/in 2_label_align](#tin-2_label_align) | 39×6 | 0 | 0 | 0 | 36×7 | 0 | 0 | 0 |
| [t/in 2_list_attr](#tin-2_list_attr) | 10×6 | 0 | 0 | 0 | 10×6 | 0 | 0 | 0 |
| [t/in 2_long_labels](#tin-2_long_labels) | 23×6 | 0 | 0 | 0 | 20×7 | 0 | 0 | 0 |
| [t/in 2_newlines](#tin-2_newlines) | 25×4 | 0 | 0 | 0 | 25×4 | 0 | 0 | 0 |
| [t/in 2_selfloop](#tin-2_selfloop) | 62×13 | 6 | 0 | 0 | 25×13 | 6 | 0 | 1 |
| [t/in 2_selfloop_flow_down](#tin-2_selfloop_flow_down) | 45×11 | 4 | 0 | 0 | 25×13 | 6 | 0 | 0 |
| [t/in 2_split_bug](#tin-2_split_bug) | 13×5 | 0 | 0 | 0 | — | — | — | — |
| [t/in 2_wrap](#tin-2_wrap) | 43×7 | 0 | 0 | 0 | 91×4 | 0 | 0 | 0 |
| [t/in 2_zeros](#tin-2_zeros) | 16×6 | 2 | 0 | 0 | 15×6 | 2 | 0 | 0 |
| [t/in 2nodes](#tin-2nodes) | 19×3 | 0 | 0 | 0 | 19×3 | 0 | 0 | 0 |
| [t/in 3_autosplit_hang](#tin-3_autosplit_hang) | 19×3 | 0 | 0 | 0 | — | — | — | — |
| [t/in 3_bend_bug](#tin-3_bend_bug) | 26×9 | 1 | 0 | 0 | 28×6 | 0 | 0 | 0 |
| [t/in 3_cache_bug](#tin-3_cache_bug) | 24×14 | 1 | 0 | 0 | 28×9 | 1 | 0 | 0 |
| [t/in 3_cluster](#tin-3_cluster) | 33×3 | 0 | 0 | 0 | — | — | — | — |
| [t/in 3_colors](#tin-3_colors) | 39×3 | 0 | 0 | 0 | 39×3 | 0 | 0 | 0 |
| [t/in 3_corrupt](#tin-3_corrupt) | 30×3 | 0 | 0 | 0 | 30×3 | 0 | 0 | 0 |
| [t/in 3_edge_labels_from_class](#tin-3_edge_labels_from_class) | 35×3 | 0 | 0 | 0 | 29×3 | 0 | 0 | 0 |
| [t/in 3_edge_repair](#tin-3_edge_repair) | 44×13 | 4 | 0 | 0 | 44×9 | 1 | 0 | 0 |
| [t/in 3_edge_start](#tin-3_edge_start) | 15×6 | 0 | 0 | 0 | 15×9 | 0 | 0 | 0 |
| [t/in 3_empty_group](#tin-3_empty_group) | 15×7 | 0 | 0 | 0 | 19×10 | 0 | 0 | 0 |
| [t/in 3_flow](#tin-3_flow) | 31×9 | 0 | 0 | 0 | 13×15 | 0 | 0 | 0 |
| [t/in 3_group_align_center](#tin-3_group_align_center) | 48×9 | 0 | 0 | 0 | 49×11 | 0 | 0 | 0 |
| [t/in 3_inherit](#tin-3_inherit) | 14×15 | 0 | 0 | 0 | 14×15 | 0 | 0 | 0 |
| [t/in 3_invisible_both](#tin-3_invisible_both) | 20×3 | 0 | 0 | 0 | 26×3 | 0 | 0 | 0 |
| [t/in 3_joining](#tin-3_joining) | 18×16 | 4 | 0 | 0 | 18×11 | 4 | 0 | 0 |
| [t/in 3_joint](#tin-3_joint) | 33×9 | 1 | 0 | 0 | 27×9 | 1 | 0 | 0 |
| [t/in 3_joint_short](#tin-3_joint_short) | 15×11 | 2 | 0 | 0 | 15×9 | 1 | 0 | 0 |
| [t/in 3_list_attr](#tin-3_list_attr) | 49×3 | 0 | 0 | 0 | 29×9 | 1 | 0 | 0 |
| [t/in 3_lists](#tin-3_lists) | 35×3 | 0 | 0 | 0 | 23×9 | 1 | 0 | 0 |
| [t/in 3_nodes_5_edges](#tin-3_nodes_5_edges) | 55×12 | 5 | 0 | 0 | 52×11 | 5 | 0 | 0 |
| [t/in 3_selfloop](#tin-3_selfloop) | 48×6 | 2 | 0 | 0 | 44×6 | 2 | 0 | 0 |
| [t/in 3_selfloop_flip](#tin-3_selfloop_flip) | 44×6 | 2 | 0 | 0 | 32×9 | 4 | 0 | 0 |
| [t/in 3_selfloop_flow_down](#tin-3_selfloop_flow_down) | 28×17 | 2 | 0 | 0 | 21×17 | 4 | 0 | 0 |
| [t/in 3_selfloop_flow_left](#tin-3_selfloop_flow_left) | 48×5 | 2 | 0 | 0 | 46×5 | 2 | 0 | 0 |
| [t/in 3_selfloop_flow_up](#tin-3_selfloop_flow_up) | 30×17 | 2 | 0 | 0 | 21×17 | 4 | 0 | 0 |
| [t/in 3_split_attribute](#tin-3_split_attribute) | 13×7 | 0 | 0 | 0 | — | — | — | — |
| [t/in 3nodes](#tin-3nodes) | 33×3 | 0 | 0 | 0 | 33×3 | 0 | 0 | 0 |
| [t/in 4_2x2nodes](#tin-4_2x2nodes) | 28×6 | 0 | 0 | 0 | 28×6 | 0 | 0 | 0 |
| [t/in 4_att](#tin-4_att) | 24×7 | 0 | 0 | 0 | 24×7 | 0 | 0 | 0 |
| [t/in 4_autosplit_class](#tin-4_autosplit_class) | 9×6 | 0 | 0 | 0 | — | — | — | — |
| [t/in 4_autosplit_empty](#tin-4_autosplit_empty) | 19×6 | 2 | 0 | 0 | — | — | — | — |
| [t/in 4_autosplit_offset](#tin-4_autosplit_offset) | 30×6 | 1 | 0 | 0 | — | — | — | — |
| [t/in 4_autosplit_shape](#tin-4_autosplit_shape) | 9×6 | 0 | 0 | 0 | — | — | — | — |
| [t/in 4_bend_bug](#tin-4_bend_bug) | 28×9 | 2 | 0 | 0 | 28×9 | 0 | 0 | 0 |
| [t/in 4_bug_basename](#tin-4_bug_basename) | 25×8 | 4 | 0 | 0 | — | — | — | — |
| [t/in 4_bug_joint_2](#tin-4_bug_joint_2) | 16×22 | 2 | 0 | 0 | 25×9 | 1 | 0 | 0 |
| [t/in 4_collapse](#tin-4_collapse) | 40×6 | 0 | 0 | 0 | 37×6 | 0 | 0 | 0 |
| [t/in 4_comma](#tin-4_comma) | 25×9 | 0 | 0 | 0 | 25×9 | 1 | 0 | 0 |
| [t/in 4_cross](#tin-4_cross) | 25×15 | 0 | 1 | 0 | 15×6 | 0 | 0 | 0 |
| [t/in 4_cross_inv](#tin-4_cross_inv) | 25×15 | 0 | 1 | 0 | 15×6 | 0 | 0 | 0 |
| [t/in 4_cross_split](#tin-4_cross_split) | 36×24 | 0 | 1 | 0 | 19×13 | 0 | 0 | 0 |
| [t/in 4_cross_split_hor](#tin-4_cross_split_hor) | 36×24 | 0 | 1 | 0 | 19×13 | 0 | 0 | 0 |
| [t/in 4_edge_cross](#tin-4_edge_cross) | 39×11 | 6 | 1 | 0 | 41×9 | 7 | 0 | 0 |
| [t/in 4_edge_labels](#tin-4_edge_labels) | 47×12 | 2 | 0 | 0 | 41×12 | 2 | 0 | 0 |
| [t/in 4_edge_types](#tin-4_edge_types) | 47×6 | 0 | 0 | 0 | 44×6 | 0 | 0 | 0 |
| [t/in 4_endless_loop](#tin-4_endless_loop) | 15×6 | 0 | 0 | 0 | — | — | — | — |
| [t/in 4_endless_loop_2](#tin-4_endless_loop_2) | 15×6 | 0 | 0 | 0 | 15×9 | 0 | 0 | 0 |
| [t/in 4_flow](#tin-4_flow) | 51×9 | 0 | 0 | 0 | 51×9 | 0 | 0 | 0 |
| [t/in 4_flow_chain](#tin-4_flow_chain) | 26×9 | 0 | 0 | 0 | 38×9 | 0 | 0 | 0 |
| [t/in 4_invisible](#tin-4_invisible) | 47×6 | 2 | 0 | 0 | 72×5 | 2 | 0 | 0 |
| [t/in 4_joint](#tin-4_joint) | 15×11 | 2 | 0 | 0 | 19×9 | 1 | 0 | 0 |
| [t/in 4_joint_bug_flags](#tin-4_joint_bug_flags) | 16×22 | 2 | 0 | 0 | 25×9 | 0 | 0 | 0 |
| [t/in 4_list_attr](#tin-4_list_attr) | 78×6 | 2 | 0 | 0 | 38×11 | 5 | 0 | 0 |
| [t/in 4_lists](#tin-4_lists) | 53×6 | 2 | 0 | 0 | 28×11 | 5 | 0 | 0 |
| [t/in 4_minlen](#tin-4_minlen) | 53×12 | 0 | 0 | 0 | 43×9 | 0 | 0 | 0 |
| [t/in 4_near](#tin-4_near) | 37×9 | 0 | 0 | 0 | 38×9 | 1 | 0 | 0 |
| [t/in 4_node_edge](#tin-4_node_edge) | 36×3 | 0 | 0 | 0 | 37×3 | 0 | 0 | 0 |
| [t/in 4_nodes_5_edges](#tin-4_nodes_5_edges) | 70×8 | 4 | 0 | 0 | 70×7 | 4 | 0 | 0 |
| [t/in 4_nodes_6_edges](#tin-4_nodes_6_edges) | 75×11 | 7 | 0 | 0 | 72×9 | 7 | 0 | 0 |
| [t/in 4_nodes_edge](#tin-4_nodes_edge) | 28×9 | 0 | 0 | 0 | 28×9 | 1 | 0 | 0 |
| [t/in 4groups](#tin-4groups) | 36×16 | 0 | 0 | 0 | 32×19 | 0 | 0 | 0 |
| [t/in 4groups_class](#tin-4groups_class) | 36×16 | 0 | 0 | 0 | 32×19 | 0 | 0 | 0 |
| [t/in 4nodes](#tin-4nodes) | 44×9 | 0 | 0 | 0 | 44×9 | 0 | 0 | 0 |
| [t/in 5_a-star_bug](#tin-5_a-star_bug) | 24×9 | 1 | 0 | 0 | 15×12 | 0 | 0 | 0 |
| [t/in 5_arrow_styles](#tin-5_arrow_styles) | 44×18 | 6 | 0 | 0 | 50×13 | 7 | 0 | 0 |
| [t/in 5_flow](#tin-5_flow) | 41×9 | 0 | 0 | 0 | 56×9 | 0 | 0 | 0 |
| [t/in 5_group_repair](#tin-5_group_repair) | 51×18 | 0 | 0 | 0 | 61×17 | 3 | 0 | 0 |
| [t/in 5_group_split](#tin-5_group_split) | 54×19 | 2 | 0 | 0 | 71×11 | 2 | 0 | 0 |
| [t/in 5_joint](#tin-5_joint) | 43×17 | 2 | 0 | 0 | 44×11 | 2 | 0 | 0 |
| [t/in 5_joint_bug2](#tin-5_joint_bug2) | 20×12 | 2 | 0 | 0 | 35×11 | 3 | 0 | 0 |
| [t/in 5_joint_label](#tin-5_joint_label) | 50×21 | 1 | 0 | 0 | 49×15 | 1 | 0 | 0 |
| [t/in 5_long_edge_labels](#tin-5_long_edge_labels) | 45×8 | 4 | 0 | 0 | 70×8 | 4 | 0 | 0 |
| [t/in 5_multicell](#tin-5_multicell) | 45×17 | 0 | 0 | 0 | 43×15 | 0 | 0 | 0 |
| [t/in 5_offsets](#tin-5_offsets) | 35×12 | 3 | 0 | 0 | 45×3 | 0 | 0 | 0 |
| [t/in 5_offsets_2](#tin-5_offsets_2) | 35×12 | 6 | 0 | 0 | 28×17 | 7 | 0 | 0 |
| [t/in 5_rounded](#tin-5_rounded) | 79×4 | 0 | 0 | 0 | 79×4 | 0 | 0 | 0 |
| [t/in 5_tree_joint](#tin-5_tree_joint) | 16×15 | 1 | 0 | 0 | 28×15 | 0 | 0 | 0 |
| [t/in 6_autosplit_class](#tin-6_autosplit_class) | 29×9 | 0 | 0 | 0 | — | — | — | — |
| [t/in 6_chain_10_edges](#tin-6_chain_10_edges) | 82×17 | 9 | 1 | 0 | 57×19 | 13 | 2 | 0 |
| [t/in 6_chained](#tin-6_chained) | 69×12 | 3 | 0 | 0 | 69×11 | 3 | 0 | 0 |
| [t/in 6_empty_row](#tin-6_empty_row) | 15×7 | 0 | 0 | 0 | — | — | — | — |
| [t/in 6_fanout](#tin-6_fanout) | 61×12 | 1 | 0 | 0 | 58×15 | 0 | 0 | 0 |
| [t/in 6_group_align](#tin-6_group_align) | 28×24 | 0 | 0 | 0 | 19×21 | 0 | 0 | 0 |
| [t/in 6_joint](#tin-6_joint) | 44×21 | 1 | 0 | 0 | 42×21 | 1 | 0 | 0 |
| [t/in 6_multicell](#tin-6_multicell) | 50×15 | 5 | 0 | 0 | 45×11 | 6 | 0 | 0 |
| [t/in 6_multicell_offset](#tin-6_multicell_offset) | 28×18 | 0 | 0 | 0 | 18×18 | 0 | 0 | 0 |
| [t/in 6_nested_groups](#tin-6_nested_groups) | 23×24 | 0 | 0 | 0 | 23×27 | 0 | 0 | 0 |
| [t/in 6_ranks](#tin-6_ranks) | 25×15 | 4 | 0 | 0 | 45×9 | 1 | 0 | 0 |
| [t/in 6_split_join_loop](#tin-6_split_join_loop) | 56×12 | 4 | 0 | 0 | 35×11 | 2 | 0 | 0 |
| [t/in 7_cluster](#tin-7_cluster) | 19×5 | 0 | 0 | 0 | — | — | — | — |
| [t/in 7_star](#tin-7_star) | 43×18 | 0 | 0 | 0 | 45×21 | 0 | 0 | 0 |
| [t/in 7_tree](#tin-7_tree) | 28×21 | 2 | 0 | 0 | 41×15 | 0 | 0 | 0 |
| [t/in 8_align](#tin-8_align) | 71×21 | 0 | 0 | 0 | 62×21 | 0 | 0 | 0 |
| [t/in 8_basename](#tin-8_basename) | 14×18 | 0 | 0 | 0 | — | — | — | — |
| [t/in 8_chain](#tin-8_chain) | 88×15 | 0 | 0 | 0 | 88×15 | 0 | 0 | 0 |
| [t/in 8_endless_loop](#tin-8_endless_loop) | 25×12 | 2 | 0 | 0 | — | — | — | — |
| [t/in 8_flow](#tin-8_flow) | 53×21 | 0 | 0 | 0 | 132×3 | 0 | 0 | 0 |
| [t/in 8_invisible](#tin-8_invisible) | 76×25 | 7 | 0 | 0 | 87×13 | 0 | 0 | 0 |
| [t/in 8_labels](#tin-8_labels) | 76×25 | 7 | 0 | 0 | 87×15 | 4 | 0 | 0 |
| [t/in 8_optimize_bend](#tin-8_optimize_bend) | 72×19 | 5 | 1 | 1 | 80×16 | 1 | 0 | 0 |
| [t/in 8_points](#tin-8_points) | 71×2 | 0 | 0 | 0 | 75×3 | 0 | 0 | 0 |
| [t/in 9_chain](#tin-9_chain) | 89×15 | 0 | 0 | 0 | 89×15 | 0 | 0 | 0 |
| [t/in 9_cross](#tin-9_cross) | 48×15 | 8 | 1 | 1 | — | — | — | — |
| [t/in 9_flow_south](#tin-9_flow_south) | 48×9 | 0 | 0 | 0 | 83×9 | 0 | 0 | 0 |
| [t/in/dot 0_empty](#tindot-0_empty) | 0×1 | 0 | 0 | 0 | — | — | — | — |
| [t/in/dot 10_numbers](#tindot-10_numbers) | 14×45 | 0 | 0 | 0 | 14×45 | 0 | 0 | 0 |
| [t/in/dot 16_split](#tindot-16_split) | 31×24 | 4 | 0 | 0 | — | — | — | — |
| [t/in/dot 2_bool](#tindot-2_bool) | 10×9 | 0 | 0 | 0 | 10×9 | 0 | 0 | 0 |
| [t/in/dot 2_comment_inside_attr](#tindot-2_comment_inside_attr) | 5×9 | 0 | 0 | 0 | 5×9 | 0 | 0 | 0 |
| [t/in/dot 2_graph_label_bottom](#tindot-2_graph_label_bottom) | 16×11 | 0 | 0 | 0 | 15×11 | 0 | 0 | 0 |
| [t/in/dot 2_group_labelloc](#tindot-2_group_labelloc) | 19×14 | 0 | 0 | 0 | 19×13 | 0 | 0 | 0 |
| [t/in/dot 2_ignore](#tindot-2_ignore) | 9×9 | 0 | 0 | 0 | 9×9 | 0 | 0 | 0 |
| [t/in/dot 2_linewidth](#tindot-2_linewidth) | 4×8 | 0 | 0 | 0 | 7×9 | 0 | 0 | 0 |
| [t/in/dot 2_no_spaces](#tindot-2_no_spaces) | 10×9 | 0 | 0 | 0 | 10×9 | 0 | 0 | 0 |
| [t/in/dot 2_nospace](#tindot-2_nospace) | 11×9 | 0 | 0 | 0 | 11×9 | 0 | 0 | 0 |
| [t/in/dot 2_ports](#tindot-2_ports) | 17×9 | 4 | 0 | 0 | 9×9 | 0 | 0 | 0 |
| [t/in/dot 2_setlinewidth](#tindot-2_setlinewidth) | 10×9 | 0 | 0 | 0 | 10×9 | 0 | 0 | 0 |
| [t/in/dot 2_square_bracket_in_attr](#tindot-2_square_bracket_in_attr) | 5×9 | 0 | 0 | 0 | — | — | — | — |
| [t/in/dot 2_strict](#tindot-2_strict) | 15×9 | 0 | 0 | 0 | 15×9 | 0 | 0 | 0 |
| [t/in/dot 3_colors](#tindot-3_colors) | 15×20 | 0 | 0 | 0 | 12×19 | 1 | 0 | 0 |
| [t/in/dot 3_empty_record](#tindot-3_empty_record) | 29×3 | 0 | 0 | 0 | — | — | — | — |
| [t/in/dot 3_empty_record_LR](#tindot-3_empty_record_lr) | 14×7 | 0 | 0 | 0 | — | — | — | — |
| [t/in/dot 3_graph_label_long](#tindot-3_graph_label_long) | 25×17 | 0 | 0 | 0 | 24×17 | 0 | 0 | 0 |
| [t/in/dot 3_ids](#tindot-3_ids) | 8×12 | 0 | 0 | 0 | 8×12 | 0 | 0 | 0 |
| [t/in/dot 3_invis](#tindot-3_invis) | 5×15 | 0 | 0 | 0 | 5×15 | 0 | 0 | 0 |
| [t/in/dot 3_node_label](#tindot-3_node_label) | 23×15 | 0 | 0 | 0 | 21×14 | 0 | 0 | 0 |
| [t/in/dot 3_output_lone](#tindot-3_output_lone) | 5×12 | 0 | 0 | 0 | — | — | — | — |
| [t/in/dot 4_cluster_labeljust](#tindot-4_cluster_labeljust) | 27×28 | 0 | 0 | 0 | 55×13 | 0 | 0 | 0 |
| [t/in/dot 4_compass](#tindot-4_compass) | 27×9 | 4 | 0 | 0 | — | — | — | — |
| [t/in/dot 4_html_like](#tindot-4_html_like) | 5×12 | 0 | 0 | 0 | — | — | — | — |
| [t/in/dot 4_record](#tindot-4_record) | 26×9 | 0 | 0 | 0 | — | — | — | — |
| [t/in/dot 4_strings](#tindot-4_strings) | 18×18 | 0 | 0 | 0 | 20×18 | 0 | 0 | 0 |
| [t/in/dot 4_uppercase](#tindot-4_uppercase) | 16×23 | 0 | 0 | 0 | 9×22 | 0 | 0 | 0 |
| [t/in/dot 5_scope_atr](#tindot-5_scope_atr) | 13×17 | 0 | 0 | 0 | 25×11 | 2 | 0 | 0 |
| [t/in/dot 5_scopes](#tindot-5_scopes) | 25×15 | 2 | 0 | 0 | 25×11 | 2 | 0 | 0 |
| [t/in/dot 5_scopes_chain](#tindot-5_scopes_chain) | 25×15 | 2 | 0 | 0 | 25×11 | 2 | 0 | 0 |
| [t/in/dot 5_scopes_uni](#tindot-5_scopes_uni) | 25×15 | 2 | 0 | 0 | — | — | — | — |
| [t/in/dot 6_2_cluster](#tindot-6_2_cluster) | 27×43 | 4 | 0 | 0 | 17×41 | 6 | 0 | 0 |
| [t/in/dot 6_comments](#tindot-6_comments) | 56×15 | 4 | 0 | 0 | 56×17 | 5 | 0 | 0 |
| [t/in/dot 6_group_align](#tindot-6_group_align) | — | — | — | — | — | — | — | — |
| [t/in/dot 7_record](#tindot-7_record) | 36×12 | 0 | 0 | 0 | — | — | — | — |
| [t/in/dot 9_back](#tindot-9_back) | 57×9 | 1 | 0 | 0 | 67×9 | 1 | 0 | 0 |
| [t/in/dot 9_edge_styles](#tindot-9_edge_styles) | 15×27 | 0 | 0 | 0 | 15×27 | 0 | 0 | 0 |
| [t/in/dot 9_stacking](#tindot-9_stacking) | 77×9 | 1 | 0 | 0 | 67×9 | 1 | 0 | 0 |
| [t/in/dot 9_tree](#tindot-9_tree) | 24×15 | 1 | 0 | 0 | — | — | — | — |
| [cases back-edges-2](#cases-back-edges-2) | 36×21 | 4 | 0 | 0 | 25×21 | 4 | 0 | 0 |
| [cases back-edges-3](#cases-back-edges-3) | 50×21 | 6 | 0 | 0 | 32×21 | 6 | 0 | 0 |
| [cases back-edges-5](#cases-back-edges-5) | 40×30 | 11 | 0 | 0 | 24×30 | 11 | 0 | 0 |
| [cases branching-3](#cases-branching-3) | 76×15 | 0 | 0 | 0 | 70×15 | 0 | 0 | 0 |
| [cases branching-4](#cases-branching-4) | 54×27 | 1 | 0 | 0 | 50×24 | 3 | 0 | 0 |
| [cases chain-15](#cases-chain-15) | 7×87 | 0 | 0 | 0 | 7×87 | 0 | 0 | 0 |
| [cases crossing](#cases-crossing) | 33×21 | 1 | 1 | 0 | 33×15 | 5 | 1 | 0 |
| [cases cyrillic](#cases-cyrillic) | 56×26 | 2 | 0 | 0 | 53×26 | 3 | 0 | 0 |
| [cases dense-self-loops](#cases-dense-self-loops) | 51×38 | 19 | 5 | 1 | 29×37 | 18 | 3 | 1 |
| [cases fan-in-diamond](#cases-fan-in-diamond) | 55×21 | 1 | 0 | 0 | 54×21 | 2 | 0 | 0 |
| [cases nested-subgraphs](#cases-nested-subgraphs) | 35×47 | 1 | 0 | 0 | 38×57 | 7 | 0 | 0 |
| [cases packages](#cases-packages) | 110×45 | 15 | 7 | 1 | 101×27 | 12 | 1 | 0 |
| [cases same-rank](#cases-same-rank) | 40×15 | 2 | 0 | 0 | 35×21 | 2 | 0 | 0 |
| [cases state-machine](#cases-state-machine) | 70×17 | 13 | 1 | 0 | 47×17 | 11 | 0 | 0 |
| [cases wide-lr](#cases-wide-lr) | 165×3 | 0 | 0 | 0 | 22×33 | 0 | 0 | 0 |
| [skill cluster](#skill-cluster) | 15×26 | 0 | 0 | 0 | 27×26 | 2 | 0 | 0 |
| [skill deps](#skill-deps) | 34×27 | 7 | 2 | 0 | 27×29 | 8 | 1 | 0 |
| [skill request](#skill-request) | 40×9 | 0 | 0 | 0 | 29×9 | 0 | 0 | 0 |
| [skill states](#skill-states) | 30×15 | 4 | 0 | 0 | 21×15 | 4 | 0 | 0 |

## Drawings

Graph::Easy on the left (or above), the easy layout on the right (or below).

<a id="tin-0_empty_group"></a>
### t/in 0_empty_group

```text
      (easy: error: rejected: the graph has no nodes)
```

<a id="tin-0_empty_groups"></a>
### t/in 0_empty_groups

```text
      (easy: error: syntax: line 1: an edge to a group is not supported: draw it to a node in the group (fixes: edge-to-node))
```

<a id="tin-10_repair"></a>
### t/in 10_repair

To look at: crossings 1 > 0.

```text
                                                                       ┌──────────────────────────────────────────────────────┐
                        ┌─────────────────────┐                        │                                                      │
                        │                     │                    ┌───┴────┐         ┌─ DMZ: ────────────────────────────────│───────┐
┌−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−┐         │                    │ Check  │         │                                       │       │
╎ DMZ1:                             ╎         │                    └────────┘         │                                       │       │
╎                                   ╎         ∨                        ▲              │                                       │       │
╎ ┌─────────┐         ┌───────────┐ ╎       ┌──────────┐               └────────────────────┐                                 │       │
╎ │ 1Server │ <────── │           │ ╎ ──>   │  1Check  │   ─┐                         │     │                                 ▼       │
╎ └─────────┘         │           │ ╎       └──────────┘    │          ┌────────┐     │ ┌───┴────┐     ┌───────────┐     ┌──────────┐ │
╎   ∧                 │           │ ╎         │             │          │        │     │ │ Proxy  ├────►│ Database  ├────►│ Backend  │ │
╎   └──────────────── │           │ ╎         │             │          │        │     │ └───┬────┘     └───────────┘     └──────────┘ │
╎                     │  1Proxy   │ ╎         │             │          │        │     │     │                                         │
╎                     │           │  −−−−−−┐  │             │      ┌───┤ 1Check │     │     │                                         │
└−−−−−−−−−−−−−−−−−−−  │           │        ╎  │             │      │   │        │     │     ▼                                         │
                    ╎ │           │        ╎  │             │      │   │        │     │ ┌────────┐                                    │
                    ╎ │           │ ───┐   ╎  │             │      │ ┌─┤        │◄─┐  │ │ Server │                                    │
                    ╎ └───────────┘    │   ╎  │             │      │ │ └────────┘  │  │ └────────┘                                    │
                    ╎   │              │   ╎  │             │      │ │     ▲       │  │                                               │
                    ╎   │              │   ╎  │             │      │ │     │       │  └───────────────────────────────────────────────┘
                    ╎   │              │   ╎  ∨             │      │ │     │       │
             ┌−−−−−−    │              │    −−−−−−−−−−−−−┐  │      │ │     └───────┼──┐
             ╎          ∨              │                 ╎  │      │ │             │  │
             ╎        ┌───────────┐    │    ┌──────────┐ ╎  │      │ │ ┌─ DMZ1: ───│──│─────────────────────────────────────────────────────┐
             ╎   ┌─── │ 1Database │ <──┘    │          │ ╎ <┘      │ │ │           │  │                                                     │
             ╎   │    └───────────┘         │          │ ╎         │ │ │           │  │                         ┌────────────────┐          │
             ╎   │      │                   │          │ ╎         │ │ │           │  │                         │                ▼          │
             ╎   │      └─────────────────> │ 1Backend │ ╎         │ │ │           │ ┌┴─────────────┐     ┌─────┴─────┐     ┌──────────┐    │
             ╎   │                          │          │ ╎         │ │ │           └─┤              ├────►│ 1Database ├────►│          │    │
             ╎   │                          │          │ ╎         │ │ │             │              │     └───────────┘     │          │    │
             ╎   └────────────────────────> │          │ ╎         │ │ │             │              │           ▲           │          │    │
             ╎                              └──────────┘ ╎         │ │ │             │    1Proxy    ├───────────┘           │ 1Backend │    │
             ╎                                           ╎         │ │ │             │              │                       │          │    │
             └−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−┘         │ │ │             │              │     ┌───────────┐     │          │    │
┌−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−┐                              │ │ │             │              ├────►│  1Server  │     │          │◄─┐ │
╎ DMZ:                              ╎                              │ │ │             └─────────┬────┘     └───────────┘     └──────────┘  │ │
╎                                   ╎                              │ │ │                       │                ▲                ▲        │ │
╎ ┌─────────┐         ┌───────────┐ ╎       ┌──────────┐           │ │ │                       └────────────────┘                │        │ │
╎ │ Server  │ <────── │   Proxy   │ ╎ ──>   │  Check   │           │ │ │                                                         │        │ │
╎ └─────────┘         └───────────┘ ╎       └──────────┘           │ └───────────────────────────────────────────────────────────┘        │ │
╎                       │           ╎                              └──────────────────────────────────────────────────────────────────────┘ │
└−−−−−−−−−−−−−−−−−−−    │           ╎                                  │                                                                    │
                    ╎   │           ╎         │                        └────────────────────────────────────────────────────────────────────┘
                    ╎   │           ╎         │
                    ╎   │           ╎         ∨
                    ╎   │            −−−−−−−−−−−−−−−−−−−−┐
                    ╎   ∨                                ╎
                    ╎ ┌───────────┐         ┌──────────┐ ╎
                    ╎ │ Database  │ ──────> │ Backend  │ ╎
                    ╎ └───────────┘         └──────────┘ ╎
                    ╎                                    ╎
                    └−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−┘
```

<a id="tin-10borders"></a>
### t/in 10borders

```text
┌−−−−−−−−−−−−−−┐                     ┌──────────────┐     ┌────────┐
╎    Dashed    ╎ ══>    none         │    Solid     ├┄┄┄┄►│ Dotted │
└−−−−−−−−−−−−−−┘                     └──────────────┘     └────────┘
┌──────────────┐     ┌⋯⋯⋯⋯⋯⋯⋯⋯┐      ┌──────────────┐     ┌────────┐
│    Solid     │ ··> ⋮ Dotted ⋮      │    Dashed    │━━━━►│  none  │
└──────────────┘     └⋯⋯⋯⋯⋯⋯⋯⋯┘      └──────────────┘     └────────┘
┌-·-·-·-·-·-·-·┐     ┏━━━━━━━━┓      ┌──────────────┐     ┌────────┐
!   dot-dash   ! ╴╴> ┃  Bold  ┃      │   dot-dash   ├┄┄┄┄►│  Bold  │
└-·-·-·-·-·-·-·┘     ┗━━━━━━━━┛      └──────────────┘     └────────┘
┌·-··-··-··-··-┐     ┌∼∼∼∼∼∼∼∼┐      ┌──────────────┐     ┌────────┐
│ dot-dot-dash │ ·-> ≀  wave  ≀      │ dot-dot-dash ├┄┄┄┄►│  wave  │
└·-··-··-··-··-┘     └∼∼∼∼∼∼∼∼┘      └──────────────┘     └────────┘
╔ ═ ═ ═ ═ ═ ═ ═╗     ╔════════╗      ┌──────────────┐     ┌────────┐
∥ double-dash  ∥ ∼∼> ║ Double ║      │ double-dash  ├┄┄┄┄►│ Double │
╚ ═ ═ ═ ═ ═ ═ ═╝     ╚════════╝      └──────────────┘     └────────┘
```

<a id="tin-18_multiples"></a>
### t/in 18_multiples

```text
                                                                                     ┌┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┐
  ┌··············································┐                                   ┆                                              ▼
  :                                              ∨                              ┌────┴─────┐     ┌──────┐     ┌──────────┐     ┌─────────┐     ┌─────────┐
┌──────────┐     ┌──────┐     ┌──────────┐     ┌─────────┐     ┌─────────┐      │   Bonn   ├────►│ Ulm  ├────►│ Bautzen  ├────►│ Berlin  ├────►│ Kassel  │
│  1Bonn   │ ──> │ 1Ulm │ ──> │ 1Bautzen │ ──> │ 1Berlin │ ──> │ 1Kassel │      └────┬─────┘     └──┬───┘     └──────────┘     └─────────┘     └─────────┘
└──────────┘     └──────┘     └──────────┘     └─────────┘     └─────────┘           ┆              │
  !                │                                                                 ┆              │
  !                │                                                                 ▼              │
  ∨                │                                                            ┌──────────┐        │
┌──────────┐       │                                                            │ Koblenz  │◄───────┘
│ 1Koblenz │ <─────┘                                                            └──────────┘
└──────────┘
                                                                                     ┌┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┐
  ┌··············································┐                                   ┆                                              ▼
  :                                              ∨                              ┌────┴─────┐     ┌──────┐     ┌──────────┐     ┌─────────┐     ┌─────────┐
┌──────────┐     ┌──────┐     ┌──────────┐     ┌─────────┐     ┌─────────┐      │  1Bonn   ├────►│ 1Ulm ├────►│ 1Bautzen ├────►│ 1Berlin ├────►│ 1Kassel │
│  2Bonn   │ ──> │ 2Ulm │ ──> │ 2Bautzen │ ──> │ 2Berlin │ ──> │ 2Kassel │      └────┬─────┘     └──┬───┘     └──────────┘     └─────────┘     └─────────┘
└──────────┘     └──────┘     └──────────┘     └─────────┘     └─────────┘           ┆              │
  !                │                                                                 ┆              │
  !                │                                                                 ▼              │
  ∨                │                                                            ┌──────────┐        │
┌──────────┐       │                                                            │ 1Koblenz │◄───────┘
│ 2Koblenz │ <─────┘                                                            └──────────┘
└──────────┘
                                                                                     ┌┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┐
  ┌··············································┐                                   ┆                                              ▼
  :                                              ∨                              ┌────┴─────┐     ┌──────┐     ┌──────────┐     ┌─────────┐     ┌─────────┐
┌──────────┐     ┌──────┐     ┌──────────┐     ┌─────────┐     ┌─────────┐      │  2Bonn   ├────►│ 2Ulm ├────►│ 2Bautzen ├────►│ 2Berlin ├────►│ 2Kassel │
│   Bonn   │ ──> │ Ulm  │ ──> │ Bautzen  │ ──> │ Berlin  │ ──> │ Kassel  │      └────┬─────┘     └──┬───┘     └──────────┘     └─────────┘     └─────────┘
└──────────┘     └──────┘     └──────────┘     └─────────┘     └─────────┘           ┆              │
  !                │                                                                 ┆              │
  !                │                                                                 ▼              │
  ∨                │                                                            ┌──────────┐        │
┌──────────┐       │                                                            │ 2Koblenz │◄───────┘
│ Koblenz  │ <─────┘                                                            └──────────┘
└──────────┘
```

<a id="tin-1_bidi_loop"></a>
### t/in 1_bidi_loop

```text
                              ┌─┐
         ┌──┐                 ▼ ▼
         ∨  ∨               ┌──────┐
       ┌──────┐           ┌►│      │◄┐
  ┌──> │      │ <──┐      │ │ Hamm │ │
  │    │ Hamm │    │      └►│      │◄┘
  └──> │      │ <──┘        └──────┘
       └──────┘               ▲ ▲
         ∧  ∧                 └─┘
         └──┘
```

<a id="tin-1_empty_group"></a>
### t/in 1_empty_group

To look at: 200% of the area.

```text
┌─────────┐      ┌─────────┐
│ Outside │      │ Outside │
└─────────┘      └─────────┘
                 ┌─ Group ─┐
                 │         │
                 └─────────┘
```

<a id="tin-1_selfloop"></a>
### t/in 1_selfloop

```text
                ┌─┐
  ┌──┐          │ ▼
  ∨  │        ┌─┴───┐
┌──────┐      │ One │
│ One  │      └─────┘
└──────┘
```

<a id="tin-1_selfloop_2"></a>
### t/in 1_selfloop_2

```text
                         Until not done                                   Until not done
                       ┌────────────────┐                                ┌──────────────┐
                       ∨                │                                │              ▼
    Until not done   ┌────────────────────┐   Until not done           ┌─┴────────────────┐
  ┌───────────────── │                    │ ─────────────────┐      ┌─►│       Main       ├─┐
  │                  │        Main        │                  │      │  └┬─────────────────┘ │
  └────────────────> │                    │ <────────────────┘      │   │ Until not done ▲  │
                     └────────────────────┘                         │   └────────────────┘  │
                       ∧ Until not done │                           │     Until not done    │
                       └────────────────┘                           └───────────────────────┘
```

<a id="tin-1_selfloop_label"></a>
### t/in 1_selfloop_label

```text
    Alle Jahre Wieder            Alle Jahre Wieder
  ┌───────────────────┐         ┌─────────────────┐
  ∨                   │         │                 ▼
┌───────────────────────┐      ┌┴──────────────────┐
│       Freiburg        │      │     Freiburg      │
└───────────────────────┘      └───────────────────┘
```

<a id="tin-1_undirected_loop"></a>
### t/in 1_undirected_loop

```text
                             ┌─┐
         ┌──┐                │ │
         │  │               ┌┴─┴┐
       ┌──────┐           ┌─┤   ├─┐
  ┌─── │      │ ───┐      │ │ A │ │
  │    │  A   │    │      └─┤   ├─┘
  └─── │      │ ───┘        └┬─┬┘
       └──────┘              │ │
         │  │                └─┘
         └──┘
```

<a id="tin-1node"></a>
### t/in 1node

```text
┌─────┐      ┌─────┐
│ One │      │ One │
└─────┘      └─────┘
```

<a id="tin-25_autosplit_empty"></a>
### t/in 25_autosplit_empty

```text
             ┌──┐────┐─────┐     ┌────┐
             │  │  C │     │ ──> │ A1 │
             └──┘────┘─────┘     └────┘
        ┌───┐───┐     ┌────┐
        │ D │   │ ──> │ A2 │
        └───┘───┘     └────┘
    ┌──┐────┐         ┌────┐
    │  │  E │     ──> │ A3 │
    └──┘────┘         └────┘
        ┌───┐         ┌────┐
        │ F │     ──> │ A4 │
        └───┘         └────┘
        ┌───┐         ┌────┐
        │ G │     ──> │ A5 │
        └───┘         └────┘
┌──┐───┐              ┌────┐
│  │ H │          ──> │ A6 │
└──┘───┘              └────┘

(easy: error: syntax: line 1: nodes of several cells, [ | C | ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:| C |))
```

<a id="tin-2_autolabel"></a>
### t/in 2_autolabel

```text
┌───────────────────────┐  Acme Tra â¦ rporated   ┌───────────────────────┐       ┌─────────────────────┐ Acme Tr ... porated ┌─────────────────────┐
│ Bonn (eh â¦ ptstadt) │ ───────────────────────> │ Frankfur â¦ lughafen │        │ Bonn (e ... tstadt) ├────────────────────►│ Frankfu ... ughafen │
└───────────────────────┘                          └───────────────────────┘      └─────────────────────┘                     └─────────────────────┘
```

<a id="tin-2_autosplit_empty"></a>
### t/in 2_autosplit_empty

```text
┌────────┐──────────┐
│ Siegen │ Siegburg │
└────────┘──────────┘

(easy: error: syntax: line 1: nodes of several cells, [ Siegen | Siegburg ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:Siegen | Siegburg))
```

<a id="tin-2_autosplit_escaped"></a>
### t/in 2_autosplit_escaped

```text
┌───────┐───┐
│ A | B │ C │
└───────┘───┘

(easy: error: syntax: line 2: nodes of several cells, [ A \| B | C ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:A \| B | C))
```

<a id="tin-2_bidi_astar"></a>
### t/in 2_bidi_astar

```text
┌────────┐            ┌──────────────┐      ┌────────┐     ┌──────────────┐
│ Erfurt │ <────────> │ Bad Schandau │      │ Erfurt │◄───►│ Bad Schandau │
└────────┘            └──────────────┘      └────────┘     └──────────────┘
```

<a id="tin-2_bidi_endpoint"></a>
### t/in 2_bidi_endpoint

```text
┌────────┐            ┌──────────────┐      ┌────────┐     ┌──────────────┐
│ Erfurt │ <────────> │ Bad Schandau │      │ Erfurt │◄───►│ Bad Schandau │
└────────┘            └──────────────┘      └────────┘     └──────────────┘
```

<a id="tin-2_class"></a>
### t/in 2_class

```text
╔═══╗     ╔═══╗      ┌───┐     ┌───┐
║ A ║ ──> ║ B ║      │ A ├────►│ B │
╚═══╝     ╚═══╝      └───┘     └───┘
```

<a id="tin-2_classes"></a>
### t/in 2_classes

```text
┌─────┐  red   ┌───────┐      ┌─────┐ red ┌───────┐
│ Red │ ─────> │ Black │      │ Red ├────►│ Black │
└─────┘        └───────┘      └─────┘     └───────┘
```

<a id="tin-2_cluster"></a>
### t/in 2_cluster

```text
┌─────────┐     ┌────────┐      ┌─────────┐     ┌────────┐
│ Hamburg │ ──> │ Altona │      │ Hamburg ├────►│ Altona │
└─────────┘     └────────┘      └─────────┘     └────────┘
```

<a id="tin-2_cluster_2"></a>
### t/in 2_cluster_2

```text
┌─────────┐     ┌────────┐           ┌──────────────┐
│         │ ──> │        │           │              ▼
│ Hamburg │     │ Altona │      ┌────┴────┐     ┌────────┐
│         │     │        │      │ Hamburg ├────►│ Altona │
│         │ ──> │        │      └─────────┘     └────────┘
└─────────┘     └────────┘
```

<a id="tin-2_cluster_3"></a>
### t/in 2_cluster_3

```text
                                     ┌──────────────┐
        ┌─────────┐                  │              ▼
        │         ∨             ┌────┴────┐     ┌────────┐
┌─────────┐     ┌────────┐      │ Hamburg ├────►│ Altona │
│         │ ──> │        │      └────┬────┘     └────────┘
│ Hamburg │     │ Altona │           │              ▲
│         │     │        │           └──────────────┘
│         │ ──> │        │
└─────────┘     └────────┘
```

<a id="tin-2_dot"></a>
### t/in 2_dot

```text
                                     // digraph G {
        // digraph G {
                                     ┌─────────────┐     ┌─────────┐
┌─────────────┐     ┌─────────┐      │ Kummersbach ├────►│ Düsburg │
│ Kummersbach │ ──> │ Düsburg │      └─────────────┘     └─────────┘
└─────────────┘     └─────────┘
```

<a id="tin-2_dot_dot_dash"></a>
### t/in 2_dot_dot_dash

```text
┌·-··-··-··-··-··┐      ┌-·-┐      ┌────────────────┐     ┌───┐
│      Test      │      !   !      │      Test      │     │   │
:      Test      :      ! B !      │      Test      ├┄┄┄┄►│ B │
│ Test test test │      !   !      │ Test test test │     │   │
:      test      : ··-> !   !      │      test      │     │   │
└·-··-··-··-··-··┘      └-·-┘      └────────────────┘     └───┘
```

<a id="tin-2_edges"></a>
### t/in 2_edges

```text
                            ┌───────────┐
  ┌───────────┐             │           ▼
  │           ∨          ┌──┴──┐     ┌─────┐
┌─────┐     ┌─────┐      │ One ├────►│ Two │
│ One │ ──> │ Two │      └─────┘     └─────┘
└─────┘     └─────┘
```

<a id="tin-2_flow"></a>
### t/in 2_flow

```text
                            ┌──────┐     ┌───────┐
  ┌────────────┐            │ Left ├────►│ Right │
  │            ∨            └──────┘     └───────┘
┌──────┐     ┌───────┐
│ Left │     │ Right │
└──────┘     └───────┘
```

<a id="tin-2_graph_label"></a>
### t/in 2_graph_label

```text
                                   My Graph
          My Graph
                                   ┌────────────┐     ┌────────┐
┌────────────┐     ┌────────┐      │ Regensburg ├────►│ Passau │
│ Regensburg │ ──> │ Passau │      └────────────┘     └────────┘
└────────────┘     └────────┘
```

<a id="tin-2_group"></a>
### t/in 2_group

```text
┌−−−−−−−−−−−−−−−−−−−−−−−−−┐      ┌─ Test group ────────────┐
╎ Test                    ╎      │                         │
╎ group                   ╎      │ ┌──────┐     ┌────────┐ │
╎                         ╎      │ │ Bonn ├────►│ Berlin │ │
╎ ┌──────┐     ┌────────┐ ╎      │ └──────┘     └────────┘ │
╎ │ Bonn │ ──> │ Berlin │ ╎      │                         │
╎ └──────┘     └────────┘ ╎      └─────────────────────────┘
╎                         ╎
└−−−−−−−−−−−−−−−−−−−−−−−−−┘
```

<a id="tin-2_group_labelpos"></a>
### t/in 2_group_labelpos

```text
┌−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−┐      ┌─ Bergtour: ───────────────────────┐
╎                                   ╎      │                                   │
╎ ┌───────────┐     ┌─────────────┐ ╎      │ ┌───────────┐     ┌─────────────┐ │
╎ │ Zugspitze │ ──> │ Wasserkuppe │ ╎      │ │ Zugspitze ├────►│ Wasserkuppe │ │
╎ └───────────┘     └─────────────┘ ╎      │ └───────────┘     └─────────────┘ │
╎                                   ╎      │                                   │
╎ Bergtour:                         ╎      └───────────────────────────────────┘
└−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−┘
```

<a id="tin-2_group_multicell"></a>
### t/in 2_group_multicell

```text
┌−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−┐      ┌─ Some group: ────────────────────────┐
╎ Some group:                            ╎      │                                      │
╎                                        ╎      │ ┌───────────────────┐     ┌────────┐ │
╎ ┌───────────────────┐       ┌────────┐ ╎      │ │ Frankfurt a. Main ├────►│ Berlin │ │
╎ │ Frankfurt a. Main │ ────> │ Berlin │ ╎      │ │    (Flughafen)    │     │        │ │
╎ │    (Flughafen)    │       └────────┘ ╎      │ └───────────────────┘     └────────┘ │
╎ │                   │                  ╎      │                                      │
╎ └───────────────────┘  −−−−−−−−−−−−−−−−┘      └──────────────────────────────────────┘
╎                       ╎
└−−−−−−−−−−−−−−−−−−−−−−−┘
```

<a id="tin-2_group_no_border"></a>
### t/in 2_group_no_border

To look at: 136% of the area.

```text
Test                         ┌─ Test group ────────────┐
group                        │                         │
                             │ ┌──────┐     ┌────────┐ │
┌──────┐     ┌────────┐      │ │ Bonn ├────►│ Berlin │ │
│ Bonn │ ──> │ Berlin │      │ └──────┘     └────────┘ │
└──────┘     └────────┘      │                         │
                             └─────────────────────────┘
```

<a id="tin-2_invisible_left"></a>
### t/in 2_invisible_left

```text
        ┌────────┐      ┌──┐     ┌────────┐
    ──> │ Berlin │      │  ├────►│ Berlin │
        └────────┘      └──┘     └────────┘
```

<a id="tin-2_invisible_right"></a>
### t/in 2_invisible_right

To look at: 141% of the area.

```text
┌──────┐          ┌──────┐     ┌──┐
│ Bonn │ ──>      │ Bonn ├────►│  │
└──────┘          └──────┘     └──┘
```

<a id="tin-2_label"></a>
### t/in 2_label

```text
┌───┐     ┌───┐      ┌───┐     ┌───┐
│ A │ ──> │ A │      │ A ├────►│ A │
└───┘     └───┘      └───┘     └───┘
```

<a id="tin-2_label_align"></a>
### t/in 2_label_align

```text
┌─────────────────┐               ┌───┐      ┌─────────────────┐     A      ┌───┐
│ Long Node Label │  A            │   │      │ Long Node Label │    long    │   │
│ left            │        long   │ B │      │      left       │ edge label │   │
│           right │  edge label   │   │      │      right      ├───────────►│ B │
│     center      │ ────────────> │   │      │     center      │            │   │
└─────────────────┘               └───┘      │                 │            │   │
                                             └─────────────────┘            └───┘
```

<a id="tin-2_list_attr"></a>
### t/in 2_list_attr

```text
┌−−−−−−−−┐      ┌────────┐
╎ Berlin ╎      │  Bonn  │
└−−−−−−−−┘      └────────┘
┌−−−−−−−−┐      ┌────────┐
╎  Bonn  ╎      │ Berlin │
└−−−−−−−−┘      └────────┘
```

<a id="tin-2_long_labels"></a>
### t/in 2_long_labels

```text
┌──────┐          ┌───┐      ┌──────┐   A   ┌───┐
│  My  │  A       │   │      │  My  │ long  │   │
│ long │  long    │ B │      │ long │ label │   │
│ node │  label   │   │      │ node ├──────►│ B │
│ name │ ───────> │   │      │ name │       │   │
└──────┘          └───┘      │      │       │   │
                             └──────┘       └───┘
```

<a id="tin-2_newlines"></a>
### t/in 2_newlines

```text
┌────────┐     ┌⋯⋯⋯⋯⋯⋯⋯⋯┐      ┌────────┐     ┌────────┐
│ Berlin │     ⋮ Berlin ⋮      │ Berlin ├────►│ Berlin │
│  (W)   │ ──> ⋮  (O)   ⋮      │  (W)   │     │  (O)   │
└────────┘     └⋯⋯⋯⋯⋯⋯⋯⋯┘      └────────┘     └────────┘
```

<a id="tin-2_selfloop"></a>
### t/in 2_selfloop

```text
                     ┌────────────────────┐                            ┌──────────────────┐
                     │       Start        │                            │      Start       │
                     └────────────────────┘                            └────────┬─────────┘
                       │                                                        │
                       │                                                        │
                       ∨                                                        ▼
    Until not done   ┌────────────────────┐   Until not done           ┌──────────────────┐
  ┌───────────────── │                    │ ─────────────────┐      ┌─►│       Main       ├─┐
  │                  │        Main        │                  │      │  └┬─────────────────┘ │
  └────────────────> │                    │ <────────────────┘      │   │ Until not done ▲  │
                     └────────────────────┘                         │   └────────────────┘  │
                       ∧ Until not done │                           │     Until not done    │
                       └────────────────┘                           └───────────────────────┘
```

<a id="tin-2_selfloop_flow_down"></a>
### t/in 2_selfloop_flow_down

```text
                 ┌───────┐                            ┌──────────────────┐
                 │ Start │                            │      Start       │
                 └───────┘                            └────────┬─────────┘
                   │                                           │
                   │                                           │
                   ∨                                           ▼
    Until done   ┌───────┐   Until not done           ┌──────────────────┐
  ┌───────────── │       │ ─────────────────┐      ┌─►│       Main       ├─┐
  │              │ Main  │                  │      │  └┬─────────────────┘ │
  └────────────> │       │ <────────────────┘      │   │ Until not done ▲  │
                 └───────┘                         │   └────────────────┘  │
                                                   │       Until done      │
                                                   └───────────────────────┘
```

<a id="tin-2_split_bug"></a>
### t/in 2_split_bug

```text
┌───────────┐
│  Some []  │
└───────────┘
│ Autosplit │
└───────────┘

(easy: error: syntax: line 1: nodes of several cells, [ Some [] || Autosplit ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:Some [] || Autosplit))
```

<a id="tin-2_wrap"></a>
### t/in 2_wrap

```text
┌────────────┐  Drive         ┌───────────┐      ┌────────────────────┐ Drive a car to the destination ┌───────────────────────────────────┐
│ Frankfurt  │  a car         │     Small │      │   Frankfurt Oder   ├───────────────────────────────►│ Small city near a beautiful river │
│    Oder    │  to            │ city near │      │ Flughafen-Terminal │                                │                                   │
│ Flughafen- │  the           │         a │      └────────────────────┘                                └───────────────────────────────────┘
│  Terminal  │  destination   │ beautiful │
│            │ ─────────────> │     river │
└────────────┘                └───────────┘
```

<a id="tin-2_zeros"></a>
### t/in 2_zeros

```text
      0                      0
  ┌──────────┐          ┌─────────┐
  ∨          │          ▼         │
┌───┐  0   ┌───┐      ┌───┐ 0   ┌─┴─┐
│ 0 │ ───> │ 0 │      │ 0 ├────►│ 0 │
└───┘      └───┘      └───┘     └───┘
```

<a id="tin-2nodes"></a>
### t/in 2nodes

```text
┌─────┐     ┌─────┐      ┌─────┐     ┌─────┐
│ One │ ══> │ Two │      │ One │━━━━►│ Two │
└─────┘     └─────┘      └─────┘     └─────┘
```

<a id="tin-3_autosplit_hang"></a>
### t/in 3_autosplit_hang

```text
┌───┐     ┌───┐───┐
│ 1 │ ──> │ 2 │ 3 │
└───┘     └───┘───┘

(easy: error: syntax: line 3: nodes of several cells, [ 2|3 ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:2|3))
```

<a id="tin-3_bend_bug"></a>
### t/in 3_bend_bug

```text
┌──────┐     ┌───────────┐      ┌────────┐
│ Bonn │     │  Berlin   │      │ Berlin │
└──────┘     └───────────┘      └────────┘
  │                             ┌────────┐     ┌───────────┐
  │                             │  Bonn  ├────►│ Frankfurt │
  │                             └────────┘     └───────────┘
  │          ┌───────────┐
  └────────> │ Frankfurt │
             └───────────┘
```

<a id="tin-3_cache_bug"></a>
### t/in 3_cache_bug

```text
┌−−−−−−−┐                     ┌─ G ───┐     ┌───┐     ┌──┐
╎ G     ╎                     │       │     │ B ├────►│  │
╎       ╎                     │       │     └───┘     └──┘
╎ ┌───┐ ╎                     │       │       ▲
╎ │ A │ ╎ ──────┐             │ ┌───┐ │   C   │
╎ └───┘ ╎       │             │ │ A ├─────────┘
╎       ╎       │             │ └───┘ │
└−−−−−−−┘       │             │       │
                │             └───────┘
                │ C
                ∨
              ┌────┐
              │ B  │ ──>
              └────┘
```

<a id="tin-3_cluster"></a>
### t/in 3_cluster

```text
┌───────┐───────────┐───────────┐
│ Husum │ Schleswig │ Flensburg │
└───────┘───────────┘───────────┘

(easy: error: syntax: line 2: nodes of several cells, [ Husum | Schleswig | Flensburg ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:Husum | Schleswig | Flensburg))
```

<a id="tin-3_colors"></a>
### t/in 3_colors

```text
┌──────────┐     ┌─────┐     ┌────────┐      ┌──────────┐     ┌─────┐     ┌────────┐
│ Preserve │ ──> │ The │ ──> │ Colors │      │ Preserve ├────►│ The ├────►│ Colors │
└──────────┘     └─────┘     └────────┘      └──────────┘     └─────┘     └────────┘
```

<a id="tin-3_corrupt"></a>
### t/in 3_corrupt

```text
┌────┐     ┌──────┐     ┌────┐      ┌────┐     ┌──────┐     ┌────┐
│ AB │ ──> │ ABCB │ ──> │ AB │      │ AB ├────►│ ABCB ├────►│ AB │
└────┘     └──────┘     └────┘      └────┘     └──────┘     └────┘
```

<a id="tin-3_edge_labels_from_class"></a>
### t/in 3_edge_labels_from_class

```text
┌───┐  Yes   ┌───┐  MyLabel   ┌───┐      ┌───┐ Yes ┌───┐ MyLabel ┌───┐
│ A │ ─────> │ B │ ─────────> │ C │      │ A ├────►│ B ├────────►│ C │
└───┘        └───┘            └───┘      └───┘     └───┘         └───┘
```

<a id="tin-3_edge_repair"></a>
### t/in 3_edge_repair

```text
                                                  ┌─ Router: ────────────────┐     ┌─────────┐
                              ╔════╗              │                          │     │ Network │
                              ║    ║              │                          │     └─────────┘
┌−−−−−−−−−−−−−−−−−−−−−−−−−−┐  ║    ║              │                          │          ▲
╎ Router:                  ╎  ║    ║              │ ┌───────┐     ┌────────┐ │          ┃
╎                          ╎  ║    ∨              │ │ Input ├────►│ Output │━━━━━━━━━━━━┛
╎ ┌───────┐     ┌────────┐ ╎  ║  ┌─────────┐      │ └───────┘     └────────┘ │
╎ │ Input │ ──> │ Output │ ╎  ║  │ Network │      │                          │
╎ └───────┘     └────────┘ ╎  ║  └─────────┘      └──────────────────────────┘
╎                          ╎  ║
└−−−−−−−−−−−−−−−−−−−−−−−−−−┘  ║
                  ║           ║
                  ╚═══════════╝
```

<a id="tin-3_edge_start"></a>
### t/in 3_edge_start

To look at: 150% of the area.

```text
┌───┐     ┌───┐      ┌───┐     ┌───┐
│   │ ──> │ B │      │ A ├────►│ B │
│ A │     └───┘      └─┬─┘     └───┘
│   │     ┌───┐        │
│   │ ──> │ C │        │
└───┘     └───┘        ▼
                     ┌───┐
                     │ C │
                     └───┘
```

<a id="tin-3_empty_group"></a>
### t/in 3_empty_group

To look at: 180% of the area.

```text
                     ┌───┐
┌───┐     ┌───┐      │ C │
│ A │ ──> │ B │      └───┘
└───┘     └───┘      ┌─────────────────┐
┌───┐                │                 │
│ C │                │ ┌───┐     ┌───┐ │
└───┘                │ │ A ├────►│ B │ │
                     │ └───┘     └───┘ │
                     │                 │
                     └─────────────────┘
```

<a id="tin-3_flow"></a>
### t/in 3_flow

```text
┌───────────┐     ┌───────────┐      ┌───────────┐
│ Wolfsburg │ <── │ Bielefeld │      │ Enschede  │
└───────────┘     └───────────┘      └─────┬─────┘
                    ∧                      │
                    │                      │
                    │                      ▼
                  ┌───────────┐      ┌───────────┐
                  │ Enschede  │      │ Bielefeld │
                  └───────────┘      └─────┬─────┘
                                           │
                                           │
                                           ▼
                                     ┌───────────┐
                                     │ Wolfsburg │
                                     └───────────┘
```

<a id="tin-3_group_align_center"></a>
### t/in 3_group_align_center

```text
                                                      My Graph
                   My Graph
                                                      ┌─ Nodes: ──────────────────────────────────────┐
                       Nodes:                         │                                               │
                                                      │ ┌─────────┐ label ┌─────────┐     ┌─────────┐ │
┌─────────┐  label   ┌─────────┐     ┌─────────┐      │ │  Right  │ text  │  Left   │     │ Center  │ │
│   Right │   text   │ Left    │     │ Center  │      │ │ Aligned ├──────►│ aligned ├────►│ aligned │ │
│ Aligned │ ───────> │ aligned │ ──> │ aligned │      │ │         │       │         │     │         │ │
└─────────┘          └─────────┘     └─────────┘      │ └─────────┘       └─────────┘     └─────────┘ │
                                                      │                                               │
                                                      └───────────────────────────────────────────────┘
```

<a id="tin-3_inherit"></a>
### t/in 3_inherit

```text
┌────────────┐      ┌────────────┐
│ Left       │      │    Left    │
└────────────┘      └─────┬──────┘
  │                       │
  │                       │
  ∨                       ▼
┌────────────┐      ┌────────────┐
│ Lefty, too │      │ Lefty, too │
└────────────┘      └─────┬──────┘
  │                       │
  │                       │
  ∨                       ▼
┌────────────┐      ┌────────────┐
│      Right │      │   Right    │
└────────────┘      └────────────┘
```

<a id="tin-3_invisible_both"></a>
### t/in 3_invisible_both

```text
        ┌──────┐          ┌──┐     ┌──────┐     ┌──┐
    ──> │ Bonn │ ──>      │  ├────►│ Bonn ├────►│  │
        └──────┘          └──┘     └──────┘     └──┘
```

<a id="tin-3_joining"></a>
### t/in 3_joining

```text
                             ┌─────────┐
  ┌─────────┬────┐           │         ▼
  │         ∨    │         ┌─┴─┐     ┌───┐
┌───┐     ┌───┐  │      ┌──┤ A ├────►│ B │
│ A │     │ B │  │      │  └─┬─┘     └───┘
└───┘     └───┘  │      │    │
  │         ∧    │      │    │
  │         │    │      │    ▼
  └─────────┤    │      │  ┌───┐
            │    │      └─►│ C │
            │    │         └───┘
            │    │
            ∨    │
          ┌───┐  │
          │ C │ <┘
          └───┘
```

<a id="tin-3_joint"></a>
### t/in 3_joint

```text
┌──────────┐           ┌────────┐      ┌──────────┐
│ Mannheim │ ──────┬─> │ Weimar │      │ Potsdam  ├─────────┐
└──────────┘       │   └────────┘      └──────────┘         │
                   │                                        │
                   │                                        │
                   │                                        ▼
┌──────────┐       │                   ┌──────────┐     ┌────────┐
│ Potsdam  │ ──────┘                   │ Mannheim ├────►│ Weimar │
└──────────┘                           └──────────┘     └────────┘
```

<a id="tin-3_joint_short"></a>
### t/in 3_joint_short

```text
          ┌───┐      ┌───┐
          │ C │      │ B ├───────┐
          └───┘      └───┘       │
            ∧                    │
            │                    │
            │                    ▼
┌───┐┌───┐  │        ┌───┐     ┌───┐
│ A ││ B │  │        │ A ├────►│ C │
└───┘└───┘  │        └───┘     └───┘
  │    │    │
  └────┴────┘
```

<a id="tin-3_list_attr"></a>
### t/in 3_list_attr

To look at: 177% of the area.

```text
┌−−−−−−−−┐  test   ┌-·-·-·-·-·-┐  test   ┌−−−−−−┐      ┌────────┐    test
╎ Berlin ╎ ──────> ! Frankfurt ! <────── ╎ Bonn ╎      │  Bonn  ├────────────┐
└−−−−−−−−┘         └-·-·-·-·-·-┘         └−−−−−−┘      └────────┘            │
                                                                             │
                                                                             │
                                                                             ▼
                                                       ┌────────┐ test ┌───────────┐
                                                       │ Berlin ├─────►│ Frankfurt │
                                                       └────────┘      └───────────┘
```

<a id="tin-3_lists"></a>
### t/in 3_lists

To look at: 197% of the area.

```text
┌──────┐     ┌────────┐     ┌─────┐      ┌──────┐
│ Bonn │ ──> │ Berlin │ <── │ Ulm │      │ Bonn ├─────────┐
└──────┘     └────────┘     └─────┘      └──────┘         │
                                                          │
                                                          │
                                                          ▼
                                         ┌──────┐     ┌────────┐
                                         │ Ulm  ├────►│ Berlin │
                                         └──────┘     └────────┘
```

<a id="tin-3_nodes_5_edges"></a>
### t/in 3_nodes_5_edges

```text
                                                                      ┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓
       ╔═ ═ ═ ═ ═ ═ ═ ═ ═ ═ ═ ═ ═ ═ ═ ═ ═ ═ ╗                         ┃                                   ▼
       ∥                                    ∨                  ┌──────────────┐     ┌─────────┐     ┌───────────┐
     ┌──────────────┐     ┌─────────┐     ┌───────────┐      ┌┄┤ Default Page ├────►│ Sign Up ├────►│           │
  ┌╴ │ Default Page │ ──> │ Sign Up │ ──> │           │      ┆ └──────┬───────┘     └─────────┘     │           │
  ╵  └──────────────┘     └─────────┘     │           │      ┆        ┆                             │           │
  ╵    !                                  │           │      ┆        └┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄►│ Main Page │
  ╵    └·-·-·-·-·-·-·-·-·-·-·-·-·-·-·-·-> │ Main Page │      ┆                                      │           │
  ╵                                       │           │      ┆                                      │           │
  ╵                                       │           │      └┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄►│           │
  ╵╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴╴> │           │                                             └───────────┘
                                          └───────────┘
```

<a id="tin-3_selfloop"></a>
### t/in 3_selfloop

```text
                  Until not done                                      Until not done
                ┌────────────────┐                                   ┌──────────────┐
                ∨                │                                   │              ▼
┌───────┐     ┌────────────────────┐     ┌─────┐      ┌───────┐     ┌┴───────────────┐     ┌─────┐
│ Start │ ──> │        Main        │ ──> │ End │      │ Start ├────►│      Main      ├────►│ End │
└───────┘     └────────────────────┘     └─────┘      └───────┘     └────────────────┘     └─────┘
```

<a id="tin-3_selfloop_flip"></a>
### t/in 3_selfloop_flip

```text
                                                  ┌──────────┐
                 ┌──────┐                         │  Adenau  ├───────────────────┐
                 ∨      │                         └──────────┘                   │
┌────────┐     ┌──────────┐     ┌──────────┐                           ┌─┐       │
│ Adenau │ ──> │ Monschau │ <── │ Nideggen │                           │ │       │
└────────┘     └──────────┘     └──────────┘                           │ ▼       │
                                                  ┌──────────┐     ┌───┴──────┐  │
                                                  │ Nideggen ├────►│ Monschau │◄─┘
                                                  └──────────┘     └──────────┘
```

<a id="tin-3_selfloop_flow_down"></a>
### t/in 3_selfloop_flow_down

```text
┌───────┐                            ┌──────────────┐
│ Start │                            │    Start     │
└───────┘                            └──────┬───────┘
  │                                         │
  │                                         │
  ∨                                         ▼
┌───────┐   Until not done           ┌──────────────┐
│       │ ─────────────────┐      ┌─►│     Main     ├─┐
│ Main  │                  │      │  └──────┬───────┘ │
│       │ <────────────────┘      │         │         │
└───────┘                         │         │         │
  │                               │         ▼         │
  │                               │  ┌──────────────┐ │
  ∨                               │  │     End      │ │
┌───────┐                         │  └──────────────┘ │
│  End  │                         │   Until not done  │
└───────┘                         └───────────────────┘
```

<a id="tin-3_selfloop_flow_left"></a>
### t/in 3_selfloop_flow_left

```text
┌─────┐     ┌────────────────────┐     ┌───────┐      ┌─────┐     ┌──────────────────┐     ┌───────┐
│ End │ <── │        Main        │ <── │ Start │      │ End │◄────┤       Main       │◄────┤ Start │
└─────┘     └────────────────────┘     └───────┘      └─────┘     └┬─────────────────┘     └───────┘
              ∧ Until not done │                                   │ Until not done ▲
              └────────────────┘                                   └────────────────┘
```

<a id="tin-3_selfloop_flow_up"></a>
### t/in 3_selfloop_flow_up

```text
                     ┌───────┐        ┌──────────────┐
                     │  End  │        │     End      │
                     └───────┘        └──────────────┘
                       ∧                     ▲
                       │                     │
                       │                     │
    Until not done   ┌───────┐        ┌──────┴───────┐
  ┌───────────────── │       │      ┌─┤     Main     │◄─┐
  │                  │ Main  │      │ └──────────────┘  │
  └────────────────> │       │      │        ▲          │
                     └───────┘      │        │          │
                       ∧            │        │          │
                       │            │ ┌──────┴───────┐  │
                       │            │ │    Start     │  │
                     ┌───────┐      │ └──────────────┘  │
                     │ Start │      │  Until not done   │
                     └───────┘      └───────────────────┘
```

<a id="tin-3_split_attribute"></a>
### t/in 3_split_attribute

```text
┌−−−−−−−−−−−┐
╎   Some    ╎
└───────────┘
│ Autosplit │
└───────────┘
│   Node    │
└───────────┘

(easy: error: syntax: line 3: nodes of several cells, [ Some || Autosplit || Node ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:Some || Autosplit || Node))
```

<a id="tin-3nodes"></a>
### t/in 3nodes

```text
┌─────┐     ┌─────┐     ┌───────┐      ┌─────┐     ┌─────┐     ┌───────┐
│ One │ ══> │ Two │ ╴╴> │ Three │      │ One │━━━━►│ Two ├┄┄┄┄►│ Three │
└─────┘     └─────┘     └───────┘      └─────┘     └─────┘     └───────┘
```

<a id="tin-4_2x2nodes"></a>
### t/in 4_2x2nodes

```text
┌───────────┐     ┌────────┐      ┌───────────┐     ┌────────┐
│ Frankfurt │ ──> │  Hof   │      │  Hamburg  ├────►│ Altona │
└───────────┘     └────────┘      └───────────┘     └────────┘
┌───────────┐     ┌────────┐      ┌───────────┐     ┌────────┐
│  Hamburg  │ ──> │ Altona │      │ Frankfurt ├────►│  Hof   │
└───────────┘     └────────┘      └───────────┘     └────────┘
```

<a id="tin-4_att"></a>
### t/in 4_att

```text
┌────────────┐     ┌───┐      ┌────────────┐     ┌───┐
│ $a = "9";  │     │ 2 │      │ $a = "9";  ├────►│ 2 │
│ my $b = 1; │ ──> │   │      │ my $b = 1; │     │   │
└────────────┘     └───┘      └────────────┘     └───┘
┌────────────┐     ┌───┐      ┌────────────┐     ┌───┐
│  $a = ";%  │ ──> │ 4 │      │  $a = ";%  ├────►│ 4 │
└────────────┘     └───┘      └────────────┘     └───┘
```

<a id="tin-4_autosplit_class"></a>
### t/in 4_autosplit_class

```text
╔═══╗⋯⋯⋯┐
║ A ║ B ⋮
╚═══╝⋯⋯⋯┘
┌−−−┐═══╗
╎ C ║ D ║
└−−−┘═══╝

(easy: error: syntax: line 6: nodes of several cells, [ A|B ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:A|B))
```

<a id="tin-4_autosplit_empty"></a>
### t/in 4_autosplit_empty

```text

  ┌─────────┐
  │         ∨
┌───┐────┐────┐───┐
│ 1 │  2 │    │ 3 │
└───┘────┘────┘───┘

(easy: error: syntax: line 4: nodes of several cells, [ 2| |3 ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:2| |3))
```

<a id="tin-4_autosplit_offset"></a>
### t/in 4_autosplit_offset

```text
┌───┐
│ 1 │ ───────────┐
└───┘            ∨
          ┌───┐────┐     ┌───┐
          │ 2 │  3 │ ──> │ 3 │
          └───┘────┘     └───┘

(easy: error: syntax: line 2: nodes of several cells, [ 2|3 ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:2|3))
```

<a id="tin-4_autosplit_shape"></a>
### t/in 4_autosplit_shape

```text
┌───┐
│ A │ B
└───┘
    │───┐
  C │ D │
     ───┘

(easy: error: syntax: line 1: nodes of several cells, [ A|B ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:A|B))
```

<a id="tin-4_bend_bug"></a>
### t/in 4_bend_bug

```text
┌────────┐     ┌───────────┐      ┌────────┐
│  Bonn  │ ─┐  │    Ulm    │      │ Berlin │
└────────┘  │  └───────────┘      └────────┘
            │                     ┌────────┐     ┌───────────┐
            │                     │  Bonn  ├────►│ Frankfurt │
            │                     └────────┘     └───────────┘
┌────────┐  │  ┌───────────┐      ┌────────┐
│ Berlin │  └> │ Frankfurt │      │  Ulm   │
└────────┘     └───────────┘      └────────┘
```

<a id="tin-4_bug_basename"></a>
### t/in 4_bug_basename

```text

  ┌──────────────┐
  │              ∨
┌───┐     ┌───┐────┐────┐
│ u │ ──> │ a │  b │  c │
└───┘     └───┘────┘────┘
  │                   ∧
  └───────────────────┘

(easy: error: syntax: line 1: nodes of several cells, [ a | b | c ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:a | b | c))
```

<a id="tin-4_bug_joint_2"></a>
### t/in 4_bug_joint_2

```text
┌───┐                 ┌───┐
│ E │                 │ B ├───────┐
└───┘                 └───┘       │
  │                               │
  │                               │
  │                               │
  │                   ┌───┐     ┌─┴─┐     ┌───┐
  │        ┌───┐      │ D ├─────┤ E ├─────┤ C │
  └────┬── │ B │      └───┘     └───┘     └───┘
       │   └───┘
       │
       │
       │
       │   ┌───┐
       ├── │ C │
       │   └───┘
       │
       │
       │
       │   ┌───┐
       └── │ D │
           └───┘
```

<a id="tin-4_collapse"></a>
### t/in 4_collapse

```text
┌───────────┐  S P A C E   ┌───────────┐      ┌───────────┐ A B C D  ┌───────────┐
│ S P A C E │ ───────────> │ S P A C Y │      │   A B C   ├─────────►│   X Z Y   │
└───────────┘              └───────────┘      └───────────┘          └───────────┘
┌───────────┐  A B C D     ┌───────────┐      ┌───────────┐ S P A C E ┌───────────┐
│   A B C   │ ───────────> │   X Z Y   │      │ S P A C E ├──────────►│ S P A C Y │
└───────────┘              └───────────┘      └───────────┘           └───────────┘
```

<a id="tin-4_comma"></a>
### t/in 4_comma

```text
┌───┐     ┌───┐     ┌───┐      ┌───┐
│ 1 │ ──> │ 4 │ <── │ 3 │      │ 1 ├───────┐
└───┘     └───┘     └───┘      └───┘       │
            ∧                              │
            │                              │
            │                              ▼
          ┌───┐                ┌───┐     ┌───┐     ┌───┐
          │ 2 │                │ 3 ├────►│ 4 │◄────┤ 2 │
          └───┘                └───┘     └───┘     └───┘
```

<a id="tin-4_cross"></a>
### t/in 4_cross

```text
          ┌───┐                ┌───┐     ┌───┐
          │ C │                │ A ├────►│ B │
          └───┘                └───┘     └───┘
            ╵                  ┌───┐     ┌───┐
            ╵                  │ C ├┄┄┄┄►│ D │
            ╵                  └───┘     └───┘
┌───┐       ╵       ┌───┐
│ A │ ──────┴─────> │ B │
└───┘       ╵       └───┘
            ╵
            ╵
            ∨
          ┌───┐
          │ D │
          └───┘
```

<a id="tin-4_cross_inv"></a>
### t/in 4_cross_inv

```text
          ┌───┐                ┌───┐     ┌───┐
          │ C │                │ A │     │ B │
          └───┘                └───┘     └───┘
            ╵                  ┌───┐     ┌───┐
            ╵                  │ C ├┄┄┄┄►│ D │
            ╵                  └───┘     └───┘
┌───┐       ╵       ┌───┐
│ A │       ╵       │ B │
└───┘       ╵       └───┘
            ╵
            ╵
            ∨
          ┌───┐
          │ D │
          └───┘
```

<a id="tin-4_cross_split"></a>
### t/in 4_cross_split

```text
               ┌−−−−−−−┐                  ┌─ Cross: ────────┐
               ╎       ╎                  │                 │
               ╎ ┌───┐ ╎                  │ ┌───┐     ┌───┐ │
               ╎ │ C │ ╎                  │ │ A ├────►│ B │ │
               ╎ └───┘ ╎                  │ └───┘     └───┘ │
               ╎   │   ╎                  │                 │
               ╎   │   ╎                  │                 │
               ╎   │   ╎                  │                 │
┌−−−−−−−−−−−−−−    │    −−−−−−−−−−−┐      │ ┌───┐     ┌───┐ │
╎ Cross:           │               ╎      │ │ C ├────►│ D │ │
╎                  │               ╎      │ └───┘     └───┘ │
╎ ┌──────┐         │         ┌───┐ ╎      │                 │
╎ │  A   │ ────────┼───────> │ B │ ╎      └─────────────────┘
╎ └──────┘         │         └───┘ ╎
╎                  │               ╎
└−−−−−−−−−−−−−−    │    −−−−−−−−−−−┘
               ╎   │   ╎
               ╎   │   ╎
               ╎   ∨   ╎
               ╎ ┌───┐ ╎
               ╎ │ D │ ╎
               ╎ └───┘ ╎
               ╎       ╎
               └−−−−−−−┘
```

<a id="tin-4_cross_split_hor"></a>
### t/in 4_cross_split_hor

```text
               ┌−−−−−−−┐                  ┌─ Cross: ────────┐
               ╎       ╎                  │                 │
               ╎ ┌───┐ ╎                  │ ┌───┐     ┌───┐ │
               ╎ │ A │ ╎                  │ │ A ├────►│ B │ │
               ╎ └───┘ ╎                  │ └───┘     └───┘ │
               ╎   │   ╎                  │                 │
               ╎   │   ╎                  │                 │
               ╎   │   ╎                  │                 │
┌−−−−−−−−−−−−−−    │    −−−−−−−−−−−┐      │ ┌───┐     ┌───┐ │
╎ Cross:           │               ╎      │ │ C ├────►│ D │ │
╎                  │               ╎      │ └───┘     └───┘ │
╎ ┌──────┐         │         ┌───┐ ╎      │                 │
╎ │  C   │ ────────┼───────> │ D │ ╎      └─────────────────┘
╎ └──────┘         │         └───┘ ╎
╎                  │               ╎
└−−−−−−−−−−−−−−    │    −−−−−−−−−−−┘
               ╎   │   ╎
               ╎   │   ╎
               ╎   ∨   ╎
               ╎ ┌───┐ ╎
               ╎ │ B │ ╎
               ╎ └───┘ ╎
               ╎       ╎
               └−−−−−−−┘
```

<a id="tin-4_edge_cross"></a>
### t/in 4_edge_cross

```text
                                             ┌────────────────────────────────────┐
             ┌─────────────────────┐         │                                    │
             │                     │         │   ┌─────────────────────┐          │
             │                     │         │   │                     ▼          ▼
  ┌──────────┼──────────┐          │         │ ┌─┴──┐     ┌────┐     ┌────┐     ┌────┐
  │          │          ∨          ∨         └─┤ E1 ├────►│ E2 ├────►│ S1 ├────►│ S2 │
┌────┐     ┌────┐     ┌────┐     ┌────┐        └────┘     └─┬──┘     └────┘     └────┘
│ E1 │ ──> │ E2 │ ──> │ S1 │ ──> │ S2 │                     │                     ▲
└────┘     └────┘     └────┘     └────┘                     └─────────────────────┘
  │                                ∧
  └────────────────────────────────┘
```

<a id="tin-4_edge_labels"></a>
### t/in 4_edge_labels

```text
         car                                                           car
  ┌───────────────────────────────────┐                 ┌───────────────────────────────┐
  │                                   ∨                 │                               ▼
┌──────┐  train   ┌────────┐  bus   ┌─────────┐      ┌──┴───┐ train ┌────────┐ bus ┌─────────┐
│ Bonn │ ═══════> │ Berlin │ ·····> │ Potsdam │      │ Bonn │━━━━━━►│ Berlin ├┄┄┄┄►│ Potsdam │
└──────┘          └────────┘        └─────────┘      └──────┘       └───┬────┘     └─────────┘
                    !                                                   ┆
                    ! bike                                             bike
                    ∨                                                   ▼
                  ┌────────┐                                        ┌────────┐
                  │  Ulm   │                                        │  Ulm   │
                  └────────┘                                        └────────┘
```

<a id="tin-4_edge_types"></a>
### t/in 4_edge_types

```text
┌───────────────┐              ┌──────────────┐      ┌───────────────┐     ┌──────────────┐
│    Bingen     │ <──────────> │    Mainz     │      │    Bingen     │◄───►│    Mainz     │
└───────────────┘              └──────────────┘      └───────────────┘     └──────────────┘
┌───────────────┐  test-text   ┌──────────────┐      ┌───────────────┐ test-text ┌──────────────┐
│ Bischofswerde │ ───────────> │ Finsterwalde │      │ Bischofswerde ├──────────►│ Finsterwalde │
└───────────────┘              └──────────────┘      └───────────────┘           └──────────────┘
```

<a id="tin-4_endless_loop"></a>
### t/in 4_endless_loop

```text
┌───┐     ┌───┐
│ 1 │ ──> │ 2 │
└───┘     └───┘
┌───┐────┐
│ 3 │  4 │
└───┘────┘

(easy: error: syntax: line 4: nodes of several cells, [ 3|4 ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:3|4))
```

<a id="tin-4_endless_loop_2"></a>
### t/in 4_endless_loop_2

To look at: 150% of the area.

```text
┌───┐     ┌───┐      ┌───┐     ┌───┐
│ 1 │ ──> │ 2 │      │ 1 ├────►│ 2 │
└───┘     └───┘      └───┘     └───┘
┌───┐────┐           ┌───┐
│ 3 │  4 │           │ 3 │
└───┘────┘           └───┘
                     ┌───┐
                     │ 4 │
                     └───┘
```

<a id="tin-4_flow"></a>
### t/in 4_flow

```text
                   ┌────────┐                            ┌────────┐     ┌───────────────┐     ┌────────────┐
                   │ Passau │                            │ Passau ├────►│    Siegen     ├────►│ Regensburg │
                   └────────┘                            └────────┘     └───────┬───────┘     └────────────┘
                     │                                                          │
                     │                                                          │
                     ∨                                                          ▼
┌────────────┐     ┌────────┐     ┌───────────────┐                     ┌───────────────┐
│ Regensburg │ <── │ Siegen │ ──> │ Aschaffenburg │                     │ Aschaffenburg │
└────────────┘     └────────┘     └───────────────┘                     └───────────────┘
```

<a id="tin-4_flow_chain"></a>
### t/in 4_flow_chain

To look at: 146% of the area.

```text
┌─────────┐     ┌────────┐      ┌────────┐     ┌─────────┐     ┌─────┐
│  Bonn   │ ──> │ Berlin │      │  Bonn  ├────►│ Cottbus ├────►│ Ulm │
└─────────┘     └────────┘      └───┬────┘     └─────────┘     └─────┘
  │                                 │
  │                                 │
  ∨                                 ▼
┌─────────┐     ┌────────┐      ┌────────┐
│ Cottbus │ ──> │  Ulm   │      │ Berlin │
└─────────┘     └────────┘      └────────┘
```

<a id="tin-4_invisible"></a>
### t/in 4_invisible

```text
                                                             ┌───────────────────────┐
  ┌─────────────────────┐                                    ▼                       │
  ∨                     │                            ┌───────────────┐     ┌─────────┴─────────┐     ┌───────┐     ┌────────┐
┌───────────────┐                    ┌────────┐      │ Bischofswerda ├────►│ You don't see me! ├────►│ Borna ├────►│ Bremen │
│ Bischofswerda │ ──>       ──>  ──> │ Bremen │      └───────────────┘     └───────────────────┘     └───────┘     └────────┘
└───────────────┘                    └────────┘
```

<a id="tin-4_joint"></a>
### t/in 4_joint

```text
     ┌───┐┌───┐      ┌───┐     ┌───┐
     │ U ││ C │      │ U │◄────┤ B ├─┐
     └───┘└───┘      └───┘     └───┘ │
       ∧    ∧                        │
       │    │                        │
       │    │                        ▼
┌───┐┌───┐  │        ┌───┐         ┌───┐
│ A ││ B │  │        │ A ├────────►│ C │
└───┘└───┘  │        └───┘         └───┘
  │    │    │
  └────┴────┘
```

<a id="tin-4_joint_bug_flags"></a>
### t/in 4_joint_bug_flags

```text
┌───┐                 ┌───┐     ┌───┐     ┌───┐
│ E │                 │ B │◄───►│ E │◄───►│ C │
└───┘                 └───┘     └───┘     └───┘
  ∧                               ▲
  │                               │
  │                               ▼
  │                             ┌───┐
  │        ┌───┐                │ D │
  └────┬─> │ B │                └───┘
       │   └───┘
       │
       │
       │
       │   ┌───┐
       ├─> │ C │
       │   └───┘
       │
       │
       │
       │   ┌───┐
       └─> │ D │
           └───┘
```

<a id="tin-4_list_attr"></a>
### t/in 4_list_attr

```text
           test                                                                       ┌────────┐ test ┌──────────────────┐
  ┌─────────────────────────────────────────────────────────┐                       ┌─┤  Bonn  ├─────►│ Frankfurt (Oder) │
  │                                                         ∨                       │ └────────┘      └──────────────────┘
┌−−−−−−−−┐  test   ┌·-··-··-··-┐  test   ┌−−−−−−┐  test   ┌·-··-··-··-··-··-·┐      │            test          ▲
╎ Berlin ╎ ──────> │ Frankfurt │ <────── ╎ Bonn ╎ ──────> │ Frankfurt (Oder) │      │     ┌────────────────────┘
└−−−−−−−−┘         └·-··-··-··-┘         └−−−−−−┘         └·-··-··-··-··-··-·┘      │     │
                                                                                    │ ┌───┴────┐ test ┌──────────────────┐
                                                                                    │ │ Berlin ├─────►│    Frankfurt     │
                                                                                    │ └────────┘      └──────────────────┘
                                                                                    │    test                  ▲
                                                                                    └──────────────────────────┘
```

<a id="tin-4_lists"></a>
### t/in 4_lists

```text
                                                             ┌──────┐     ┌───────────┐
  ┌───────────────────────────────────────┐                ┌─┤ Bonn ├────►│ Frankfurt │
  │                                       ∨                │ └──────┘     └───────────┘
┌──────┐     ┌────────┐     ┌─────┐     ┌───────────┐      │                    ▲
│ Bonn │ ──> │ Berlin │ <── │ Ulm │ ──> │ Frankfurt │      │    ┌───────────────┘
└──────┘     └────────┘     └─────┘     └───────────┘      │    │
                                                           │ ┌──┴───┐     ┌───────────┐
                                                           │ │ Ulm  ├────►│  Berlin   │
                                                           │ └──────┘     └───────────┘
                                                           │                    ▲
                                                           └────────────────────┘
```

<a id="tin-4_minlen"></a>
### t/in 4_minlen

```text
┌─────────┐          ┌─────────┐          ┌─────────┐      ┌─────────┐     ┌─────────┐     ┌─────────┐
│ Potsdam │ <─────── │ Berlin  │ ───────> │ Cottbus │      │ Leipzig │◄────┤ Berlin  ├────►│ Potsdam │
└─────────┘          └─────────┘          └─────────┘      └─────────┘     └────┬────┘     └─────────┘
                       │                                                        │
                       │                                                        │
                       │                                                        ▼
                       │                                                   ┌─────────┐
                       │                                                   │ Cottbus │
                       ∨                                                   └─────────┘
                     ┌─────────┐
                     │ Leipzig │
                     └─────────┘
```

<a id="tin-4_near"></a>
### t/in 4_near

```text
┌──────┐     ┌────────┐     ┌───────┐      ┌───────┐
│ Bonn │ ──> │ Berlin │ ──> │ Koeln │      │ Bonn  ├─────────┐
└──────┘     └────────┘     └───────┘      └───────┘         │
               ∧                                             │
               │                                             │
               │                                             ▼
             ┌────────┐                    ┌───────┐     ┌────────┐     ┌───────┐
             │ Essen  │                    │ Essen ├────►│ Berlin ├────►│ Koeln │
             └────────┘                    └───────┘     └────────┘     └───────┘
```

<a id="tin-4_node_edge"></a>
### t/in 4_node_edge

```text
┌───┐      test                ┌───┐      ┌───┐     ┌──────┐     ┌──┐     ┌───┐
│ A │ ────--------─────---───> │ B │      │ A ├─────┤ test ├─────┤  ├────►│ B │
└───┘                          └───┘      └───┘     └──────┘     └──┘     └───┘
```

<a id="tin-4_nodes_5_edges"></a>
### t/in 4_nodes_5_edges

```text
                                                                                   ┌──────────────────────────────────────┐
  ┌────────────────────────────────────────┐                                       │                                      ▼
  │                                        ∨                                ┌──────┴───────┐     ┌─────────────┐     ┌─────────┐     ┌───────────┐
┌──────────────┐     ┌─────────────┐     ┌─────────┐     ┌───────────┐      │ Default Page ├────►│ Test Search ├────►│ Sign Up ├────►│ Main Page │
│ Default Page │ ──> │ Test Search │ ──> │ Sign Up │ ──> │ Main Page │      └──────┬───────┘     └─────────────┘     └─────────┘     └───────────┘
└──────────────┘     └─────────────┘     └─────────┘     └───────────┘             ┆                                                       ▲
  :                                                        ∧                       └┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┘
  └························································┘
```

<a id="tin-4_nodes_6_edges"></a>
### t/in 4_nodes_6_edges

```text
                                                                                 ┌────────────────────────────────────────────────────────────────┐
  ┌─────────────────────────────────────────────────────────────┐                │                                                                │
  │                                                             │                │        ┌──────────────────────────────────────┐                │
  │                                                             │                │        │                                      ▼                ▼
  │    ┌────────────────────────────────────────┐               │                │ ┌──────┴───────┐     ┌─────────────┐     ┌─────────┐     ┌───────────┐
  │    │                                        ∨               ∨                └─┤ Default Page ├────►│ Test Search ├────►│ Sign Up ├────►│ Main Page │
  │  ┌──────────────┐     ┌─────────────┐     ┌─────────┐     ┌───────────┐        └──────┬───────┘     └─────────────┘     └─────────┘     └───────────┘
  └─ │ Default Page │ ──> │ Test Search │ ──> │ Sign Up │ ──> │ Main Page │               │                                                       ▲
     └──────────────┘     └─────────────┘     └─────────┘     └───────────┘               └───────────────────────────────────────────────────────┘
       │                                                        ∧
       └────────────────────────────────────────────────────────┘
```

<a id="tin-4_nodes_edge"></a>
### t/in 4_nodes_edge

```text
┌───┐      test        ┌───┐      ┌───┐
│ A │ ────--------───> │ B │      │ A ├────────┐
└───┘                  └───┘      └───┘        │
            ∧                                  │
            │                                  │
            │                                  │
          ┌──────┐                ┌───┐     ┌──┴───┐     ┌───┐
          │  C   │                │ C ├────►│ test ├────►│ B │
          └──────┘                └───┘     └──────┘     └───┘
```

<a id="tin-4groups"></a>
### t/in 4groups

```text
┌−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−┐      ┌─ German Cities ──────────────┐
╎ German Cities                    ╎      │                              │
╎                                  ╎      │ ┌───────────┐     ┌────────┐ │
╎ ┌─────────────┐       ┌────────┐ ╎      │ │ Cuxhaven  ├────►│ Bremen │ │
╎ │  Cuxhaven   │ ────> │ Bremen │ ╎      │ └───────────┘     └────────┘ │
╎ └─────────────┘       └────────┘ ╎      │                              │
╎                                  ╎      │                              │
╎                  −−−−−−−−−−−−−−−−┘      │                              │
╎ ┌─────────────┐ ╎                       │ ┌───────────┐                │
╎ │  Flensburg  │ ╎                       │ │  Hamburg  │                │
╎ └─────────────┘ ╎                       │ └───────────┘                │
╎ ┌─────────────┐ ╎                       │                              │
╎ │   Hamburg   │ ╎                       │                              │
╎ └─────────────┘ ╎                       │                              │
╎                 ╎                       │ ┌───────────┐                │
└−−−−−−−−−−−−−−−−−┘                       │ │ Flensburg │                │
                                          │ └───────────┘                │
                                          │                              │
                                          └──────────────────────────────┘
```

<a id="tin-4groups_class"></a>
### t/in 4groups_class

```text
┌-·-·-·-·-·-·-·-·-·-·-·-·-·-·-·-·-·┐      ┌─ German Cities ──────────────┐
! German Cities                    !      │                              │
!                                  !      │ ┌───────────┐     ┌────────┐ │
! ┌─────────────┐       ┌────────┐ !      │ │ Cuxhaven  ├────►│ Bremen │ │
! │  Cuxhaven   │ ────> │ Bremen │ !      │ └───────────┘     └────────┘ │
! └─────────────┘       └────────┘ !      │                              │
!                                  !      │                              │
!                  -·-·-·-·-·-·-·-·┘      │                              │
! ┌─────────────┐ !                       │ ┌───────────┐                │
! │  Flensburg  │ !                       │ │  Hamburg  │                │
! └─────────────┘ !                       │ └───────────┘                │
! ┌─────────────┐ !                       │                              │
! │   Hamburg   │ !                       │                              │
! └─────────────┘ !                       │                              │
!                 !                       │ ┌───────────┐                │
└-·-·-·-·-·-·-·-·-┘                       │ │ Flensburg │                │
                                          │ └───────────┘                │
                                          │                              │
                                          └──────────────────────────────┘
```

<a id="tin-4nodes"></a>
### t/in 4nodes

```text
┌───────────┐     ┌────────┐     ┌─────────┐      ┌───────────┐     ┌────────┐     ┌─────────┐
│   Bonn    │ ──> │ Berlin │ ··> │ Cottbus │      │   Bonn    ├────►│ Berlin ├┄┄┄┄►│ Cottbus │
└───────────┘     └────────┘     └─────────┘      └─────┬─────┘     └────────┘     └─────────┘
  │                                                     │
  │                                                     │
  ∨                                                     ▼
┌───────────┐                                     ┌───────────┐
│ Frankfurt │                                     │ Frankfurt │
└───────────┘                                     └───────────┘
```

<a id="tin-5_a-star_bug"></a>
### t/in 5_a-star_bug

```text
┌───┐                         ┌───┐
│ 5 │                         │ 2 │
└───┘                         └───┘
│   │     ┌───┐───┐────┐      ┌───┐     ┌───┐
│   │     │ 2 │ 3 │  4 │      │ 4 ├────►│ 1 │
│ 1 │     └───┘───┘────┘      └───┘     └───┘
│   │                │        ┌───┐
│   │ <──────────────┘        │ 3 │
└───┘                         └───┘
                              ┌───┐
                              │ 5 │
                              └───┘
```

<a id="tin-5_arrow_styles"></a>
### t/in 5_arrow_styles

```text
     ┌──────────────┐                                 ┌──────────────────┐
     │    Hagnau    │ ───────┐                        │                  │
     └──────────────┘        │                    ┌───┴────┐     ┌───────┴───────┐
       │                     │                    │ Mainau ├─────┤ Unteruhlingen │◄────────────────┐
       │                     │                    └────────┘     └───────────────┘                 │
       │                     │                                                                     │
       │                     │                        ┌─────────────────────────────────────┐      │
     ┌──────────────┐      ┌───────────────┐          │                                     │      │
  ┌▷ │ Oberuhlingen │ ◀──▶ │   Uhlingen    │      ┌───┴────┐     ┌───────────────┐     ┌────┴─────┐│
  │  └──────────────┘      └───────────────┘      │ Hagnau ├─────┤ Oberuhlingen  │◄───►│ Uhlingen ││
  │                                               └────────┘     └───────────────┘     └──────────┘│
  │    ┌─────────────────────┐                                           ▲                         │
  │    │                     │                                           └─────────────────────────┘
  │  ┌──────────────┐      ┌⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯┐
  │  │    Mainau    │ ──── ⋮ Unteruhlingen ⋮
  │  └──────────────┘      └⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯┘
  │                          △
  └──────────────────────────┘
```

<a id="tin-5_flow"></a>
### t/in 5_flow

To look at: 136% of the area.

```text
┌─────────┐     ┌───────────┐                  ┌────────┐     ┌─────────┐     ┌───────────┐     ┌─────┐
│  Bonn   │ ──> │  Berlin   │                  │  Bonn  ├────►│ Cottbus ├────►│ Moselkern ├────►│ Ulm │
└─────────┘     └───────────┘                  └───┬────┘     └─────────┘     └───────────┘     └─────┘
  │                                                │
  │                                                │
  ∨                                                ▼
┌─────────┐     ┌───────────┐     ┌─────┐      ┌────────┐
│ Cottbus │ ──> │ Moselkern │ ──> │ Ulm │      │ Berlin │
└─────────┘     └───────────┘     └─────┘      └────────┘
```

<a id="tin-5_group_repair"></a>
### t/in 5_group_repair

```text
┌−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−┐                            ┌────────────────────────────────────────────────┐
╎ DMZ:                          ╎                            │                                                │
╎                               ╎                        ┌───┴───┐     ┌─ DMZ: ───────────────────────────────│──────┐
╎ ┌────────┐       ┌──────────┐ ╎     ┌─────────┐        │ Check │     │                                      │      │
╎ │ Server │ <──── │  Proxy   │ ╎ ──> │  Check  │        └───────┘     │                                      │      │
╎ └────────┘       └──────────┘ ╎     └─────────┘            ▲         │                                      ▼      │
╎                    │          ╎                            │         │ ┌────────┐     ┌──────────┐     ┌─────────┐ │
└−−−−−−−−−−−−−−−−    │          ╎                            └───────────┤ Proxy  ├────►│ Database ├────►│ Backend │ │
                 ╎   │          ╎       │                              │ └───┬────┘     └──────────┘     └─────────┘ │
                 ╎   │          ╎       │                              │     │                                       │
                 ╎   │          ╎       ∨                              │     │                                       │
                 ╎   │           −−−−−−−−−−−−−−−−−┐                    │     ▼                                       │
                 ╎   ∨                            ╎                    │ ┌────────┐                                  │
                 ╎ ┌──────────┐       ┌─────────┐ ╎                    │ │ Server │                                  │
                 ╎ │ Database │ ────> │ Backend │ ╎                    │ └────────┘                                  │
                 ╎ └──────────┘       └─────────┘ ╎                    │                                             │
                 ╎                                ╎                    └─────────────────────────────────────────────┘
                 └−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−┘
```

<a id="tin-5_group_split"></a>
### t/in 5_group_split

```text
                                                            ┌─ test: ─────────────────────────────────────────────────┐     ┌─────┐
    ┌────────────────────────────────────────────┐          │                                                         │     │ Ulm │
    │                                            │          │                                                         │     └─────┘
┌−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−┐  │          │                                                         │        ▲
╎ test:                                       ╎  │          │    ┌─────────────────────────────────────────────────────────────┘
╎                                             ╎  │          │    │                                                    │
╎ ┌──────┐     ┌────────┐       ┌───────────┐ ╎  │          │ ┌──┴───┐     ┌────────┐     ┌───────────┐     ┌───────┐ │
╎ │ Bonn │ ──> │ Berlin │ ────> │ Frankfurt │ ╎  │          │ │ Bonn ├────►│ Berlin ├────►│ Frankfurt ├────►│ Hagen │ │
╎ └──────┘     └────────┘       └───────────┘ ╎  │          │ └──────┘     └────────┘     └───────────┘     └───────┘ │
╎                                 │           ╎  │          │                                                         │
└−−−−−−−−−−−−−−−−−−−−−−−−−−−−−    │           ╎  │          └─────────────────────────────────────────────────────────┘
                              ╎   │           ╎  │
                              ╎   │           ╎  │
                              ╎   ∨           ╎  ∨
                              ╎ ┌───────────┐ ╎┌─────┐
                              ╎ │   Hagen   │ ╎│ Ulm │
                              ╎ └───────────┘ ╎└─────┘
                              ╎               ╎
                              └−−−−−−−−−−−−−−−┘
```

<a id="tin-5_joint"></a>
### t/in 5_joint

```text
                                ┌─────────┐      ┌──────────┐     ┌──────────┐     ┌────────┐
                                │ Zwickau │      │ Cuxhaven │◄────┤ Hannover ├────►│ Aachen │
                                └─────────┘      └────┬─────┘     └────┬─────┘     └───┬────┘
                                  ∧                   │                │               │
                                  │                   │                │               │
                                  │                   ▼                ▼               │
┌──────────────────────────────┐  │              ┌──────────┐     ┌──────────┐         │
│           Hannover           │  │              │ Zwickau  │◄────┤  Berlin  │         │
└──────────────────────────────┘  │              └──────────┘     └──────────┘         │
  │         │         │           │                   ▲                                │
  │         │         │           │                   └────────────────────────────────┘
  ∨         ∨         ∨           │
┌────────┐┌────────┐┌──────────┐  │
│ Aachen ││ Berlin ││ Cuxhaven │  │
└────────┘└────────┘└──────────┘  │
  │         │         │           │
  └─────────┴─────────┴───────────┘
```

<a id="tin-5_joint_bug2"></a>
### t/in 5_joint_bug2

To look at: 160% of the area.

```text
┌─────────────┐┌───┐        ┌─────────────────────────────┐
│      A      ││ E │        ▼                             ▼
└─────────────┘└───┘      ┌───┐     ┌───┐     ┌───┐     ┌───┐
  ∧    ∧    ∧    ∧        │ A │◄───►│ B │◄───►│ E │◄───►│ C │
  │    │    │    │        └───┘     └───┘     └───┘     └───┘
  │    │    │    │          ▲                   ▲
  ∨    ∨    ∨    │          │                   │
┌───┐┌───┐┌───┐  │          ▼                   │
│ B ││ C ││ D │  │        ┌───┐                 │
└───┘└───┘└───┘  │        │ D │◄────────────────┘
  ∧    ∧    ∧    │        └───┘
  └────┴────┴────┘
```

<a id="tin-5_joint_label"></a>
### t/in 5_joint_label

```text
┌───────────┐                 travel    ┌────────┐      ┌────────┐   travel
│  Aachen   │ ──────┬─────────────────> │ Zittau │      │ Aachen ├────────────┐
└───────────┘       │                   └────────┘      └────────┘            │
                    │                                                         │
                    │ travel                                                  │
                    │                                                         ▼
┌───────────┐       │                                   ┌────────┐ travel ┌────────┐ travel ┌───────────┐
│  Dachau   │ ──────┤                                   │ Dachau ├───────►│        │◄───────┤  Cottbus  │
└───────────┘       │                                   └────────┘        │        │        └───────────┘
                    │                                                     │        │
                    │ travel                                              │ Zittau │
                    │                                                     │        │
┌───────────┐       │                                                     │        │ travel ┌───────────┐
│ Buxtehude │ ──────┤                                                     │        │◄───────┤ Buxtehude │
└───────────┘       │                                                     └────────┘        └───────────┘
                    │
                    │ travel
                    │
┌───────────┐       │
│  Cottbus  │ ──────┘
└───────────┘
```

<a id="tin-5_long_edge_labels"></a>
### t/in 5_long_edge_labels

To look at: 155% of the area.

```text
      very long edge label                                                  very long edge label
  ┌───────────────────────────────────────┐          ┌────────────────────────────────────────────────────────────────┐
  │                                       ∨          │                                                                ▼
┌───┐     ┌───┐     ┌───┐     ┌───┐     ┌───┐      ┌─┴─┐     ┌───┐     ┌────────────────────────────┐     ┌───┐     ┌───┐
│ A │ ──> │ B │ ──> │ C │ ──> │ D │ ──> │ E │      │ A ├────►│ B ├────►│             C              ├────►│ D ├────►│ E │
└───┘     └───┘     └───┘     └───┘     └───┘      └───┘     └───┘     └────────────────────────────┘     └───┘     └─┬─┘
  ∧   another very long edge label        │          ▲                  another very long edge label                  │
  └───────────────────────────────────────┘          └────────────────────────────────────────────────────────────────┘
```

<a id="tin-5_multicell"></a>
### t/in 5_multicell

```text
                 ┌─────────┐                       ┌─────────┐     ┌─────────┐
                 │ Client1 │                       │ Client1 │     │ Client2 │
                 └─────────┘                       └─────────┘     └─────────┘
                   ∧                                    ▲               ▲
                   │                                    │               │
                   │                                    ▼               ▼
                   ∨                               ┌─────────────────────────┐     ┌─────────┐
┌─────────┐      ┌─────────┐      ┌─────────┐      │          Proxy          │◄───►│ Client3 │
│ Client3 │ <──> │  Proxy  │ <──> │ Client2 │      └─────────────────────────┘     └─────────┘
└─────────┘      └─────────┘      └─────────┘           ▲
                   ∧                                    │
                   │                                    ▼
                   │                               ┌─────────┐
                   ∨                               │ Client  │
                 ┌─────────┐                       └─────────┘
                 │ Client  │
                 └─────────┘
```

<a id="tin-5_offsets"></a>
### t/in 5_offsets

```text
┌───┐     ┌───┐                          ┌───┐     ┌───┐     ┌───┐     ┌───┐     ┌───┐
│ E │ <── │ D │                          │ A ├────►│ B ├────►│ C ├────►│ D ├────►│ E │
└───┘     └───┘                          └───┘     └───┘     └───┘     └───┘     └───┘
            ∧  ┌───┐
            └─ │ C │
               └───┘
                 ∧  ┌───┐
                 └─ │ B │
                    └───┘
                      ∧       ┌───┐
                      └────── │ A │
                              └───┘
```

<a id="tin-5_offsets_2"></a>
### t/in 5_offsets_2

```text
┌───┐     ┌───┐                                      ┌──────────────┐
│ E │ ──> │ D │ ─┐                                   │              │
└───┘     └───┘  ∨                       ┌───┐     ┌─┴─┐            │
            │  ┌───┐                     │ E ├────►│ D ├───────┐    │
            └> │ C │ <┐                  └───┘     └───┘       │    │
               └───┘  │                                        │    │
                 ∧  ┌───┐                  ┌─────────┐         │    │
                 └─ │ B │ ──────┐          ▼         │         ▼    │
                    └───┘       ∨        ┌───┐     ┌─┴─┐     ┌───┐  │
                      ∧       ┌───┐      │ A ├────►│ B ├────►│   │◄─┘
                      └────── │ A │      └───┘     └─┬─┘     │   │
                              └───┘                  │       │   │
                                                     └──────►│ C │
                                                             │   │
                                                             │   │
                                                             │   │
                                                             └───┘
```

<a id="tin-5_rounded"></a>
### t/in 5_rounded

```text
╭⋯⋯⋯⋯⋯⋯⋯⋯⋯╮     ╭−−−−−−−−−╮      ══════════       ━━━━━━━━━━      ╭───────────╮
⋮ Pullach ⋮     ╎ Parsing ╎     ║  Pankow  ║     ┃ Pullheim ┃     │ Paderborn │
⋮         ⋮ ──> ╎         ╎ ──> ║ (Berlin) ║ ──> ┃          ┃ ──> │           │
╰⋯⋯⋯⋯⋯⋯⋯⋯⋯╯     ╰−−−−−−−−−╯      ══════════       ━━━━━━━━━━      ╰───────────╯

┌─────────┐     ┌─────────┐     ┌──────────┐     ┌──────────┐     ┌───────────┐
│ Pullach ├────►│ Parsing ├────►│  Pankow  ├────►│ Pullheim ├────►│ Paderborn │
│         │     │         │     │ (Berlin) │     │          │     │           │
└─────────┘     └─────────┘     └──────────┘     └──────────┘     └───────────┘
```

<a id="tin-5_tree_joint"></a>
### t/in 5_tree_joint

To look at: 175% of the area.

```text
┌───┐                            ┌────┐
│ A │                            │ A4 │
└───┘                            └────┘
  │       ┌────┐                   ▲
  ├─────> │ A1 │                   │
  │       └────┘                   │
  │       │    │      ┌────┐     ┌─┴──┐     ┌────┐
  ├─────> │ A2 │      │ A3 │◄────┤ A  ├────►│ A1 │
  │       └────┘      └────┘     └─┬──┘     └────┘
  │       │    │                   │
  ├─────> │ A3 │                   │
  │       └────┘                   ▼
  │       │    │                 ┌────┐
  └─────> │ A4 │                 │ A2 │
          └────┘                 └────┘
```

<a id="tin-6_autosplit_class"></a>
### t/in 6_autosplit_class

```text
┌───┐     ┌────────┐────┐───┐
│ 1 │ ──> │   D    │  B │ C │
└───┘     └────────┘────┘───┘
            ∧
            │
            │
          ┌───┐     ┌───┐
          │ 2 │ ──> │ 3 │
          └───┘     └───┘

(easy: error: syntax: line 7: nodes of several cells, [ A|B|C ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:A|B|C))
```

<a id="tin-6_chain_10_edges"></a>
### t/in 6_chain_10_edges

To look at: crossings 2 > 1.

```text
                                                                                             ┌─────────────────────────────────────┐
  ┌────────────────────────────────────────────────────────┐                                 │                                     │
  │                                                        │                                 │             ┌───────────────────────┼────────────┐
  │                                                        │                                 │             │                       │            │
  │                            ┌───────────┐               │                              ┌──┴──┐     ┌────┴────┐     ┌─────────┐  │            │
  │                            │           ∨               ∨                            ┌─┤ Ulm │◄────┤  Bonn   ├────►│ Koblenz │◄─┘            │
┌─────────┐     ┌──────┐     ┌─────┐     ┌─────────┐     ┌────────┐     ┌────────┐      │ └──┬──┘     └─────────┘     └────┬────┘               │
│ Koblenz │ <── │ Bonn │ ──> │ Ulm │ ──> │ Bautzen │ ──> │        │ ──> │ Kassel │      │    │                             │                    │
└─────────┘     └──────┘     └─────┘     └─────────┘     │        │     └────────┘      │    │ ┌───────┐                   │                    │
  ∧               │            │           │             │        │                     │    │ │       ▼                   ▼                    │
  │               │            │           └───────────> │ Berlin │                     │    │ │  ┌─────────┐         ┌─────────┐     ┌────────┐│
  │               │            │                         │        │                     │    └─┼─►│ Bautzen ├────────►│         ├────►│ Kassel ││
  │               │            │                         │        │                     │      │  └────┬────┘         │         │     └────────┘│
  └───────────────┼────────────┘                         │        │                     └──────┘       │              │         │               │
                  │                                      └────────┘                                    └─────────────►│ Berlin  │◄──────────────┘
                  │                                        ∧                                                          │         │
                  └────────────────────────────────────────┘                                                          │         │
                                                                                                                      │         │
                                                                                                                      └─────────┘
```

<a id="tin-6_chained"></a>
### t/in 6_chained

```text
                                                                                ┌──────────────────────────────────────────┐
  ┌───────────────────────────────────────────┐                                 │                                          ▼
  │                                           ∨                            ┌────┴────┐     ┌─────┐     ┌─────────┐     ┌────────┐     ┌────────┐
┌─────────┐     ┌─────┐     ┌─────────┐     ┌────────┐     ┌────────┐      │  Bonn   ├────►│ Ulm ├────►│ Bautzen ├────►│ Berlin ├────►│ Kassel │
│  Bonn   │ ──> │ Ulm │ ──> │ Bautzen │ ──> │ Berlin │ ──> │ Kassel │      └────┬────┘     └──┬──┘     └─────────┘     └────────┘     └────────┘
└─────────┘     └─────┘     └─────────┘     └────────┘     └────────┘           │             │
  │               │                                                             │             │
  │               │                                                             ▼             │
  ∨               │                                                        ┌─────────┐        │
┌─────────┐       │                                                        │ Koblenz │◄───────┘
│ Koblenz │ <─────┘                                                        └─────────┘
└─────────┘
```

<a id="tin-6_empty_row"></a>
### t/in 6_empty_row

```text
┌───┐     ┌───┐
│ A │ ──> │ C │
└───┘     └───┘
│   │     │   │
└───┘     └───┘
│ B │     │ D │
└───┘     └───┘

(easy: error: syntax: line 1: nodes of several cells, [ A|| ||B ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:A|| ||B))
```

<a id="tin-6_fanout"></a>
### t/in 6_fanout

```text
┌─────────────┐     ┌─────────────┐          ┌──────────────┐      ┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│ Hello World │ ──> │ /dev/fanout │ ─┬─────> │ Hello World! │      │ Hello World  ├────►│              ├────►│ Hello World! │
└─────────────┘     └─────────────┘  │       └──────────────┘      └──────────────┘     │              │     └──────────────┘
                                     │       ┌──────────────┐                           │              │
                                     ├─────> │ Hello World! │                           │ /dev/fanout  │
                                     │       └──────────────┘                           │              │
                                     │       ┌──────────────┐      ┌──────────────┐     │              │     ┌──────────────┐
                                     ├─────> │ Hello World! │      │ Hello World! │◄────┤              ├────►│ Hello World! │
                                     │       └──────────────┘      └──────────────┘     └──────┬───────┘     └──────────────┘
                                     │       ┌──────────────┐                                  │
                                     └─────> │ Hello World! │                                  │
                                             └──────────────┘                                  ▼
                                                                                        ┌──────────────┐
                                                                                        │ Hello World! │
                                                                                        └──────────────┘
```

<a id="tin-6_group_align"></a>
### t/in 6_group_align

```text
┌−−−−−−−−−−−−−−−−−−−−−−−−−−┐      ┌─ Left: ─────────┐
╎ Left:                    ╎      │                 │
╎                          ╎      │ ┌───┐     ┌───┐ │
╎ ┌─────┐         ┌──────┐ ╎      │ │ A ├────►│ B │ │
╎ │  A  │ ──────> │  B   │ ╎      │ └───┘     └───┘ │
╎ └─────┘         └──────┘ ╎      │                 │
╎                          ╎      └─────────────────┘
└−−−−−−−−−−−−−−−−−−−−−−−−−−┘      ┌─ Right: ────────┐
┌−−−−−−−−−−−−−−−−−−−−−−−−−−┐      │                 │
╎                   Right: ╎      │ ┌───┐     ┌───┐ │
╎                          ╎      │ │ C ├────►│ D │ │
╎ ┌─────┐         ┌──────┐ ╎      │ └───┘     └───┘ │
╎ │  C  │ ──────> │  D   │ ╎      │                 │
╎ └─────┘         └──────┘ ╎      └─────────────────┘
╎                          ╎      ┌─ Center: ───────┐
└−−−−−−−−−−−−−−−−−−−−−−−−−−┘      │                 │
┌−−−−−−−−−−−−−−−−−−−−−−−−−−┐      │ ┌───┐     ┌───┐ │
╎         Center:          ╎      │ │ E ├────►│ F │ │
╎                          ╎      │ └───┘     └───┘ │
╎ ┌─────┐         ┌──────┐ ╎      │                 │
╎ │  E  │ ──────> │  F   │ ╎      └─────────────────┘
╎ └─────┘         └──────┘ ╎
╎                          ╎
└−−−−−−−−−−−−−−−−−−−−−−−−−−┘
```

<a id="tin-6_joint"></a>
### t/in 6_joint

```text
┌──────────┐           ┌──────┐     ┌──────┐      ┌─────────┐
│  Hagen   │ ──────┬─> │ Bonn │ ──> │ Prag │      │  Hanau  ├──────────┐
└──────────┘       │   └──────┘     └──────┘      └─────────┘          │
                   │                                                   │
                   │                                                   │
                   │                                                   ▼
┌──────────┐       │                              ┌─────────┐     ┌──────────┐     ┌───────┐
│ Hannover │ ──────┤                              │ Hamburg ├────►│          ├────►│ Prag  │
└──────────┘       │                              └─────────┘     │          │     └───────┘
                   │                                              │          │
                   │                                              │   Bonn   │
                   │                                              │          │
┌──────────┐       │                                              │          │     ┌───────┐
│ Hamburg  │ ──────┤                                              │          │◄────┤ Hagen │
└──────────┘       │                                              └──────────┘     └───────┘
                   │                                                   ▲
                   │                                                   │
                   │                                                   │
┌──────────┐       │                                              ┌────┴─────┐
│  Hanau   │ ──────┘                                              │ Hannover │
└──────────┘                                                      └──────────┘
```

<a id="tin-6_multicell"></a>
### t/in 6_multicell

```text
                                                          ┌─────────┐
                      ┌─────────┐    ┌─────────┐          ▼         │
                      │         ∨    ∨         │        ┌───┐     ┌─┴─┐     ┌───┐     ┌───┐     ┌───┐
┌───┐     ┌───┐     ┌───┐     ┌────────┐     ┌───┐      │ G │ ┌───┤ A ├────►│   ├────►│   ├────►│ D │
│ G │ <── │   │ ──> │   │ ──> │   C    │ ──> │ D │      └───┘ │   └─┬─┘     │   │     │   │     └─┬─┘
└───┘     │ A │     │ B │     └────────┘     └───┘            │     │       │   │     │   │       │
          │   │     │   │       ∧                             │     └──────►│ B ├────►│ C │◄──────┘
          │   │ ──> │   │ ──────┘                             │             │   │     │   │
          └───┘     └───┘                                     │  ┌───┐      │   │     │   │
            │                                                 └─►│ F │      │   ├────►│   │
            │                                                    └───┘      └───┘     └───┘
            ∨
          ┌───┐
          │ F │
          └───┘
```

<a id="tin-6_multicell_offset"></a>
### t/in 6_multicell_offset

```text
          ┌──────┐                ┌──────┐     ┌───┐
          │  E   │                │ Wide ├────►│ B │
          └──────┘                └──┬───┘     └───┘
            ∧                        │
            │                        │
            │                        ▼
          ┌──────┐                ┌──────┐
          │ High │                │  C   │
          └──────┘                └──────┘
            │                     ┌──────┐     ┌───┐
            │                     │ High ├────►│ D │
            ∨                     └──┬───┘     └───┘
          ┌──────┐                   │
          │  D   │                   │
          └──────┘                   ▼
┌───┐     ┌──────┐     ┌───┐      ┌──────┐
│ C │ <── │ Wide │ ──> │ B │      │  E   │
└───┘     └──────┘     └───┘      └──────┘
```

<a id="tin-6_nested_groups"></a>
### t/in 6_nested_groups

```text
┌−−−−−−−−−−−−−−−−−−−−−┐      ┌─ Outer ─────────────┐
╎ Inner 1             ╎      │                     │
╎                     ╎      │ ┌───┐     ┌───┐     │
╎ ┌───────┐     ┌───┐ ╎      │ │ E ├────►│ F │     │
╎ │   A   │ ──> │ B │ ╎      │ └───┘     └───┘     │
╎ └───────┘     └───┘ ╎      │                     │
╎                     ╎      │                     │
└−−−−−−−−−−−−−−−−−−−−−┘      │                     │
┌−−−−−−−−−−−−−−−−−−−−−┐      │ ┌─ Inner 1 ───────┐ │
╎ Inner 2             ╎      │ │                 │ │
╎                     ╎      │ │ ┌───┐     ┌───┐ │ │
╎ ┌───────┐     ┌───┐ ╎      │ │ │ A ├────►│ B │ │ │
╎ │   C   │ ──> │ D │ ╎      │ │ └───┘     └───┘ │ │
╎ └───────┘     └───┘ ╎      │ │                 │ │
╎                     ╎      │ └─────────────────┘ │
└−−−−−−−−−−−−−−−−−−−−−┘      │                     │
┌−−−−−−−−−−−−−−−−−−−−−┐      │                     │
╎ Outer               ╎      │                     │
╎                     ╎      │ ┌─ Inner 2 ───────┐ │
╎ ┌───────┐     ┌───┐ ╎      │ │                 │ │
╎ │   E   │ ──> │ F │ ╎      │ │ ┌───┐     ┌───┐ │ │
╎ └───────┘     └───┘ ╎      │ │ │ C ├────►│ D │ │ │
╎                     ╎      │ │ └───┘     └───┘ │ │
└−−−−−−−−−−−−−−−−−−−−−┘      │ │                 │ │
                             │ └─────────────────┘ │
                             │                     │
                             └─────────────────────┘
```

<a id="tin-6_ranks"></a>
### t/in 6_ranks

```text
┌───┐     ┌───┐     ┌───┐      ┌───┐     ┌───┐     ┌───┐     ┌───┐     ┌───┐
│ A │ ──> │ B │ ──> │ C │      │ A ├────►│ B ├────►│ C ├────►│ D ├────►│ E │
└───┘     └───┘     └───┘      └───┘     └───┘     └───┘     └───┘     └─┬─┘
                      │                                                  │
  ┌───────────────────┘                                                  │
  ∨                                                                      │
┌───┐     ┌───┐                                              ┌───┐       │
│ D │ ──> │ E │                                              │ F │◄──────┘
└───┘     └───┘                                              └───┘
            │
  ┌─────────┘
  ∨
┌───┐
│ F │
└───┘
```

<a id="tin-6_split_join_loop"></a>
### t/in 6_split_join_loop

```text
                                                              ┌───┐     ┌───┐     ┌───┐     ┌───┐
  ┌──────────────────────────────────────────────────┐        │ A ├────►│ B ├────►│ C ├────►│ X │
  ∨                                                  │        └───┘     └───┘     └─┬─┘     └─┬─┘
┌───┐     ┌───┐     ┌───┐          ┌───┐           ┌───┐        ▲                   │         │
│ A │ ──> │ B │ ──> │ C │ ─┬─────> │ X │ ──────┬─> │ I │        │                   │         │
└───┘     └───┘     └───┘  │       └───┘       │   └───┘        │                   ▼         ▼
                           │                   │                │                 ┌───┐     ┌───┐
                           │                   │                │                 │ Y ├────►│ I │
                           │                   │                │                 └───┘     └─┬─┘
                           │       ┌───┐       │                │                             │
                           └─────> │ Y │ ──────┘                └─────────────────────────────┘
                                   └───┘
```

<a id="tin-7_cluster"></a>
### t/in 7_cluster

```text
┌───┐─────┐───┐───┐
│ A │ BCD │ E │ F │
└───┘─────┘───┘───┘
│ G │     │ H │
└───┘─────┘───┘

(easy: error: syntax: line 2: nodes of several cells, [ A | BCD | E | F || G | | H ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:A | BCD | E | F || G | | H))
```

<a id="tin-7_star"></a>
### t/in 7_star

```text
             ┌───────────┐                                        ┌───────────┐
             │  Weimar   │                                        │   Kiel    │
             └───────────┘                                        └───────────┘
               ∧                                                        ▲
               │                                                        │
               │                                                        │
┌──────┐     ┌───────────┐     ┌──────────┐      ┌──────────┐     ┌─────┴─────┐     ┌────────┐
│ Kiel │ <── │           │ ──> │  Berlin  │      │ Chemnitz │◄────┤           ├────►│ Berlin │
└──────┘     │  Dachau   │     └──────────┘      └──────────┘     │           │     └────────┘
┌──────┐     │           │     ┌──────────┐                       │           │
│ Ulm  │ <── │           │ ──> │ Chemnitz │                       │  Dachau   │
└──────┘     └───────────┘     └──────────┘                       │           │
               │                                 ┌──────────┐     │           │     ┌────────┐
               │                                 │  Weimar  │◄────┤           ├────►│  Ulm   │
               ∨                                 └──────────┘     └─────┬─────┘     └────────┘
             ┌───────────┐                                              │
             │ Frankfurt │                                              │
             └───────────┘                                              ▼
                                                                  ┌───────────┐
                                                                  │ Frankfurt │
                                                                  └───────────┘
```

<a id="tin-7_tree"></a>
### t/in 7_tree

```text
┌───┐                                                   ┌─────┐
│ A │                                                   │ A21 │
└───┘                                                   └─────┘
  │       ┌────┐                                           ▲
  ├─────> │ A1 │                                           │
  │       └────┘                                           │
  │       ┌────┐                  ┌────┐     ┌────┐     ┌──┴──┐     ┌─────┐
  ├─────> │ A2 │                  │ A3 │◄────┤ A  ├────►│ A2  ├────►│ A23 │
  │       └────┘                  └────┘     └─┬──┘     └──┬──┘     └─────┘
  │         │        ┌─────┐                   │           │
  │         ├──────> │ A23 │                   │           │
  │         │        └─────┘                   ▼           ▼
  │         │        ┌─────┐                 ┌────┐     ┌─────┐
  │         ├──────> │ A21 │                 │ A1 │     │ A22 │
  │         │        └─────┘                 └────┘     └─────┘
  │         │        ┌─────┐
  │         └──────> │ A22 │
  │                  └─────┘
  │       ┌────┐
  └─────> │ A3 │
          └────┘
```

<a id="tin-8_align"></a>
### t/in 8_align

```text
                                                                             My Graph
                               My Graph
                                                                             ┌──────────────┐ aligned ┌───────────┐
  ┌──────────────┐                                                ┌───┐      │    Center    │  left   │           │
  │              │             Left                 center        │   │      │ aligned text ├────────►│ Rightmost │
  │      B       │             align                 align        │ A │      │              │         │           │
  │              │ ─────────>  no border      ──>  no border  ──> │   │      └──────────────┘         └───────────┘
  └──────────────┘                                                └───┘      ┌──────────────┐     ┌───────────┐     ┌───────────┐     ┌───┐
  ┌──────────────┐  aligned   ┌───────────┐                                  │              │     │   Left    │     │  center   │     │   │
  │    Center    │  left      │ Rightmost │                                  │      B       ├────►│   align   ├────►│   align   ├────►│ A │
  │ aligned text │ ─────────> │           │                                  │              │     │ no border │     │ no border │     │   │
  └──────────────┘            └───────────┘                                  └──────────────┘     └───────────┘     └───────────┘     └───┘
┌−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−┐                                ┌─ Nodes: ───────────────────────┐
╎                                    Nodes: ╎                                │                                │
╎                                           ╎                                │ ┌─────────┐ label  ┌─────────┐ │
╎ ┌──────────────┐    label   ┌───────────┐ ╎                                │ │  Right  │ text   │  Left   │ │
╎ │        Right │     text   │ Left      │ ╎                                │ │ Aligned ├───────►│ aligned │ │
╎ │      Aligned │ ─────────> │ aligned   │ ╎                                │ │         │        │         │ │
╎ └──────────────┘            └───────────┘ ╎                                │ └─────────┘        └─────────┘ │
╎                                           ╎                                │                                │
└−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−┘                                └────────────────────────────────┘
```

<a id="tin-8_basename"></a>
### t/in 8_basename

```text
         ┌───┐
         │ 1 │
         └───┘
           │
           │
           ∨
┌───┐───┐────┐
│ A │ B │  C │
└───┘───┘────┘
         ┌───┐
         │ 2 │
         └───┘
           │
           │
           ∨
┌───┐───┐────┐
│ A │ B │  C │
└───┘───┘────┘

(easy: error: syntax: line 1: nodes of several cells, [ A|B|C ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:A|B|C))
```

<a id="tin-8_chain"></a>
### t/in 8_chain

```text
                                          ┌───────────┐
                                          │  Dresden  │
                                          └───────────┘
                                            ∧
                                            │
                                            │
┌──────┐     ┌────────┐     ┌───────┐     ┌───────────┐     ┌──────────┐     ┌─────────┐
│ Bonn │ ──> │ Berlin │ ──> │ Koeln │ ──> │ Frankfurt │ ──> │ Hannover │ ──> │ Hamburg │
└──────┘     └────────┘     └───────┘     └───────────┘     └──────────┘     └─────────┘
                                            │
                                            │
                                            ∨
                                          ┌───────────┐
                                          │ Chemnitz  │
                                          └───────────┘

                                          ┌───────────┐
                                          │  Dresden  │
                                          └───────────┘
                                                ▲
                                                │
                                                │
┌──────┐     ┌────────┐     ┌───────┐     ┌─────┴─────┐     ┌──────────┐     ┌─────────┐
│ Bonn ├────►│ Berlin ├────►│ Koeln ├────►│ Frankfurt ├────►│ Hannover ├────►│ Hamburg │
└──────┘     └────────┘     └───────┘     └─────┬─────┘     └──────────┘     └─────────┘
                                                │
                                                │
                                                ▼
                                          ┌───────────┐
                                          │ Chemnitz  │
                                          └───────────┘
```

<a id="tin-8_endless_loop"></a>
### t/in 8_endless_loop

```text

  ┌───────────────────┐
  │                   ∨
┌───┐     ┌───┐     ┌───┐
│ 1 │ ──> │ 2 │ ──> │ 3 │
└───┘     └───┘     └───┘
┌───┐────┐
│ 3 │  4 │
└───┘────┘
┌───┐────┐────┐
│ 5 │  6 │  7 │
└───┘────┘────┘

(easy: error: syntax: line 6: nodes of several cells, [ 3|4 ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:3|4))
```

<a id="tin-8_flow"></a>
### t/in 8_flow

```text
                       ┌──────────────┐     ┌───────┐
                       │     East     │ ──> │ South │
                       └──────────────┘     └───────┘
                                              │
                                              │
                                              ∨
                       ┌──────────────┐     ┌───────┐
                       │  South Too   │ <── │ West  │
                       └──────────────┘     └───────┘
                         │
                         │
                         ∨
┌────────────────┐     ┌──────────────┐
│  left (south)  │ <── │ right (west) │
└────────────────┘     └──────────────┘
  │
  │
  ∨
┌────────────────┐     ┌──────────────┐
│ east (default) │ ──> │    final     │
└────────────────┘     └──────────────┘

┌──────┐     ┌───────┐     ┌──────┐     ┌───────────┐     ┌──────────────┐     ┌──────────────┐     ┌────────────────┐     ┌───────┐
│ East ├────►│ South ├────►│ West ├────►│ South Too ├────►│ right (west) ├────►│ left (south) ├────►│ east (default) ├────►│ final │
└──────┘     └───────┘     └──────┘     └───────────┘     └──────────────┘     └──────────────┘     └────────────────┘     └───────┘
```

<a id="tin-8_invisible"></a>
### t/in 8_invisible

```text

                              My sample graph




                 ┌────────┐  Test label   ┌───────┐                ┌───────┐
         ╔═════> │  Five  │ ╴╴╴╴╴╴╴╴╴╴╴╴> │ Seven │                │ Eight │
         ║       └────────┘               └───────┘                └───────┘
         ║
         ║
         ║
         ║
         ╚══════════════════════════════════╗
                                            ∨
┌─────┐          ┌────────┐               ┌───────┐  Test label    ┌───────┐
│ Two │          │  One   │ ════════════> │ Three │ <············> │  Six  │
└─────┘          └────────┘               └───────┘                └───────┘
                   :
                   : Test
                   : label
                   ∨
                 ┌────────┐
                 │  Four  │
                 └────────┘

My sample graph

┌──────┐ Test  ┌─────┐     ┌──────────┐     ┌──────┐            ┌───────┐     ┌───────┐
│      │ label │     │     │          │     │      │ Test label │       │     │       │
│ Four │◄┄┄┄┄┄┄┤ One │━━━━►│  Three   │◄━━━►│ Five ├┄┄┄┄┄┄┄┄┄┄┄►│ Seven │     │ Eight │
│      │       │     │     │          │     │      │            │       │     │       │
└──────┘       └─────┘     └──────────┘     └──────┘            └───────┘     └───────┘
                                ▲
                            Test label
                                ▼
┌─────┐                    ┌──────────┐
│ Two │                    │   Six    │
└─────┘                    └──────────┘
```

<a id="tin-8_labels"></a>
### t/in 8_labels

```text

                              My sample graph


                   ┌────────────────────────┐
                   │                        ∨
                 ┌────────┐  Test label   ┌───────┐                ┌───────┐
         ╔═════> │  Five  │ ╴╴╴╴╴╴╴╴╴╴╴╴> │ Seven │ ────────────── │ Eight │
         ║       └────────┘               └───────┘                └───────┘
         ║         │                                                 ∧
         ║         └─────────────────────────────────────────────────┘
         ║
         ║
         ╚══════════════════════════════════╗
                                            ∨
┌─────┐  label   ┌────────┐               ┌───────┐  Test label    ┌───────┐
│ Two │ <─────── │  One   │ ════════════> │ Three │ <············> │  Six  │
└─────┘          └────────┘               └───────┘                └───────┘
                   :
                   : Test
                   : label
                   ∨
                 ┌────────┐
                 │  Four  │
                 └────────┘

My sample graph

                                               ┌────────────────────┐
                                               │                    ▼
┌──────┐ Test  ┌─────┐     ┌──────────┐     ┌──┴───┐            ┌───────┐     ┌───────┐
│      │ label │     │     │          │     │      │ Test label │       │     │       │
│ Four │◄┄┄┄┄┄┄┤ One │━━━━►│  Three   │◄━━━►│ Five ├┄┄┄┄┄┄┄┄┄┄┄►│ Seven ├─────┤ Eight │
│      │       │     │     │          │     │      │            │       │     │       │
└──────┘       └──┬──┘     └──────────┘     └──┬───┘            └───────┘     └───────┘
                  │             ▲              │                                  ▲
                label       Test label         └──────────────────────────────────┘
                  ▼             ▼
               ┌─────┐     ┌──────────┐
               │ Two │     │   Six    │
               └─────┘     └──────────┘
```

<a id="tin-8_optimize_bend"></a>
### t/in 8_optimize_bend

```text
                                                                                                    ┌─────────┐
  ┌············┐                                                                                    │ printf  │
  :            :                                                                                    └─────────┘
  :            :                                                                                         ▲
  :       ┌────┼────────────────────────────────────────────────┐                                    100 times
  ∨       │    :                                                ∨                                        ┆
┌──────┐  │  ┌────────────┐     ┌───────┐     ┌─────────┐     ┌────────┐      ┌─────────┐ Testlabel ┌────┴────┐     ┌────────┐     ┌─────────┐     ┌─────────┐
│ init │  │  │    main    │     │ parse │     │ execute │     │ make a │      │ cleanup │◄──────────┤  main   ├────►│ parse  ├────►│ execute ├────►│ compare │
│      │ ─┘  │            │ ──> │       │ ──> │         │ ──> │ string │      └─────────┘           └────┬────┘     └────────┘     └────┬────┘     └─────────┘
└──────┘     └────────────┘     └───────┘     └─────────┘     └────────┘                                 ┆                              │
               │                                │                                                        ┆                              │
               │ Testlabel                      │                                                        ▼                              │
               ∨                                ∨                                                   ┌─────────┐     ┌────────┐          │
             ┌────────────┐                   ┌─────────┐                                           │  init   ├────►│ make a │◄─────────┘
             │  cleanup   │                   │ compare │                                           │         │     │ string │
             └────────────┘                   └─────────┘                                           └─────────┘     └────────┘
             ┌────────────┐
             │   printf   │
             └────────────┘
```

<a id="tin-8_points"></a>
### t/in 8_points

To look at: 158% of the area.

```text
                                                                             ┌───┐     ┌───┐     ┌───┐     ┌───┐     ┌───┐     ┌───┐     ┌───┐     ┌───┐
  ★   ──>   ■   ──>   ·   ──>   ●   ──>   ◆   ──>   +   ──>     ──>   ★      │ A ├────►│ B ├────►│ C ├────►│ D ├────►│ E ├────►│ F ├────►│ G ├────►│ H │
                                                                             └───┘     └───┘     └───┘     └───┘     └───┘     └───┘     └───┘     └───┘
```

<a id="tin-9_chain"></a>
### t/in 9_chain

```text
                                           ┌───────────┐
                                           │  Dresden  │
                                           └───────────┘
                                             ∧
                                             │
                                             │
┌──────┐     ┌─────────┐     ┌───────┐     ┌───────────┐     ┌──────────┐     ┌─────────┐
│ Bonn │ ──> │ Berlin  │ ──> │ Koeln │ ──> │ Frankfurt │ ──> │ Hannover │ ──> │ Hamburg │
└──────┘     └─────────┘     └───────┘     └───────────┘     └──────────┘     └─────────┘
               │                             │
               │                             │
               ∨                             ∨
             ┌─────────┐                   ┌───────────┐
             │ Cottbus │                   │ Chemnitz  │
             └─────────┘                   └───────────┘

                                           ┌───────────┐
                                           │  Dresden  │
                                           └───────────┘
                                                 ▲
                                                 │
                                                 │
┌──────┐     ┌─────────┐     ┌───────┐     ┌─────┴─────┐     ┌──────────┐     ┌─────────┐
│ Bonn ├────►│ Berlin  ├────►│ Koeln ├────►│ Frankfurt ├────►│ Hannover ├────►│ Hamburg │
└──────┘     └────┬────┘     └───────┘     └─────┬─────┘     └──────────┘     └─────────┘
                  │                              │
                  │                              │
                  ▼                              ▼
             ┌─────────┐                   ┌───────────┐
             │ Cottbus │                   │ Chemnitz  │
             └─────────┘                   └───────────┘
```

<a id="tin-9_cross"></a>
### t/in 9_cross

```text

                      ┌────────────────────────┐
                      │                        │
                      │                        │
  ┌─────────┐    ┌────┼───────────────────┐    │
  │         ∨    │    │                   │    │
┌───┐     ┌───┐  │  ┌───┐          ┌───┐────┐  │
│ U │     │ I │ <┘  │ A │ ───────> │ B │  I │ <┘
└───┘     └───┘     └───┘          └───┘────┘
            │       │   │────┐
            │       │ C │  D │
            ∨       └───┘────┘
          ┌───┐     │   │
          │ Z │     │ E │
          └───┘     └───┘

(easy: error: syntax: line 3: nodes of several cells, [ B|I ], are not supported: write separate nodes, or \| for a | in the name (fixes: escape-pipe:B|I))
```

<a id="tin-9_flow_south"></a>
### t/in 9_flow_south

To look at: 172% of the area.

```text
┌──────────────────────────────────────────────┐      ┌─────────────────────────────────────────────────────────────────────────────────┐
│                      A                       │      │                                        A                                        │
└──────────────────────────────────────────────┘      └─┬──────────┬──────────┬──────────┬──────────┬──────────┬──────────┬──────────┬──┘
  │     │     │     │     │     │     │     │           │          │          │          │          │          │          │          │
  │     │     │     │     │     │     │     │           │          │          │          │          │          │          │          │
  ∨     ∨     ∨     ∨     ∨     ∨     ∨     ∨           ▼          ▼          ▼          ▼          ▼          ▼          ▼          ▼
┌────┐┌────┐┌────┐┌────┐┌────┐┌────┐┌────┐┌────┐      ┌────┐     ┌────┐     ┌────┐     ┌────┐     ┌────┐     ┌────┐     ┌────┐     ┌────┐
│ A1 ││ A2 ││ A3 ││ A4 ││ A5 ││ A6 ││ A7 ││ A8 │      │ A1 │     │ A2 │     │ A3 │     │ A4 │     │ A5 │     │ A6 │     │ A7 │     │ A8 │
└────┘└────┘└────┘└────┘└────┘└────┘└────┘└────┘      └────┘     └────┘     └────┘     └────┘     └────┘     └────┘     └────┘     └────┘
```

<a id="tindot-0_empty"></a>
### t/in/dot 0_empty

```text
      (easy: error: rejected: the graph has no nodes)
```

<a id="tindot-10_numbers"></a>
### t/in/dot 10_numbers

```text
┌────────────┐      ┌────────────┐
│    -100    │      │    0.99    │
└────────────┘      └─────┬──────┘
  │                       │
  │                       │
  ▼                       ▼
┌────────────┐      ┌────────────┐
│  123.1230  │      │   12.88    │
└────────────┘      └────────────┘
┌────────────┐      ┌────────────┐
│     .1     │      │    -100    │
└────────────┘      └─────┬──────┘
  │                       │
  │                       │
  ▼                       ▼
┌────────────┐      ┌────────────┐
│    -1.     │      │  123.1230  │
└────────────┘      └────────────┘
┌────────────┐      ┌────────────┐
│    .99     │      │ 00019.1001 │
└────────────┘      └─────┬──────┘
  │                       │
  │                       │
  ▼                       ▼
┌────────────┐      ┌────────────┐
│     0.     │      │   1000.    │
└────────────┘      └────────────┘
┌────────────┐      ┌────────────┐
│    0.99    │      │    .99     │
└────────────┘      └─────┬──────┘
  │                       │
  │                       │
  ▼                       ▼
┌────────────┐      ┌────────────┐
│   12.88    │      │     0.     │
└────────────┘      └────────────┘
┌────────────┐      ┌────────────┐
│ 00019.1001 │      │     .1     │
└────────────┘      └─────┬──────┘
  │                       │
  │                       │
  ▼                       ▼
┌────────────┐      ┌────────────┐
│   1000.    │      │    -1.     │
└────────────┘      └────────────┘
```

<a id="tindot-16_split"></a>
### t/in/dot 16_split

```text
                                     (easy: error: syntax: line 8: ports are not supported: write 0 instead of 0:f1 (fixes: drop-port:0))
  ┌─────────────────────────┐
  │                         │
  │          ┌─────┐──┐──┐────┐
  │          │ nil │  │  │  0 │
  │          └─────┘──┘──┘────┘
  │            │
  │            │
  ▼            ▼
┌─────┐──┐──┐──────┐
│ nil │  │  │   1  │
└─────┘──┘──┘──────┘

  ┌─────────────────────────┐
  │                         │
  │          ┌─────┐──┐──┐────┐
  │          │ nil │  │  │  2 │
  │          └─────┘──┘──┘────┘
  │            │
  │            │
  ▼            ▼
┌─────┐──┐──┐──────┐
│ nil │  │  │   3  │
└─────┘──┘──┘──────┘
```

<a id="tindot-2_bool"></a>
### t/in/dot 2_bool

```text
┌────────┐      ┌────────┐
│  Bonn  │      │  Bonn  │
└────────┘      └───┬────┘
  │                 │
  │                 │
  ▼                 ▼
┌────────┐      ┌────────┐
│ Berlin │      │ Berlin │
└────────┘      └────────┘
```

<a id="tindot-2_comment_inside_attr"></a>
### t/in/dot 2_comment_inside_attr

```text
┌───┐      ┌───┐
│ a │      │ a │
└───┘      └─┬─┘
  │          │
  │          │
  ▼          ▼
┌───┐      ┌───┐
│ b │      │ b │
└───┘      └───┘
```

<a id="tindot-2_graph_label_bottom"></a>
### t/in/dot 2_graph_label_bottom

```text
  ┌───────────┐       Deutsche Städte
  │   Köln    │
  └───────────┘       ┌───────────┐
    │                 │   Köln    │
    │                 └─────┬─────┘
    ▼                       │
  ┌───────────┐             │
  │ Stralsund │             ▼
  └───────────┘       ┌───────────┐
                      │ Stralsund │
 Deutsche Städte      └───────────┘
```

<a id="tindot-2_group_labelloc"></a>
### t/in/dot 2_group_labelloc

```text
┌−−−−−−−−−−−−−−−−−┐      ┌─ Bergtour: ─────┐
╎                 ╎      │                 │
╎ ┌─────────────┐ ╎      │ ┌─────────────┐ │
╎ │  Zugspitze  │ ╎      │ │  Zugspitze  │ │
╎ └─────────────┘ ╎      │ └──────┬──────┘ │
╎   │             ╎      │        │        │
╎   │             ╎      │        │        │
╎   ▼             ╎      │        ▼        │
╎ ┌─────────────┐ ╎      │ ┌─────────────┐ │
╎ │ Wasserkuppe │ ╎      │ │ Wasserkuppe │ │
╎ └─────────────┘ ╎      │ └─────────────┘ │
╎                 ╎      │                 │
╎ Bergtour:       ╎      └─────────────────┘
└−−−−−−−−−−−−−−−−−┘
```

<a id="tindot-2_ignore"></a>
### t/in/dot 2_ignore

```text
┌───────┐      ┌───────┐
│ node1 │      │ node1 │
└───────┘      └───┬───┘
  │                │
  │                │
  ▼                ▼
┌───────┐      ┌───────┐
│ node2 │      │ node2 │
└───────┘      └───────┘
```

<a id="tindot-2_linewidth"></a>
### t/in/dot 2_linewidth

To look at: 196% of the area.

```text
          ┌─────┐
 123      │ 123 │
          └──┬──┘
  │          │
  │          │
  ▼          │
          ┌──┴──┐
 foo      │ foo │
          └─────┘
```

<a id="tindot-2_no_spaces"></a>
### t/in/dot 2_no_spaces

```text
┌────────┐      ┌────────┐
│  bonn  │      │  bonn  │
└────────┘      └───┬────┘
  │                 │
  │                 │
  │                 │
┌────────┐      ┌───┴────┐
│ berlin │      │ berlin │
└────────┘      └────────┘
```

<a id="tindot-2_nospace"></a>
### t/in/dot 2_nospace

```text
┌─────────┐      ┌─────────┐
│  mike   │      │  mike   │
└─────────┘      └────┬────┘
  │                   │
  │                   │
  ▼                   ▼
┌─────────┐      ┌─────────┐
│ michael │      │ michael │
└─────────┘      └─────────┘
```

<a id="tindot-2_ports"></a>
### t/in/dot 2_ports

```text
     ┌───────┐         ┌───────┐
     │ north │ ─┐      │ north │
     └───────┘  │      └───┬───┘
                │          │
  ┌─────────────┘          │
  │                        ▼
  │  ┌───────┐         ┌───────┐
  └▶ │ south │         │ south │
     └───────┘         └───────┘
```

<a id="tindot-2_setlinewidth"></a>
### t/in/dot 2_setlinewidth

```text
┏━━━━━━━━┓      ┌────────┐
┃  Bonn  ┃      │  Bonn  │
┗━━━━━━━━┛      └───┬────┘
  │                 │
  │                 │
  ▼                 ▼
▛▀▀▀▀▀▀▀▀▜      ┌────────┐
▌ Berlin ▐      │ Berlin │
▙▄▄▄▄▄▄▄▄▟      └────────┘
```

<a id="tindot-2_square_bracket_in_attr"></a>
### t/in/dot 2_square_bracket_in_attr

```text
┌───┐      (easy: error: syntax: line 2: HTML labels (label=<...>) are not supported: write a quoted label, with \n for a line break (fixes: plain-label))
│ ] │
└───┘
  │
  │
  ▼
┌───┐
│ b │
└───┘
```

<a id="tindot-2_strict"></a>
### t/in/dot 2_strict

```text
┌─────────────┐      ┌─────────────┐
│ Wolfsbüttel │      │ Wolfsbüttel │
└─────────────┘      └──────┬──────┘
  │                         │
  │                         │
  ▼                         ▼
┌─────────────┐      ┌─────────────┐
│    Köln     │      │    Köln     │
└─────────────┘      └─────────────┘
```

<a id="tindot-3_colors"></a>
### t/in/dot 3_colors

```text
┌−−−−−−−−−−−−−┐      ┌──────────┐
╎  cluster_1  ╎      │          │
╎             ╎      │    ┌───┐ │
╎ ┌─────────┐ ╎      │    │ A │ │
╎ │    A    │ ╎      │    └─┬─┘ │
╎ └─────────┘ ╎      │      │   │
╎   │         ╎      │      │   │
╎   │         ╎      │      ▼   │
╎   ▼         ╎      │    ┌───┐ │
╎ ┌─────────┐ ╎      │    │ B │ │
╎ │    B    │ ╎      │    └─┬─┘ │
╎ └─────────┘ ╎      │      │   │
╎             ╎      └──────│───┘
└−−−−−−−−−−−−−┘             │
    │                       │
    │                       │
    ▼                ┌───┐  │
  ┌─────────┐        │ C │◄─┘
  │    C    │        └───┘
  └─────────┘
```

<a id="tindot-3_empty_record"></a>
### t/in/dot 3_empty_record

```text
┌────────────┐──┐───────────┐
│ Compositor │  │ Compose() │
└────────────┘──┘───────────┘

(easy: error: syntax: line 2: record fields (| { } < >) are not supported in node Compositor: write the fields as label lines with \n, or as separate nodes (fixes: plain-label:Compositor))
```

<a id="tindot-3_empty_record_lr"></a>
### t/in/dot 3_empty_record_LR

```text
┌────────────┐
│ Compositor │
└────────────┘
│            │
└────────────┘
│ Compose()  │
└────────────┘

(easy: error: syntax: line 3: record fields (| { } < >) are not supported in node Compositor: write the fields as label lines with \n, or as separate nodes (fixes: plain-label:Compositor))
```

<a id="tindot-3_graph_label_long"></a>
### t/in/dot 3_graph_label_long

```text
        ┌─────────┐            Deutsche Städte am Rhein
        │  Köln   │
        └─────────┘            ┌─────────┐
          │                    │  Köln   │
          │                    └────┬────┘
          ▼                         │
        ┌─────────┐                 │
        │  Bonn   │                 ▼
        └─────────┘            ┌─────────┐
          │                    │  Bonn   │
          │                    └────┬────┘
          ▼                         │
        ┌─────────┐                 │
        │ Koblenz │                 ▼
        └─────────┘            ┌─────────┐
                               │ Koblenz │
 Deutsche Städte am Rhein      └─────────┘
```

<a id="tindot-3_ids"></a>
### t/in/dot 3_ids

```text
┌──────┐      ┌──────┐
│ 123  │      │ 123  │
└──────┘      └──────┘
┌──────┐      ┌──────┐
│ abc  │      │ abc  │
└──────┘      └──┬───┘
  │              │
  │              │
  ▼              ▼
┌──────┐      ┌──────┐
│ test │      │ test │
└──────┘      └──────┘
```

<a id="tindot-3_invis"></a>
### t/in/dot 3_invis

```text
┌───┐      ┌───┐
│ a │      │ a │
└───┘      └─┬─┘
  │          │
  │          │
  ▼          ▼
           ┌───┐
           │ b │
           └─┬─┘
  │          │
  │          │
  ▼          ▼
┌───┐      ┌───┐
│ c │      │ c │
└───┘      └───┘
```

<a id="tindot-3_node_label"></a>
### t/in/dot 3_node_label

```text
                             Graphname
      Graphname
                             ┌───────────────────┐
┌─────────────────────┐      │    Graphname 0    │
│     Graphname 0     │      └─────────┬─────────┘
└─────────────────────┘                │
  │                           0->1 Graphname 0 1
  │ 0->1 Graphname 0 1                 ▼
  ▼                          ┌───────────────────┐
┌─────────────────────┐      │    Graphname 1    │
│     Graphname 1     │      └───────────────────┘
└─────────────────────┘      ┌───────────────────┐
┌─────────────────────┐      │ Name: 2 Graphname │
│  Name: 2 Graphname  │      └───────────────────┘
└─────────────────────┘
```

<a id="tindot-3_output_lone"></a>
### t/in/dot 3_output_lone

```text
┌───┐      (easy: error: syntax: line 3: ports are not supported: write c instead of c:w (fixes: drop-port:c))
│ a │
└───┘
  │
  │
  ▼
┌───┐
│ b │
└───┘
┌───┐
│ c │
└───┘
```

<a id="tindot-4_cluster_labeljust"></a>
### t/in/dot 4_cluster_labeljust

```text
┌−−−−−−−−−−−−−−−−−−−−−−−−−┐      ┌─ Right aligned ─────────┐     ┌─ Left aligned ──────┐
╎           Right aligned ╎      │                         │     │                     │
╎                         ╎      │ ┌─────────────────────┐ │     │ ┌─────────────────┐ │
╎ ┌─────────────────────┐ ╎      │ │ aaaaaaaaaaaaaaaaaaa │ │     │ │        c        │ │
╎ │ aaaaaaaaaaaaaaaaaaa │ ╎      │ └──────────┬──────────┘ │     │ └────────┬────────┘ │
╎ └─────────────────────┘ ╎      │            │            │     │          │          │
╎   │                     ╎      │            │            │     │          │          │
╎   │                     ╎      │            ▼            │     │          ▼          │
╎   ▼                     ╎      │ ┌─────────────────────┐ │     │ ┌─────────────────┐ │
╎ ┌─────────────────────┐ ╎      │ │          b          │ │     │ │ ddddddddddddddd │ │
╎ │          b          │ ╎      │ └─────────────────────┘ │     │ └─────────────────┘ │
╎ └─────────────────────┘ ╎      │                         │     │                     │
╎                         ╎      └─────────────────────────┘     └─────────────────────┘
└−−−−−−−−−−−−−−−−−−−−−−−−−┘
┌−−−−−−−−−−−−−−−−−−−−−−−−−┐
╎ Left aligned            ╎
╎                         ╎
╎ ┌─────────────────────┐ ╎
╎ │          c          │ ╎
╎ └─────────────────────┘ ╎
╎   │                     ╎
╎   │                     ╎
╎   ▼                     ╎
╎ ┌─────────────────────┐ ╎
╎ │   ddddddddddddddd   │ ╎
╎ └─────────────────────┘ ╎
╎                         ╎
└−−−−−−−−−−−−−−−−−−−−−−−−−┘
```

<a id="tindot-4_compass"></a>
### t/in/dot 4_compass

```text
┌────────┐───────────┐           (easy: error: syntax: line 8: ports are not supported: write bonn instead of bonn:S (fixes: drop-port:bonn))
│ bonn N │     S     │ ─┐
└────────┘───────────┘  │
            │           │
  ┌─────────┘           │
  │                     ▼
  │       ┌──────────┐────┐
  └─────▶ │ berlin N │  w │
          └──────────┘────┘
```

<a id="tindot-4_html_like"></a>
### t/in/dot 4_html_like

```text
┌───┐      (easy: error: syntax: line 5: HTML labels (label=<...>) are not supported: write a quoted label, with \n for a line break (fixes: plain-label))
│   │
└───┘
┌───┐
│ a │
└───┘
┌───┐
│   │
└───┘
┌───┐
│   │
└───┘
```

<a id="tindot-4_record"></a>
### t/in/dot 4_record

```text
          ┌──────┐───────┐      (easy: error: syntax: line 6: ports are not supported: write node1 instead of node1:a1 (fixes: drop-port:node1))
          │ test │ split │
          └──────┘───────┘
            │
            │
            ▼
┌────────┐───────┐
│ record │  test │
└────────┘───────┘
```

<a id="tindot-4_strings"></a>
### t/in/dot 4_strings

```text
┌────────────────┐      ┌──────────────────┐
│ Bonn am Rhein  │      │ Bonn  am  Rhein  │
└────────────────┘      └────────┬─────────┘
  │                              │
  │ train (ICE)             train (ICE)
  ▼                              ▼
┌────────────────┐      ┌──────────────────┐
│   Berlin Ost   │      │   Berlin  Ost    │
└────────────────┘      └──────────────────┘
┌────────────────┐      ┌──────────────────┐
│ Bonn (Rhei  n) │      │ Bonn (Rhei    n) │
└────────────────┘      └────────┬─────────┘
  │                              │
  │                              │
  ▼                              ▼
┌────────────────┐      ┌──────────────────┐
│    Cottbus     │      │     Cottbus      │
└────────────────┘      └──────────────────┘
```

<a id="tindot-4_uppercase"></a>
### t/in/dot 4_uppercase

```text
┌−−−−−−−−−−−−−−┐      ┌───┐
╎  cluster_me  ╎      │ c │
╎              ╎      └─┬─┘
╎ ┌⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯┐ ╎        │
╎ ⋮    a     ⋮ ╎       foo
╎ └⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯┘ ╎        ▼
╎   │          ╎      ┌───┐
╎   │ foo      ╎      │ d │
╎   ▼          ╎      └───┘
╎ ┌⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯┐ ╎      ┌───────┐
╎ ⋮    b     ⋮ ╎      │       │
╎ └⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯┘ ╎      │ ┌───┐ │
╎              ╎      │ │ a │ │
└−−−−−−−−−−−−−−┘      │ └─┬─┘ │
  ┌⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯┐        │   │   │
  ⋮    c     ⋮        │  foo  │
  └⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯┘        │   ▼   │
    │                 │ ┌───┐ │
    │ foo             │ │ b │ │
    ▼                 │ └───┘ │
  ┌⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯┐        │       │
  ⋮    d     ⋮        └───────┘
  └⋯⋯⋯⋯⋯⋯⋯⋯⋯⋯┘
```

<a id="tindot-5_scope_atr"></a>
### t/in/dot 5_scope_atr

```text
        ┌───┐      ┌───┐     ┌───┐     ┌───┐
        │ a │      │ c │◄────┤ a ├────►│ d │
        └───┘      └─┬─┘     └─┬─┘     └─┬─┘
        ╭───╮        │         │         │
        │ b │        │         │         │
        ╰───╯        │         ▼         ▼
          │          │       ┌───┐     ┌───┐
          │          │       │ b ├────►│ u │
          ▼          │       └───┘     └───┘
        ┌───┐        │                   ▲
 c  ──▶ │ u │        └───────────────────┘
        └───┘
          ▲
          │
          │

          d
```

<a id="tindot-5_scopes"></a>
### t/in/dot 5_scopes

```text
┌───┐     ┌───┐     ┌───┐      ┌───┐     ┌───┐     ┌───┐
│ c │ ◀── │ a │ ──▶ │ d │      │ c │◄────┤ a ├────►│ d │
└───┘     └───┘     └───┘      └─┬─┘     └─┬─┘     └─┬─┘
  │         │         │          │         │         │
  │         │         │          │         │         │
  │         ▼         │          │         ▼         ▼
  │       ┌───┐       │          │       ┌───┐     ┌───┐
  │       │ b │       │          │       │ b ├────►│ u │
  │       └───┘       │          │       └───┘     └───┘
  │         │         │          │                   ▲
  │         │         │          └───────────────────┘
  │         ▼         │
  │       ┌───┐       │
  └─────▶ │ u │ ◀─────┘
          └───┘
```

<a id="tindot-5_scopes_chain"></a>
### t/in/dot 5_scopes_chain

```text
┌───┐     ┌───┐     ┌───┐      ┌───┐     ┌───┐     ┌───┐
│ c │ ◀── │ a │ ──▶ │ d │      │ c │◄────┤ a ├────►│ d │
└───┘     └───┘     └───┘      └─┬─┘     └─┬─┘     └─┬─┘
  │         │         │          │         │         │
  │         │         │          │         │         │
  │         ▼         │          │         ▼         ▼
  │       ┌───┐       │          │       ┌───┐     ┌───┐
  │       │ b │       │          │       │ b ├────►│ o │
  │       └───┘       │          │       └───┘     └───┘
  │         │         │          │                   ▲
  │         │         │          └───────────────────┘
  │         ▼         │
  │       ┌───┐       │
  └─────▶ │ o │ ◀─────┘
          └───┘
```

<a id="tindot-5_scopes_uni"></a>
### t/in/dot 5_scopes_uni

```text
┌───┐     ┌───┐     ┌───┐      (easy: error: syntax: line 2: -- in a digraph: write -> or make it a graph (fixes: use-edge-op:->, use-graph))
│ c │ ─── │ a │ ─── │ d │
└───┘     └───┘     └───┘
  │         │         │
  │         │         │
  │         │         │
  │       ┌───┐       │
  │       │ b │       │
  │       └───┘       │
  │         │         │
  │         │         │
  │         │         │
  │       ┌───┐       │
  └───────│ o │───────┘
          └───┘
```

<a id="tindot-6_2_cluster"></a>
### t/in/dot 6_2_cluster

```text
       ┌−−−−−−−−−−−−−−−┐         ┌─ first ───┐
       ╎        first  ╎         │           │
       ╎               ╎         │     ┌───┐ │
       ╎       ┌─────┐ ╎         │ ┏━━►│ a │ │
       ╎       │  a  │ ╎ ◀┓      │ ┃   └─┬─┘ │
       ╎       └─────┘ ╎  ┃      │ ┃     │   │
       ╎         │     ╎  ┃      │ ┃     │   │
       ╎         │     ╎  ┃      │ ┃     ▼   │
       ╎         ▼     ╎  ┃      │ ┃   ┌───┐ │
       ╎       ┌─────┐ ╎  ┃      │ ┃ ┌─┤ b │ │
       ╎       │  b  │ ╎  ┃      │ ┃ │ └───┘ │
       ╎       └─────┘ ╎  ┃      │ ┃ │       │
       ╎               ╎  ┃      └─┃─│───────┘
       └−−−−−−−−−−−−−−−┘  ┃        ┃ │
                 │        ┃        ┃ │
                 │        ┃        ┃ │
                 ▼        ┃      ┌─┃─│ second ───┐
┌−−−−−−−−−−−−−−−−−−−−−−┐  ┃      │ ┃ │           │
╎       second         ╎  ┃      │ ┃ │  ┌───┐    │
╎                      ╎  ┃      │ ┃ │  │ p │◄─┐ │
╎              ┌─────┐ ╎  ┃      │ ┃ │  └─┬─┘  │ │
╎   ┌────────▶ │  q  │ ╎  ┃      │ ┃ │    │    │ │
╎   │          └─────┘ ╎  ┃      │ ┃ │    │    │ │
╎   │            │     ╎  ┃      │ ┃ │    ▼    │ │
╎   │            │     ╎  ┃      │ ┃ │  ┌───┐  │ │
╎   │            ▼     ╎  ┃      │ ┃ └─►│ q │  │ │
╎   │          ┌─────┐ ╎  ┃      │ ┃    └─┬─┘  │ │
╎   │          │  r  │ ╎ ━┛      │ ┃      │    │ │
╎   │          └─────┘ ╎         │ ┃      │    │ │
╎   │            │     ╎         │ ┃      ▼    │ │
╎   │            │     ╎         │ ┃    ┌───┐  │ │
╎   │            ▼     ╎         │ ┗━━━━│ r │  │ │
╎   │          ┌─────┐ ╎         │      └─┬─┘  │ │
╎   │          │  s  │ ╎         │        │    │ │
╎   │          └─────┘ ╎         │        │    │ │
╎   │            │     ╎         │        ▼    │ │
╎   │            │     ╎         │      ┌───┐  │ │
╎   │            ▼     ╎         │      │ s ├──┘ │
╎   │          ┌─────┐ ╎         │      └───┘    │
╎   └───────── │  p  │ ╎         │               │
╎              └─────┘ ╎         └───────────────┘
╎                      ╎
└−−−−−−−−−−−−−−−−−−−−−−┘
```

<a id="tindot-6_comments"></a>
### t/in/dot 6_comments

```text
     ┌─────────────────────────────┐     ┌───┐     ┌───┐                  ┌──────────────────────────────────────────┐
     │              c              │ ◀── │ a │ ──▶ │ d │                  │                                          │
     └─────────────────────────────┘     └───┘     └───┘      ┌───┐     ┌─┴─┐     ┌───────────────────────────────┐  │
       │                                   │         │        │ c │◄────┤ a │     │  my node /* not a comment */  │  │
  ┌────┘                                   │         │        └─┬─┘     └─┬─┘     └───────────────┬───────────────┘  │
  │                                        ▼         │          │         │                       │                  │
  │  ┌─────────────────────────────┐     ┌───┐       │          │         │                       │                  │
  │  │ my node /* not a comment */ │ ──▶ │ b │       │          │         ▼                       ▼                  │
  │  └─────────────────────────────┘     └───┘       │          │       ┌───┐     ┌───────────────────────────────┐  │
  │                                        │         │          │       │ d │     │               b               │◄─┘
  │                                        │         │          │       └─┬─┘     └───────────────┬───────────────┘
  │                                        ▼         │          │         │                       │
  │                                      ┌───┐       │          │         │                       │
  └────────────────────────────────────▶ │ u │ ◀─────┘          │         ▼                       │
                                         └───┘                  │       ┌───┐                     │
                                                                └──────►│ u │◄────────────────────┘
                                                                        └───┘
```

<a id="tindot-6_group_align"></a>
### t/in/dot 6_group_align

```text
(Graph::Easy: Graph::Easy fails: ' ( Left:  [ A ]  -> [ B ]) { align: left; } ( Right: [ C ] -> [ D ]) { align: right; } ( Center: [ E ] -> [ F ]) { align: center; }' not recognized by Graph::Easy::Parser::Graphviz at scripts/graph-easy-boxart.pl line 34.)

(easy: error: syntax: line 1: unexpected character '(')
```

<a id="tindot-7_record"></a>
### t/in/dot 7_record

```text

Left aligned label

┌────────────────────────┐────┐────┐
│           A            │  B │  C │
└────────────────────────┘────┘────┘
┌────────────────────────┐
│ <f1> Aa | <f2> Bb | Cc │
└────────────────────────┘
┌────────────────────────┐────┐────┐
│           AA           │ BB │ CC │
└────────────────────────┘────┘────┘

(easy: error: syntax: line 6: record fields (| { } < >) are not supported in node a: write the fields as label lines with \n, or as separate nodes (fixes: plain-label:a))
```

<a id="tindot-9_back"></a>
### t/in/dot 9_back

```text
┌───┐     ┌────┐     ┌────┐     ┌───┐     ┌───┐     ┌───┐      ┌───┐     ┌────┐     ┌────┐     ┌───┐     ┌───┐     ┌───┐     ┌───┐
│ 0 │ ──▶ │ 11 │ ──▶ │ 1  │ ──▶ │ 2 │ ──▶ │ 3 │ ──▶ │ 8 │      │ 0 ├────►│ 11 ├────►│ 1  ├────►│ 2 ├────►│ 3 ├────►│ 8 │◄────┤ 5 │
└───┘     └────┘     └────┘     └───┘     └───┘     └───┘      └───┘     └────┘     └─┬──┘     └───┘     └───┘     └───┘     └─┬─┘
                       │                              ▲                               │                                        │
                       │                              │                               │                                        │
                       ▼                              │                               ▼                                        │
                     ┌────┐     ┌───┐     ┌───┐       │                             ┌────┐     ┌───┐                           │
                     │ 10 │ ──▶ │ 6 │ ◀── │ 5 │ ──────┘                             │ 10 ├────►│ 6 │◄──────────────────────────┘
                     └────┘     └───┘     └───┘                                     └────┘     └───┘
```

<a id="tindot-9_edge_styles"></a>
### t/in/dot 9_edge_styles

```text
┌───┐     ┌───┐      ┌───┐     ┌───┐
│ F │ ◀━━ │ A │      │ F │◄┄┄┄┄┤ A │
└───┘     └───┘      └───┘     └─┬─┘
  ┃         ┃          ┃         │
  ┃         ┃          ┃         │
  ▼         ▼          ▼         ▼
┌───┐     ┌───┐      ┌───┐     ┌───┐
│ G │     │ B │      │ G │     │ B │
└───┘     └───┘      └───┘     └───┘
  ┃         ┃          ┃
  ┃         ┃          ┃
  ▼         ▼          ▼
┌───┐     ┌───┐      ┌───┐     ┌───┐
│ H │     │ C │      │ H │     │ C │
└───┘     └───┘      └───┘     └─┬─┘
  ┃         ┃          ┃         ┆
  ┃         ┃          ┃         ┆
  ▼         ▼          ▼         ▼
┌───┐     ┌───┐      ┌───┐     ┌───┐
│ I │     │ D │      │ I │     │ D │
└───┘     └───┘      └───┘     └─┬─┘
            ┃                    ┆
            ┃                    ┆
            ▼                    ▼
          ┌───┐                ┌───┐
          │ E │                │ E │
          └───┘                └───┘
```

<a id="tindot-9_stacking"></a>
### t/in/dot 9_stacking

```text
┌───┐     ┌────┐     ┌────┐     ┌───┐     ┌───┐     ┌───┐     ┌───┐     ┌───┐      ┌───┐     ┌────┐     ┌────┐     ┌───┐     ┌───┐     ┌───┐     ┌───┐
│ 0 │ ──▶ │ 11 │ ──▶ │ 1  │ ──▶ │ 2 │ ──▶ │ 3 │ ──▶ │ 8 │ ──▶ │ 5 │ ──▶ │ 6 │      │ 0 ├────►│ 11 ├────►│ 1  ├────►│ 2 ├────►│ 3 ├────►│ 8 ├────►│ 5 │
└───┘     └────┘     └────┘     └───┘     └───┘     └───┘     └───┘     └───┘      └───┘     └────┘     └─┬──┘     └───┘     └───┘     └───┘     └─┬─┘
                       │                                                  ▲                               │                                        │
                       │                                                  │                               │                                        │
                       ▼                                                  │                               ▼                                        │
                     ┌────┐                                               │                             ┌────┐     ┌───┐                           │
                     │ 10 │ ──────────────────────────────────────────────┘                             │ 10 ├────►│ 6 │◄──────────────────────────┘
                     └────┘                                                                             └────┘     └───┘
```

<a id="tindot-9_tree"></a>
### t/in/dot 9_tree

```text
         ┌───┐────┐────┐      (easy: error: syntax: line 6: ports are not supported: write node0 instead of node0:f0 (fixes: drop-port:node0))
         │   │  A │    │
         └───┘────┘────┘
           │         │
           │         │
           ▼         │
    ┌───┐────┐────┐  │
    │   │  B │    │  │
    └───┘────┘────┘  │
      │              │
      │              │
      ▼              │
┌──┐────┐────┐       │
│  │  C │    │ ◀─────┘
└──┘────┘────┘
```

<a id="cases-back-edges-2"></a>
### cases back-edges-2

```text
             ┌──────────┐                          ┌────────┐
             │  Draft   │ ◀┐                       │ Draft  │◄─┐
             └──────────┘  │                       └───┬────┘  │
               │           │                           │       │
               │           │ changes                   │    changes
               ▼           │                           ▼       │
             ┌──────────┐  │                       ┌────────┐  │
  ┌────────▶ │  Review  │ ─┘                 ┌────►│ Review ├──┘
  │          └──────────┘                    │     └───┬────┘
  │            │                             │         │
  │            │ approve                     │      approve
  │            ▼                             │         ▼
  │          ┌──────────┐                    │     ┌────────┐
  │ rollback │  Merge   │                 rollback │ Merge  │
  │          └──────────┘                    │     └───┬────┘
  │            │                             │         │
  │            │                             │         │
  │            ▼                             │         ▼
  │          ┌──────────┐                    │     ┌────────┐
  └───────── │  Deploy  │                    └─────┤ Deploy │
             └──────────┘                          └────────┘
```

<a id="cases-back-edges-3"></a>
### cases back-edges-3

```text
      conflict        ┌──────────┐                                 ┌──────────┐
  ┌─────────────────▶ │  Fetch   │ ◀┐                   ┌─────────►│  Fetch   │◄─┐
  │                   └──────────┘  │                   │          └────┬─────┘  │
  │                     │           │                   │               │        │
  │                     │           │ bad encoding      │               │   bad encoding
  │                     ▼           │                   │               ▼        │
  │                   ┌──────────┐  │                   │          ┌──────────┐  │
  │    ┌────────────▶ │  Parse   │ ─┘                   │      ┌──►│  Parse   ├──┘
  │    │              └──────────┘                      │      │   └────┬─────┘
  │    │                │                               │      │        │
  │    │ schema error   │                               │ schema error  │
  │    │                ▼                               │      │        ▼
  │    │              ┌──────────┐                      │      │   ┌──────────┐
  │    └───────────── │ Validate │                      │      └───┤ Validate │
  │                   └──────────┘                      │          └────┬─────┘
  │                     │                               │               │
  │                     │                               │               │
  │                     ▼                               │               ▼
  │                   ┌──────────┐                      │ conflict ┌──────────┐
  └────────────────── │  Store   │                      └──────────┤  Store   │
                      └──────────┘                                 └──────────┘
```

<a id="cases-back-edges-5"></a>
### cases back-edges-5

```text
                        new scope                         new scope
               ┌───────────────────────┐                ┌────────────┐
               ▼                       │                ▼            │
             ┌────────┐                │            ┌────────┐       │
             │  Plan  │ ◀┐             │            │  Plan  │◄─┐    │
             └────────┘  │             │            └───┬────┘  │    │
               │         │             │                │       │    │
               │         │ unclear     │                │    unclear │
               ▼         │             │                ▼       │    │
             ┌────────┐  │             │            ┌────────┐  │    │
  ┌────────▶ │ Design │ ─┘             │         ┌─►│ Design ├──┘    │
  │          └────────┘                │         │  └───┬────┘       │
  │            │                       │         │      │            │
  │ blocked    │                       │      blocked   │            │
  │            ▼                       │         │      ▼            │
  │          ┌────────┐                │         │  ┌────────┐       │
  └───────── │ Build  │ ◀┐             │         └──┤ Build  │◄─┐    │
             └────────┘  │             │            └───┬────┘  │    │
               │         │             │                │       │    │
               │         │ bug         │                │      bug   │
               ▼         │             │                ▼       │    │
             ┌────────┐  │             │            ┌────────┐  │    │
  ┌────────▶ │  Test  │ ─┘             │         ┌─►│  Test  ├──┘    │
  │          └────────┘                │         │  └───┬────┘       │
  │            │                       │         │      │            │
  │ incident   │                       │      incident  │            │
  │            ▼                       │         │      ▼            │
  │          ┌────────┐                │         │  ┌────────┐       │
  └───────── │  Ship  │ ───────────────┘         └──┤  Ship  ├───────┘
             └────────┘                             └────────┘
```

<a id="cases-branching-3"></a>
### cases branching-3

```text
┌─────────┐  ok   ┌─────────┐  no token   ┌─────────┐                             ┌────────┐ locked ┌─────────┐ no token ┌─────────┐
│ Session │ ◀──── │  Login  │ ◀────────── │ Request │                             │ Reject │◄───────┤  Login  │◄─────────┤ Request │
└─────────┘       └─────────┘             └─────────┘                             └────────┘        └────┬────┘          └────┬────┘
                    │                       │                                                            │                    │
                    │ locked                │ token                                                     ok                  token
                    ▼                       ▼                                                            ▼                    ▼
                  ┌─────────┐             ┌─────────┐  expired   ┌─────────┐                        ┌─────────┐          ┌─────────┐ expired ┌─────────┐
                  │ Reject  │             │  Auth   │ ─────────▶ │ Refresh │                        │ Session │          │  Auth   ├────────►│ Refresh │
                  └─────────┘             └─────────┘            └─────────┘                        └─────────┘          └────┬────┘         └─────────┘
                                            │                                                                                 │
                                            │ valid                                                                         valid
                                            ▼                                                                                 ▼
                                          ┌─────────┐                                                                    ┌─────────┐
                                          │ Handler │                                                                    │ Handler │
                                          └─────────┘                                                                    └─────────┘
```

<a id="cases-branching-4"></a>
### cases branching-4

```text
┌────────┐  fail    ┌───────────┐                                                     red
│ Notify │ ◀─────── │   Build   │                                ┌───────────────────────────────────────────┐
└────────┘          └───────────┘                                ▼                                           │
  ▲                   │                                     ┌─────────┐            fail            ┌───────┐ │
  │ red               │ pass                                │ Notify  │◄───────────────────────────┤ Build │ │
  │                   ▼                                     └─────────┘                            └───┬───┘ │
┌────────┐  unit    ┌───────────┐                                                                      │     │
│  Unit  │ ◀─────── │   Test    │                                                                    pass    │
└────────┘          └───────────┘                                                                      ▼     │
  │                   │                                     ┌─────────┐   flaky  ┌─────────┐  e2e  ┌───────┐ │
  │                   │ e2e                                 │  Retry  │◄─────────┤   E2E   │◄──────┤ Test  │ │
  │                   ▼                                     └─────────┘          └────┬────┘       └───┬───┘ │
  │                 ┌───────────┐  flaky   ┌─────────┐                                │                │     │
  │                 │    E2E    │ ───────▶ │  Retry  │                              green            unit    │
  │                 └───────────┘          └─────────┘                                ▼                ▼     │
  │                   │                                     ┌─────────┐ snapshot ┌─────────┐ green ┌───────┐ │
  │                   │ green                               │ Nightly │◄─────────┤ Package │◄──────┤ Unit  ├─┘
  │                   ▼                                     └─────────┘          └────┬────┘       └───────┘
  │        green    ┌───────────┐  tag     ┌─────────┐                                │
  └───────────────▶ │  Package  │ ───────▶ │ Release │                               tag
                    └───────────┘          └─────────┘                                ▼
                      │                                                          ┌─────────┐
                      │ snapshot                                                 │ Release │
                      ▼                                                          └─────────┘
                    ┌───────────┐
                    │  Nightly  │
                    └───────────┘
```

<a id="cases-chain-15"></a>
### cases chain-15

```text
┌─────┐      ┌─────┐
│ S1  │      │ S1  │
└─────┘      └──┬──┘
  │             │
  │             │
  ▼             ▼
┌─────┐      ┌─────┐
│ S2  │      │ S2  │
└─────┘      └──┬──┘
  │             │
  │             │
  ▼             ▼
┌─────┐      ┌─────┐
│ S3  │      │ S3  │
└─────┘      └──┬──┘
  │             │
  │             │
  ▼             ▼
┌─────┐      ┌─────┐
│ S4  │      │ S4  │
└─────┘      └──┬──┘
  │             │
  │             │
  ▼             ▼
┌─────┐      ┌─────┐
│ S5  │      │ S5  │
└─────┘      └──┬──┘
  │             │
  │             │
  ▼             ▼
┌─────┐      ┌─────┐
│ S6  │      │ S6  │
└─────┘      └──┬──┘
  │             │
  │             │
  ▼             ▼
┌─────┐      ┌─────┐
│ S7  │      │ S7  │
└─────┘      └──┬──┘
  │             │
  │             │
  ▼             ▼
┌─────┐      ┌─────┐
│ S8  │      │ S8  │
└─────┘      └──┬──┘
  │             │
  │             │
  ▼             ▼
┌─────┐      ┌─────┐
│ S9  │      │ S9  │
└─────┘      └──┬──┘
  │             │
  │             │
  ▼             ▼
┌─────┐      ┌─────┐
│ S10 │      │ S10 │
└─────┘      └──┬──┘
  │             │
  │             │
  ▼             ▼
┌─────┐      ┌─────┐
│ S11 │      │ S11 │
└─────┘      └──┬──┘
  │             │
  │             │
  ▼             ▼
┌─────┐      ┌─────┐
│ S12 │      │ S12 │
└─────┘      └──┬──┘
  │             │
  │             │
  ▼             ▼
┌─────┐      ┌─────┐
│ S13 │      │ S13 │
└─────┘      └──┬──┘
  │             │
  │             │
  ▼             ▼
┌─────┐      ┌─────┐
│ S14 │      │ S14 │
└─────┘      └──┬──┘
  │             │
  │             │
  ▼             ▼
┌─────┐      ┌─────┐
│ S15 │      │ S15 │
└─────┘      └─────┘
```

<a id="cases-crossing"></a>
### cases crossing

```text
┌────┐     ┌───────┐     ┌──────┐      ┌────┐     ┌───────┐     ┌──────┐
│ R1 │ ◀── │ Right │ ◀── │ Root │      │ R1 │◄────┤ Right │◄────┤ Root │
└────┘     └───────┘     └──────┘      └─┬──┘     └───┬───┘     └──┬───┘
  │          │             │             │            │            │
  │          │             │             │            │            │
  ▼          │             ▼             ▼            ▼            ▼
┌────┐       │           ┌──────┐      ┌────┐     ┌───────┐     ┌──────┐
│ L2 │ ◀─────┼────────── │ Left │      │ L2 │ ┌──►│  R2   │ ┌───┤ Left │
└────┘       │           └──────┘      └────┘ │   └───────┘ │   └──┬───┘
             │             │             ▲    │             │      │
             │             │             └────┼─────────────┘      │
             │             ▼                  │                    ▼
             │           ┌──────┐             │                 ┌──────┐
             │           │  L1  │             └─────────────────┤  L1  │
             │           └──────┘                               └──────┘
             │             │
             │             │
             │             ▼
             │           ┌──────┐
             └─────────▶ │  R2  │
                         └──────┘
```

<a id="cases-cyrillic"></a>
### cases cyrillic

```text
┌───────┐  отменён     ┌────────────────┐                     ┌───────┐ отменён ┌─────────────┐
│ Архив │ ◀─────────   │  Новый заказ   │                     │ Архив │◄────────┤ Новый заказ │
└───────┘              └────────────────┘                     └───────┘         └──────┬──────┘
                         │                                                             │
                         │ оплачен                                                  оплачен
                         ▼                                                             ▼
                       ┌────────────────┐                                       ┌─────────────┐ собран
                       │     Склад      │   ◀┐                ┌────────────────►│    Склад    ├────────┐
                       └────────────────┘    │                │                 └─────────────┘        │
                         │                   │                │                                        │
                         │ собран            │                │                                        │
                         ▼                   │                │                                        │
                     ┌−−−−−−−−−−−−−−−−−−−−┐  │ не застал      │ ┌─ Доставка ───────────────────────────│──────────┐
                     ╎      Доставка      ╎  │                │ │                                      │          │
                     ╎                    ╎  │                │ │                                      ▼          │
                     ╎ ┌────────────────┐ ╎  │                │ │          не застал           ┌────────────────┐ │
                     ╎ │     Курьер     │ ╎ ─┘                └────────────────────────────────┤     Курьер     │ │
                     ╎ └────────────────┘ ╎                     │                              └───────┬────────┘ │
                     ╎   │                ╎                     │                                      │          │
                     ╎   │ вручён         ╎                     │                                    вручён       │
                     ╎   ▼                ╎                     │                                      ▼          │
                     ╎ ┌────────────────┐ ╎                     │                              ┌────────────────┐ │
                     ╎ │ Заказ выполнен │ ╎                     │                              │ Заказ выполнен │ │
                     ╎ └────────────────┘ ╎                     │                              └────────────────┘ │
                     ╎                    ╎                     │                                                 │
                     └−−−−−−−−−−−−−−−−−−−−┘                     └─────────────────────────────────────────────────┘
```

<a id="cases-dense-self-loops"></a>
### cases dense-self-loops

```text
                                                         ┌────────────────────┐
  ┌─────────┐                                            │                    │
  │         ▼                                            │┌──────┐            │
  │       ┌───┐                                          ││      │            │
  │    ┌─ │ A │ ───────────────────┐                     ││    ┌─┴─┐          │
  │    │  └───┘                    │                     ││ ┌──┤ A │◄─────────┼─────┐
  │    │    │      again           │                     ││ │  └─┬─┘          │     │
  │    │    │    ┌───────┐         │                     ││ │    │    again   │     │
  │    │    ▼    ▼       │         │                     ││ │    │   ┌─────┐  │     │
  │    │  ┌─────────────────────┐  │                     ││ │    ▼   │     ▼  ▼     │
  │    │  │          B          │ ◀┼──────────────┐      ││ │  ┌─────┴─────────┐    │
  │    │  └─────────────────────┘  │              │      ││ │  │       B       ├──┐ │
  │    │    │                 │    │              │      ││ │  └─┬─────────────┘  │ │
  │    │    │                 └────┼────┐         │      ││ │    │                │ │
  │    │    ▼                      │    │         │      ││ │    │            ┌───┼─┼┐
  │    │  ┌─────────────────────┐  │    │         │      ││ │    ▼            ▼   │ ││
  │    └▶ │          C          │ ◀┼────┼────┐    │      ││ │  ┌───────────────┐  │ ││
  │       └─────────────────────┘  │    │    │    │      ││ └─►│       C       │  │ ││
  │         │                 │    │    │    │    │      ││    └─┬────────────┬┘  │ ││
  └────┐    │                 │    │    │    │    │      ││      │            │   │ ││
       │    ▼                 │    │    │    │    │      ││      │            │   │ ││
       │  ┌───┐               │    │    │    │    │      ││      ▼            │   │ ││
       │  │ D │ ◀─────────────┼────┘    │    │    │      ││    ┌───┐          │   │ ││
       │  └───┘               │         │    │    │      │└───►│ D │          │   │ ││
       │    │                 │         │    │    │      │     └─┬─┘          │   │ ││
       │    │                 │         │    │    │      │       │            │   │ ││
       │    ▼                 ▼         │    │    │      │       │            │   │ ││
       │  ┌─────────────────────┐       │    │    │      │       ▼            ▼   │ ││
       └─ │          E          │ ◀─────┘    │    │      │     ┌───────────────┐  │ ││
          └─────────────────────┘            │    │      │     │       E       │◄─┘ ││
            │                                │    │      │     └─┬────────────┬┘    ││
            │                                │    │      │       │            │     ││
            ▼                                │    │      │       │            └─────┘│
          ┌───┐                              │    │      │       ▼                   │
          │ F │ ─────────────────────────────┘    │      │     ┌───┐                 │
          └───┘                                   │      └─────┤ F ├─────────────────┘
            │                                     │            └───┘
            └─────────────────────────────────────┘
```

<a id="cases-fan-in-diamond"></a>
### cases fan-in-diamond

```text
                 ┌─────────┐┌────────┐                       ┌─────┐     ┌───────┐      ┌─────────┐
                 │   CLI   ││ Mobile │                       │ Web │     │ Cron  │      │   CLI   │
                 └─────────┘└────────┘                       └──┬──┘     └───┬───┘      └────┬────┘
                   │          │                                 │            │               │
                   │ gRPC     │ HTTP                            │          gRPC            gRPC
                   ▼          ▼                                 │            ▼               ▼
┌────┐  write    ┌───────────────────┐  gRPC   ┌──────┐         │  HTTP  ┌────────────────────────┐ HTTP ┌────────┐
│ DB │ ◀──────── │        API        │ ◀────── │ Cron │         └───────►│          API           │◄─────┤ Mobile │
└────┘           └───────────────────┘         └──────┘                  └───┬───────────────┬────┘      └────────┘
  │                │          ▲                                              │               │
  │                │ read     │ HTTP                                       read            write
  │                ▼          │                                              ▼               ▼
  │              ┌─────────┐┌────────┐                                   ┌───────┐      ┌─────────┐
  │              │  Cache  ││  Web   │                                   │ Cache │      │   DB    │
  │              └─────────┘└────────┘                                   └───┬───┘      └────┬────┘
  │                │                                                         │               │
  │                │ miss                                                    │            stream
  │                ▼                                                         │               ▼
  │    stream    ┌─────────┐                                                 │   miss   ┌─────────┐
  └────────────▶ │ Replica │                                                 └─────────►│ Replica │
                 └─────────┘                                                            └─────────┘
```

<a id="cases-nested-subgraphs"></a>
### cases nested-subgraphs

To look at: 131% of the area.

```text
                   ┌────────────┐        ┌────────┐
                   │    User    │        │  User  ├─┐
                   └────────────┘        └────────┘ │
                     │                              │
                     │                              │
                     ▼                              │
┌−−−−−−−−−−┐     ┌−−−−−−−−−−−−−−−−┐      ┌─ Cloud ──│─────────────────────────┐
╎  Zone B  ╎     ╎     Zone B     ╎      │          │                         │
╎          ╎     ╎                ╎      │          ▼                         │
╎ ┌──────┐ ╎     ╎ ┌────────────┐ ╎      │        ┌────┐                      │
╎ │ App2 │ ╎ ◀── ╎ │     LB     │ ╎      │ ┌──────┤ LB ├────────┐             │
╎ └──────┘ ╎     ╎ └────────────┘ ╎      │ │      └────┘        │             │
╎   │      ╎     ╎                ╎      │ │                    │             │
╎   │      ╎     └−−−−−−−−−−−−−−−−┘      │ │                    │             │
╎   │      ╎         │                   │ │                    │             │
╎   │      ╎         │                   │ │ ┌─ Region eu-west ─│───────────┐ │
╎   │      ╎         ▼                   │ │ │                  │           │ │
╎   │      ╎     ┌−−−−−−−−−−−−−−−−┐      │ │ │ ┌─ Zone A ───────│───────┐   │ │
╎   │      ╎     ╎     Zone A     ╎      │ │ │ │                │       │   │ │
╎   │      ╎     ╎                ╎      │ │ │ │                ▼       │   │ │
╎   │      ╎     ╎ ┌────────────┐ ╎      │ │ │ │             ┌──────┐   │   │ │
╎   │      ╎     ╎ │    App1    │ ╎      │ │ │ │             │ App1 │   │   │ │
╎   │      ╎     ╎ └────────────┘ ╎      │ │ │ │             └──┬───┘   │   │ │
╎   │      ╎     ╎   │            ╎      │ │ │ │                │       │   │ │
╎   │      ╎     ╎   │            ╎      │ │ │ │                │       │   │ │
╎   │      ╎     ╎   ▼            ╎      │ │ │ │                ▼       │   │ │
╎   │      ╎     ╎ ┌────────────┐ ╎      │ │ │ │             ┌──────┐   │   │ │
╎   │      ╎     ╎ │    DB1     │ ╎      │ │ │ │             │ DB1  ├┄┐ │   │ │
╎   │      ╎     ╎ └────────────┘ ╎      │ │ │ │             └──────┘ ┆ │   │ │
╎   │      ╎     ╎                ╎      │ │ │ │                      ┆ │   │ │
╎   │      ╎     └−−−−−−−−−−−−−−−−┘      │ │ │ └──────────────────────┆─┘   │ │
╎   │      ╎         :                   │ │ │                        ┆     │ │
╎   │      ╎         : replicate         │ │ │                    replicate │ │
╎   │      ╎         ▼                   │ │ │                        ┆     │ │
╎   │       −−−−−−−−−−−−−−−−−−−−−−┐      │ │ │ ┌─ Zone B ─────────────┆─┐   │ │
╎   │                             ╎      │ │ │ │                      ┆ │   │ │
╎   │              ┌────────────┐ ╎      │ │ │ │  ┌──────┐            ┆ │   │ │
╎   └────────────▶ │    DB2     │ ╎      │ └─────►│ App2 │            ┆ │   │ │
╎                  └────────────┘ ╎      │   │ │  └──┬───┘            ┆ │   │ │
╎                                 ╎      │   │ │     │                ┆ │   │ │
└−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−−┘      │   │ │     │                ┆ │   │ │
                     │                   │   │ │     ▼                ┆ │   │ │
                     │                   │   │ │  ┌──────┐            ┆ │   │ │
                     ▼                   │   │ │  │ DB2  │◄┄┄┄┄┄┄┄┄┄┄┄┘ │   │ │
                   ┌────────────┐        │   │ │  └──┬───┘              │   │ │
                   │   Backup   │        │   │ │     │                  │   │ │
                   └────────────┘        │   │ └─────│──────────────────┘   │ │
                                         │   │       │                      │ │
                                         │   └───────│──────────────────────┘ │
                                         │           │                        │
                                         └───────────│────────────────────────┘
                                                     │
                                                     │
                                                     │
                                         ┌────────┐  │
                                         │ Backup │◄─┘
                                         └────────┘
```

<a id="cases-packages"></a>
### cases packages

```text

                         ┌──────────────────────────────────────────┐
                         │                                          │
                         │              ┌────────┐                  │
  ┌──────────────────────┼───────────┐  │  cmd   │                  │
  │                      │           │  └────────┘                  │
  │                      │           │    │                         │
  │                      │           │    │                         │
  │                      │           │    ▼                         │
  │  ┌───────────┐     ┌──────────┐  │  ┌───────────────────┐       │             ┌────────────┐     ┌───────┐
  │  │ grapheasy │ ◀┐  │ sequence │  └─ │                   │ ──────┼───────────▶ │ gridlayout │ ──▶ │ cells │
  │  └───────────┘  │  └──────────┘     │                   │       │             └────────────┘     └───────┘
  │    │            │                   │                   │       │               │                  ▲
  │    │            └────────────────── │      render       │       │               │                  │
  │    │                                │                   │       │               │                  │
  │    │               ┌──────────┐     │                   │       │               │                  │
  │    │            ┌─ │  graph   │ ◀── │                   │       │               │                  │
  │    │            │  └──────────┘     └───────────────────┘       │               │                  │
  │    │            │    │                │              │          │               │                  │
  │    │            │    │                │              │          │               │                  │
  │    │            │    │                ▼              ▼          ▼               │                  │
  │    │            │    │              ┌────────┐     ┌────┐     ┌─────────┐       │                  │
  │    │            │    │              │  dot   │     │ er │ ──▶ │ diagram │       │                  │
  │    │            │    │              └────────┘     └────┘     └─────────┘       │                  │
  │    │            │    │                │                         ▲               │                  │
  │    │            │    │                │                         │               │                  │
  │    │            │    │                ▼                         │               │                  │
  │    │            │    │              ┌───────────────────┐       │               │                  │
  │    └────────────┼────┼────────────▶ │                   │ ◀─────┼───────────────┘                  │
  │                 │    │              │    graphmodel     │       │                                  │
  │                 │    │              │                   │       │                                  │
  │                 └────┼────────────▶ │                   │       │                                  │
  │                      │              └───────────────────┘       │                                  │
  │                      │                ▲                         │                                  │
  │                      └────────────────┼─────────────────────────┘                                  │
  │                                       │                                                            │
  │                                       │                                                            │
  │                                       │                                                            │
  │                                       │                                                            │
  │                                       │                                                            │
  │                                       │                                                            │
  │                                       │                                                            │
  │                                     ┌────────┐                                                     │
  └───────────────────────────────────▶ │ verify │ ────────────────────────────────────────────────────┘
                                        └────────┘

  ┌───────┐
  │  cmd  │
  └───┬───┘
      │
      │
      ▼
  ┌───────────────────────────────────────────────────────────────────────────────────────────────┐
  │                                            render                                             │
  └───┬───────────┬─────────────┬──────────────┬────────────┬─────────────────────┬────────┬──────┘
      │           │             │              │            │                     │        │
      │           │             │              │            │                     │        │
      ▼           ▼             ▼              ▼            ▼                     │        ▼
  ┌───────┐     ┌────┐     ┌──────────┐     ┌─────┐     ┌────────┐     ┌───────┐  │  ┌────────────┐
┌─┤ graph │     │ er │     │ sequence │     │ dot │     │ verify ├────►│ cells │  │  │ grapheasy  ├─┐
│ └───┬───┘     └─┬──┘     └────┬─────┘     └──┬──┘     └───┬────┘     └───────┘  │  └────────────┘ │
│     │           │             │              │            │              ▲      │                 │
│     │           │             │              │            │              └──────┼────────┐        │
│     │           │             ▼              │            ▼                     │        │        │
│     │           │        ┌──────────┐        │        ┌──────────────────────┐  │  ┌─────┴──────┐ │
│     │           └───────►│ diagram  │        └───────►│                      │  └─►│ gridlayout │ │
│     │                    └──────────┘                 │                      │     └─────┬──────┘ │
│     │                         ▲                       │                      │           │        │
│     └─────────────────────────┘                       │      graphmodel      │◄──────────┘        │
│                                                       │                      │                    │
│                                                       │                      │                    │
└──────────────────────────────────────────────────────►│                      │◄───────────────────┘
                                                        └──────────────────────┘
```

<a id="cases-same-rank"></a>
### cases same-rank

```text
                 ┌───────┐     ┌───────┐                    ┌───────┐
  ┌────────────▶ │ parse │ ◀── │ start │                    │ start ├────────┐
  │              └───────┘     └───────┘                    └───┬───┘        │
  │                │             │                              │            │
  │                │             │                              │            │
  │                ▼             ▼                              ▼            │
┌───────┐  bad   ┌───────┐     ┌───────┐                    ┌───────┐        │
│ retry │ ◀───── │ check │     │  log  │          ┌────────►│ parse │        │
└───────┘        └───────┘     └───────┘          │         └───┬───┘        │
                   │                              │             │            │
                   │                              │             │            │
                   │                              │             ▼            ▼
                   │           ┌───────┐      ┌───┴───┐ bad ┌───────┐     ┌─────┐
                   └─────────▶ │ done  │      │ retry │◄────┤ check │     │ log │
                               └───────┘      └───────┘     └───┬───┘     └─────┘
                                                                │
                                                                │
                                                                ▼
                                                            ┌───────┐
                                                            │ done  │
                                                            └───────┘
```

<a id="cases-state-machine"></a>
### cases state-machine

```text
                               resume                                                             reset
                    ┌──────────────────────────────────┐                       ┌──────────────────────────────────────────┐
                    │                                  │                       │                                          │
         reset      │                                  │      wait             │               tick               wait    │
  ┌─────────────────┼─────────────────────┐            │    ┌──────┐           │              ┌────┐             ┌────┐   │
  ▼                 ▼                     │            │    ▼      │           ▼              │    ▼             │    ▼   │
┌──────┐  start   ┌──────────┐  error   ┌───────────┐  │  ┌──────────┐      ┌──────┐ start ┌──┴──────┐ pause  ┌──┴──────┐ │
│ Idle │ ───────▶ │          │ ───────▶ │  Failed   │  └─ │  Paused  │      │ Idle ├──────►│         ├───────►│ Paused  │ │
└──────┘          │          │          └───────────┘     └──────────┘      └──────┘       │         │        └────┬────┘ │
  ▲      stop     │          │            ▲ retry │         ▲                  ▲     stop  │         │ resume      │      │
  └────────────── │ Running  │            └───────┘         │ pause            └───────────┤ Running │◄────────────┘      │
                  │          │                              │                              │         │                    │
                  │          │                              │                              │         │ error  ┌─────────┐ │
                  │          │ ─────────────────────────────┘                              │         ├───────►│ Failed  ├─┘
                  └──────────┘                                                             └─────────┘        └┬────────┘
                    ▲ tick │                                                                                   │ retry ▲
                    └──────┘                                                                                   └───────┘
```

<a id="cases-wide-lr"></a>
### cases wide-lr

To look at: 146% of the area.

```text
┌───────────────────┐  parse   ┌──────────────────┐  enrich   ┌────────────────────┐  store   ┌────────────────┐  query   ┌───────────┐  alert   ┌──────────────────┐
│ Ingest raw events │ ───────▶ │ Normalize schema │ ────────▶ │ Join user profiles │ ───────▶ │ Data warehouse │ ───────▶ │ Dashboard │ ───────▶ │ On-call engineer │
└───────────────────┘          └──────────────────┘           └────────────────────┘          └────────────────┘          └───────────┘          └──────────────────┘

┌────────────────────┐
│ Ingest raw events  │
└─────────┬──────────┘
          │
        parse
          ▼
┌────────────────────┐
│  Normalize schema  │
└─────────┬──────────┘
          │
        enrich
          ▼
┌────────────────────┐
│ Join user profiles │
└─────────┬──────────┘
          │
        store
          ▼
┌────────────────────┐
│   Data warehouse   │
└─────────┬──────────┘
          │
        query
          ▼
┌────────────────────┐
│     Dashboard      │
└─────────┬──────────┘
          │
        alert
          ▼
┌────────────────────┐
│  On-call engineer  │
└────────────────────┘
```

<a id="skill-cluster"></a>
### skill cluster

To look at: 180% of the area.

```text
  ┌─────────┐        ┌─────────┐
  │ browser │        │ browser ├────────┐
  └─────────┘        └─────────┘        │
    │                                   │
    │                                   │
    ▼                                   │
┌−−−−−−−−−−−−−┐      ┌─ Backend ────────│──────┐
╎   Backend   ╎      │                  │      │
╎             ╎      │                  ▼      │
╎ ┌─────────┐ ╎      │              ┌────────┐ │
╎ │   api   │ ╎      │              │  api   │ │
╎ └─────────┘ ╎      │              └───┬────┘ │
╎   │         ╎      │                  │      │
╎   │         ╎      │                  │      │
╎   ▼         ╎      │                  ▼      │
╎ ┌─────────┐ ╎      │              ┌────────┐ │
╎ │ worker  │ ╎      │              │ worker │ │
╎ └─────────┘ ╎      │              └───┬────┘ │
╎             ╎      │                  ┆      │
└−−−−−−−−−−−−−┘      └──────────────────┆──────┘
    ╵                                   ┆
    ╵ async                             ┆
    ▼                                   ┆
  ┌─────────┐        ┌─────────┐  async ┆
  │   db    │        │   db    │◄┄┄┄┄┄┄┄┘
  └─────────┘        └─────────┘
```

<a id="skill-deps"></a>
### skill deps

```text
     ┌────┐     ┌──────┐                   ┌─────────────────┐
  ┌─ │ ui │ ◀── │ app  │ ─┐             ┌─►│     config      │◄───┐
  │  └────┘     └──────┘  │             │  └─────────────────┘    │
  │    │          │       │             │    ▲           ▲        │
  │    │          │       │             │    │           │        │
  │    │          ▼       │             │    │           │        │
  │    │        ┌──────┐  │             │  ┌─┴──┐     ┌──┴───┐    │
  │    │     ┌─ │ api  │ ─┼────┐        │  │ ui │◄────┤ app  │    │
  │    │     │  └──────┘  │    │        │  └─┬──┘     └──┬───┘    │
  │    │     │    │       │    │        │    │           │        │
  │    │     │    │       │    │        │    │           │        │
  │    │     │    ▼       │    │        │    │           ▼        │
  │    │     │  ┌──────┐  │    │        │    │        ┌──────┐    │
  │    └─────┼▶ │ auth │  │    │        └────┼────────┤ api  ├──┐ │
  │          │  └──────┘  │    │             │        └──┬───┘  │ │
  │          │    │       │    │             │           │      │ │
  │          │    │       │    │             │           │      │ │
  │          │    ▼       │    │             │           ▼      │ │
  │          │  ┌──────┐  │    │             │        ┌──────┐  │ │
  │          └▶ │  db  │  │    │             └───────►│ auth │  │ │
  │             └──────┘  │    │                      └──┬───┘  │ │
  │               │       │    │                         │      │ │
  │               │       │    │                         │      │ │
  │               ▼       ▼    ▼                         ▼      │ │
  │             ┌────────────────┐                    ┌──────┐  │ │
  └───────────▶ │     config     │                    │  db  │◄─┘ │
                └────────────────┘                    └──┬───┘    │
                                                         │        │
                                                         └────────┘
```

<a id="skill-request"></a>
### skill request

```text
┌──────────┐  valid token   ┌──────────┐      ┌─────┐ expired ┌───────────┐
│ Response │ ◀───────────── │ Request  │      │ 401 │◄────────┤  Request  │
└──────────┘                └──────────┘      └─────┘         └─────┬─────┘
                              │                                     │
                              │ expired                        valid token
                              ▼                                     ▼
                            ┌──────────┐                      ┌───────────┐
                            │   401    │                      │ Response  │
                            └──────────┘                      └───────────┘
```

<a id="skill-states"></a>
### skill states

```text
           ┌─────────┐                   ┌─────────┐
           │  Idle   │ ◀┐                │  Idle   │◄─┐
           └─────────┘  │                └────┬────┘  │
             │          │                     │       │
             │ start    │ stop              start    stop
             ▼          │                     ▼       │
           ┌─────────┐  │                ┌─────────┐  │
  ┌──────▶ │ Running │ ─┘             ┌─►│ Running ├──┘
  │        └─────────┘                │  └────┬────┘
  │          │                        │       │
  │ resume   │ pause                resume  pause
  │          ▼                        │       ▼
  │        ┌─────────┐                │  ┌─────────┐
  └─────── │ Paused  │                └──┤ Paused  │
           └─────────┘                   └─────────┘
```

