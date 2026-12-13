#!/usr/bin/perl
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Lays out one graph with Graph::Easy and prints, for the comparison
# report (scripts/compare-graph-easy.sh), a line of counts taken from
# Graph::Easy's own grid, then the box art:
#
#   edges=N lost=N bends=N crossings=N
#   <box art>
#
# bends counts the corners of edge lines, two for a self-loop cell;
# crossings the crossing cells; lost the edges left without a cell, which
# Graph::Easy drops without a word. A .dot file is read as Graphviz, any
# other in Graph::Easy's own syntax. Run with PERL_HASH_SEED=0 and
# PERL_PERTURB_KEYS=0 for a repeatable layout.
#
# Usage: GRAPH_EASY=/path/to/Graph-Easy-0.76 scripts/graph-easy-boxart.pl FILE

use strict;
use warnings;

BEGIN {
  my $ge = $ENV{GRAPH_EASY} or die "set GRAPH_EASY to a Graph::Easy 0.76 source tree\n";
  unshift @INC, "$ge/lib";
}
use Graph::Easy;
use Graph::Easy::Parser;
use Graph::Easy::Parser::Graphviz;
use Graph::Easy::Edge::Cell qw/EDGE_TYPE_MASK EDGE_CROSS EDGE_N_E EDGE_N_W EDGE_S_E EDGE_S_W EDGE_N_W_S/;

binmode(STDOUT, ':utf8');
my $file = shift or die "usage: $0 FILE\n";
my $parser = $file =~ /\.dot\z/ ? Graph::Easy::Parser::Graphviz->new() : Graph::Easy::Parser->new();
my $graph = $parser->from_file($file);
die "$file: " . ($parser->error() || 'cannot read it') . "\n" unless defined $graph;
$graph->timeout(60);
my $art = $graph->as_boxart();

my ($bends, $crossings) = (0, 0);
for my $cell (values %{ $graph->{cells} }) {
  next unless $cell->isa('Graph::Easy::Edge::Cell');
  my $type = $cell->{type} & EDGE_TYPE_MASK;
  if ($type == EDGE_CROSS) {
    $crossings++;
  } elsif ($type == EDGE_N_E || $type == EDGE_N_W || $type == EDGE_S_E || $type == EDGE_S_W) {
    $bends++;
  } elsif ($type >= EDGE_N_W_S) { # the four loop types come last
    $bends += 2;
  }
}
my @edges = $graph->edges();
my $lost = grep { scalar($_->_cells()) == 0 } @edges;
printf "edges=%d lost=%d bends=%d crossings=%d\n", scalar(@edges), $lost, $bends, $crossings;
print $art;
