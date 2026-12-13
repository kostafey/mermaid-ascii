#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Writes docs/gridlayout/comparison.md: every corpus graph drawn by
# Graph::Easy 0.76 and by the easy layout, side by side, with their sizes,
# bends, crossings and lost edges (task §6). Needs perl and a Graph::Easy
# 0.76 source tree.
#
# Usage: GRAPH_EASY=/path/to/Graph-Easy-0.76 scripts/compare-graph-easy.sh
set -euo pipefail
cd "$(dirname "$0")/.."
: "${GRAPH_EASY:?set GRAPH_EASY to a Graph::Easy 0.76 source tree}"
go run ./scripts/compare-graph-easy -graph-easy "$GRAPH_EASY" -o docs/gridlayout/comparison.md
echo "wrote docs/gridlayout/comparison.md"
