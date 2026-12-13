#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-2.0-or-later
#
# The whole corpus, drawn RUNS times (default 20) by separate
# processes, must give the same bytes every time. Each Mermaid and DOT
# file of the corpora is drawn with the easy layout, in Unicode and ASCII,
# stdout and the JSON diagnostics together; the run fails on the first
# file whose output differs from its first drawing.
#
# Usage: scripts/determinism.sh [RUNS]
set -euo pipefail

runs=${1:-20}
root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

go build -o "$work/mermaid-ascii" "$root"
files=("$root"/pkg/gridlayout/testdata/graph-easy/*.mmd
       "$root"/pkg/gridlayout/testdata/cases/*.mmd
       "$root"/pkg/dot/testdata/cases/*.dot
       "$root"/pkg/dot/testdata/graph-easy/*.dot
       "$root"/pkg/dot/testdata/skill/*.dot
       "$root"/pkg/grapheasy/testdata/graph-easy/*.txt)

draw() { # file -> one line: the checksum of every output of the file
    local f=$1 out
    for flags in "" "--ascii" "--max-width 80"; do
        # shellcheck disable=SC2086 # flags are words
        "$work/mermaid-ascii" --layout easy $flags --diagnostics json -f "$f" 2>&1 || true
    done | sha256sum | cut -d' ' -f1
}

for f in "${files[@]}"; do
    draw "$f" >>"$work/first"
done
for ((run = 2; run <= runs; run++)); do
    : >"$work/again"
    for f in "${files[@]}"; do
        draw "$f" >>"$work/again"
    done
    if ! cmp -s "$work/first" "$work/again"; then
        line=$(cmp "$work/first" "$work/again" | sed -n 's/.* line \([0-9]*\).*/\1/p')
        echo "run $run differs from run 1 at ${files[line-1]}" >&2
        exit 1
    fi
done
echo "${#files[@]} files, $runs runs, 3 drawings each: identical"
