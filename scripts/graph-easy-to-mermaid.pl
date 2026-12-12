#!/usr/bin/perl
# SPDX-License-Identifier: GPL-2.0-or-later
#
# Converts graphs in Graph::Easy's own syntax (its t/in/*.txt) into
# Mermaid flowcharts for the easy layout's corpus (task §6, corpus 1).
# Each file is read by Graph::Easy itself; the Mermaid holds its nodes in
# creation order, its groups, nested, and its edges, with labels, line
# style and direction, and the flow of the graph. What Mermaid cannot say
# and only steers Graph::Easy's own layout (shapes, colours, ports,
# relative placement, per-edge flow) is dropped and named in a comment.
# A file that cannot be converted gets a line in skipped.txt instead:
#
#   name <TAB> reason
#
# Usage: GRAPH_EASY=/path/to/Graph-Easy-0.76 \
#          scripts/graph-easy-to-mermaid.pl OUTDIR IN.txt...
# writes OUTDIR/NAME.mmd for each convertible IN/NAME.txt.

use strict;
use warnings;

BEGIN {
  my $ge = $ENV{GRAPH_EASY} or die "set GRAPH_EASY to a Graph::Easy 0.76 source tree\n";
  unshift @INC, "$ge/lib";
}
use Graph::Easy;
use Graph::Easy::Parser;

my $outdir = shift or die "usage: $0 OUTDIR IN.txt...\n";
my %keyword = map { $_ => 1 } qw/end graph subgraph flowchart style class classDef linkStyle click direction/;

my @skipped;
for my $in (@ARGV) {
  (my $name = $in) =~ s{.*/}{};
  $name =~ s/\.txt\z// or die "$in: not a .txt file\n";
  my ($mermaid, $why) = convert($in);
  if (defined $why) {
    push @skipped, "$name\t$why";
    next;
  }
  open(my $fh, '>:utf8', "$outdir/$name.mmd") or die "$outdir/$name.mmd: $!\n";
  print $fh $mermaid;
  close($fh);
}
open(my $fh, '>:utf8', "$outdir/skipped.txt") or die "$outdir/skipped.txt: $!\n";
print $fh "$_\n" for sort @skipped;
close($fh);

sub text {
  # A label as Mermaid text: Graph::Easy's line breaks become <br>.
  my $s = shift;
  $s = '' unless defined $s;
  $s =~ s/\\[nlrc]/<br>/g;
  $s =~ s/"/'/g;
  return $s;
}

sub convert {
  my $in = shift;
  my $parser = Graph::Easy::Parser->new();
  my $graph = eval { $parser->from_file($in) };
  if (!defined $graph || $parser->error() || $graph->error()) {
    my $err = $@ || $parser->error() || ($graph ? $graph->error() : 'no graph');
    $err =~ s/\s+/ /g;
    $err =~ s/ at \S+ line \d+\.?\s*\z//;
    return (undef, "Graph::Easy cannot read it: $err");
  }
  my @nodes = $graph->sorted_nodes('id');
  return (undef, 'no nodes') unless @nodes;
  for my $n (@nodes) {
    return (undef, 'multi-celled nodes ([ A | B ])') if defined $n->{autosplit_basename};
  }
  my @edges = sort { $a->{id} <=> $b->{id} } $graph->edges();
  for my $e (@edges) {
    return (undef, 'an edge to or from a group') unless $e->from()->isa('Graph::Easy::Node') && !$e->from()->isa('Graph::Easy::Group')
      && $e->to()->isa('Graph::Easy::Node') && !$e->to()->isa('Graph::Easy::Group');
    return (undef, 'an edge label with |, which Mermaid cannot hold') if $e->label() =~ /\|/;
  }

  # Mermaid ids: the name where it is one, else n1, n2, ...
  my (%id, %used);
  for my $n (@nodes) {
    my $nm = $n->name();
    if ($nm =~ /^[A-Za-z][A-Za-z0-9_]*\z/ && !$keyword{lc $nm} && !$used{$nm}) {
      $id{$nm} = $nm;
      $used{$nm} = 1;
    }
  }
  my $k = 0;
  for my $n (@nodes) {
    next if exists $id{$n->name()};
    $k++ while $used{"n$k"};
    $id{$n->name()} = "n$k";
    $used{"n$k"} = 1;
  }

  # Attributes left out: every one but labels, edge styles and the flow.
  my %dropped;
  my $note = sub {
    my ($obj, @kept) = @_;
    my %kept = map { $_ => 1 } 'label', 'group', @kept;
    $kept{$_} or $dropped{$_} = 1 for keys %{ $obj->{att} || {} };
  };

  my $decl = sub {
    my $n = shift;
    my $label = text($n->label());
    $note->($n);
    return $id{$n->name()} if $label eq $id{$n->name()};
    return $id{$n->name()} . '["' . $label . '"]';
  };

  # Groups, in creation order, each with its members and child groups.
  my @groups = sort { $a->{id} <=> $b->{id} } $graph->groups();
  my (%gid, %children, %members);
  my $gk = 0;
  for my $g (@groups) {
    $gid{$g} = 'g' . $gk++;
    my $parent = $g->{group};
    push @{ $children{defined $parent ? $parent : ''} }, $g;
  }
  for my $n (@nodes) {
    my $g = $n->{group};
    push @{ $members{defined $g ? $g : ''} }, $n;
  }

  my @out;
  my %emitted;
  my $emit_group;
  $emit_group = sub {
    my ($g, $indent) = @_;
    return if $emitted{$g}++;
    $note->($g);
    my $label = text($g->label());
    $label = ' ' if $label eq '';
    push @out, $indent . 'subgraph ' . $gid{$g} . '["' . $label . '"]';
    push @out, "$indent    " . $decl->($_) for @{ $members{$g} || [] };
    $emit_group->($_, "$indent    ") for @{ $children{$g} || [] };
    push @out, $indent . 'end';
  };
  # Top-level nodes in creation order; a group where its first node is.
  my %top_of;
  for my $n (@nodes) {
    my $g = $n->{group};
    next unless defined $g;
    $g = $g->{group} while defined $g->{group};
    $top_of{$n->name()} = $g;
  }
  for my $n (@nodes) {
    if (my $g = $top_of{$n->name()}) {
      $emit_group->($g, '    ');
    } else {
      push @out, '    ' . $decl->($n);
    }
  }
  $emit_group->($_, '    ') for @{ $children{''} || [] };    # groups without nodes

  for my $e (@edges) {
    $note->($e, 'style');
    my $style = $e->attribute('style') || 'solid';
    my $op = $style =~ /^(dot|dash|wave)/ ? '-.->' : $style =~ /^(bold|broad|wide|double)/ ? '==>' : '-->';
    if ($e->bidirectional()) {
      $op = '<-->';
    } elsif ($e->undirected()) {
      $op = '---';
    }
    my $label = text($e->label());
    $label = $label ne '' ? "|$label|" : '';
    push @out, "    $id{$e->from()->name()} $op$label $id{$e->to()->name()}";
  }
  for my $class (keys %{ $graph->{att} || {} }) {
    for my $att (keys %{ $graph->{att}->{$class} || {} }) {
      $dropped{"$class $att"} = 1 unless $class eq 'graph' && $att eq 'flow';
    }
  }

  my %dir = (0 => 'BT', 90 => 'LR', 180 => 'TD', 270 => 'RL');
  my $dir = $dir{ $graph->flow() } || 'LR';
  (my $src = $in) =~ s{.*/}{};
  my $head = "%% Converted from Graph::Easy 0.76 t/in/$src by scripts/graph-easy-to-mermaid.pl\n";
  $head .= '%% dropped: ' . join(', ', sort keys %dropped) . "\n" if %dropped;
  return ($head . "graph $dir\n" . join("\n", @out) . "\n", undef);
}
