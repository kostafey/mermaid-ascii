#!/usr/bin/perl
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Reads DOT files with Graph::Easy's own DOT parser and prints the nodes,
# edges and groups it finds, one per line, sorted, for pkg/dot's corpus
# test to compare its parse with:
#
#   node <TAB> name <TAB> label
#   edge <TAB> from <TAB> to <TAB> label
#   group <TAB> name <TAB> member,member,...
#
# A tab, a newline or a backslash in a field is written as \t, \n, \\.
# A file Graph::Easy cannot read gives one line "error <TAB> message".
#
# Usage: GRAPH_EASY=/path/to/Graph-Easy-0.76 \
#          scripts/graph-easy-dot-lists.pl IN.dot...
# writes IN.ge next to each IN.dot.

use strict;
use warnings;

BEGIN {
  my $ge = $ENV{GRAPH_EASY} or die "set GRAPH_EASY to a Graph::Easy 0.76 source tree\n";
  unshift @INC, "$ge/lib";
}
use Graph::Easy;
use Graph::Easy::Parser::Graphviz;

sub field {
  my $s = shift;
  $s = '' unless defined $s;
  $s =~ s/\\/\\\\/g;
  $s =~ s/\t/\\t/g;
  $s =~ s/\n/\\n/g;
  return $s;
}

for my $in (@ARGV) {
  (my $out = $in) =~ s/\.dot\z/.ge/ or die "$in: not a .dot file\n";
  my $parser = Graph::Easy::Parser::Graphviz->new();
  my $graph = eval { $parser->from_file($in) };
  my @lines;
  if (!defined $graph || $parser->error() || $graph->error()) {
    my $err = $@ || $parser->error() || ($graph ? $graph->error() : 'no graph');
    $err =~ s/\s+\z//;
    @lines = ("error\t" . field($err));
  } else {
    for my $n ($graph->nodes()) {
      push @lines, join("\t", 'node', field($n->name()), field($n->label()));
    }
    for my $e ($graph->edges()) {
      push @lines, join("\t", 'edge', field($e->from()->name()), field($e->to()->name()), field($e->label()));
    }
    for my $g ($graph->groups()) {
      my $members = join(',', sort map { field($_->name()) } $g->nodes());
      push @lines, join("\t", 'group', field($g->name()), $members);
    }
  }
  binmode(STDOUT, ':utf8');
  open(my $fh, '>:utf8', $out) or die "$out: $!\n";
  print $fh "$_\n" for sort @lines;
  close($fh);
}
