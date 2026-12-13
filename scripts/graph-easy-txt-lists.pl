#!/usr/bin/perl
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Reads files in Graph::Easy's own notation with Graph::Easy's parser and
# prints what it finds, one item per line, sorted, for pkg/grapheasy's
# corpus test to compare its parse with:
#
#   graph <TAB> flow <TAB> TB|BT|LR|RL
#   graph <TAB> label <TAB> text
#   node <TAB> name <TAB> label
#   edge <TAB> from <TAB> to <TAB> label <TAB> stroke <TAB> ends
#   group <TAB> name <TAB> label <TAB> parent <TAB> member,member,...
#
# stroke is solid, dotted, thick or hidden, as pkg/grapheasy maps
# Graph::Easy's edge styles; ends is ->, <-> or --. A tab, a newline or a
# backslash in a field is written as \t, \n, \\. A file Graph::Easy cannot
# read gives one line "error <TAB> message".
#
# Usage: GRAPH_EASY=/path/to/Graph-Easy-0.76 \
#          scripts/graph-easy-txt-lists.pl IN.txt...
# writes IN.ge next to each IN.txt.

use strict;
use warnings;

BEGIN {
  my $ge = $ENV{GRAPH_EASY} or die "set GRAPH_EASY to a Graph::Easy 0.76 source tree\n";
  unshift @INC, "$ge/lib";
}
use Graph::Easy;
use Graph::Easy::Parser;

sub field {
  my $s = shift;
  $s = '' unless defined $s;
  $s =~ s/\\/\\\\/g;
  $s =~ s/\t/\\t/g;
  $s =~ s/\n/\\n/g;
  return $s;
}

sub stroke {
  my $style = shift || 'solid';
  return 'hidden' if $style =~ /^invisible/;
  return 'dotted' if $style =~ /^(dot|dash|wave)/;
  return 'thick' if $style =~ /^(bold|broad|wide|double)/;
  return 'solid';
}

my %flow = (0 => 'BT', 90 => 'LR', 180 => 'TB', 270 => 'RL');

for my $in (@ARGV) {
  (my $out = $in) =~ s/\.txt\z/.ge/ or die "$in: not a .txt file\n";
  my $parser = Graph::Easy::Parser->new();
  my $graph = eval { $parser->from_file($in) };
  my @lines;
  if (!defined $graph || $parser->error() || $graph->error()) {
    my $err = $@ || $parser->error() || ($graph ? $graph->error() : 'no graph');
    $err =~ s/\s+\z//;
    @lines = ("error\t" . field($err));
  } else {
    push @lines, "graph\tflow\t" . ($flow{ $graph->flow() } || $graph->flow());
    my $title = $graph->label();
    push @lines, "graph\tlabel\t" . field($title) if defined $title && $title ne '';
    for my $n ($graph->nodes()) {
      push @lines, join("\t", 'node', field($n->name()), field($n->label()));
    }
    for my $e ($graph->edges()) {
      my $ends = $e->undirected() ? '--' : $e->bidirectional() ? '<->' : '->';
      $ends = '--' if ($e->attribute('arrowstyle') || '') eq 'none';
      push @lines, join("\t", 'edge', field($e->from()->name()), field($e->to()->name()),
        field($e->label()), stroke($e->attribute('style')), $ends);
    }
    for my $g ($graph->groups()) {
      my $members = join(',', sort map { field($_->name()) } $g->nodes());
      my $parent = $g->{group} ? $g->{group}->name() : '';
      push @lines, join("\t", 'group', field($g->name()), field($g->label()), field($parent), $members);
    }
  }
  open(my $fh, '>:utf8', $out) or die "$out: $!\n";
  print $fh "$_\n" for sort @lines;
  close($fh);
}
