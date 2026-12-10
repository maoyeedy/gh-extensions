#!/usr/bin/env bash
# Warn/error when a UI glyph used in TUI source is missing from JetBrains Mono.
#
# Usage: font-glyphs.sh [font-family]
# Scans non-test Go files under internal/ and gh-*/internal/tui/ for \uXXXX
# escapes and checks each codepoint against the font's cmap. Skips with a
# warning when the font is not installed (so it is safe on machines without it).
set -eu

font=${1:-"JetBrains Mono"}
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
cd "$here/.."

escapes=$(grep -RhoE '\\u[0-9a-fA-F]{4}' internal/tuikit gh-*/internal/tui --include='*.go' --exclude='*_test.go' 2>/dev/null | sort -u || true)
if [ -z "$escapes" ]; then
  echo "font-glyphs: no \\uXXXX escapes found in scanned UI sources"
  exit 0
fi

printf '%s\n' "$escapes" | perl -e '
use strict;
use warnings;
use File::Find;

my ($font_name) = @ARGV;
my $needle = lc($font_name);
$needle =~ s/[\s-]+//g;

# Find a matching font file (prefer Regular). No font => skip, not fail.
my @roots = (
  "$ENV{HOME}/.local/share/fonts",
  "/usr/share/fonts",
  "/usr/local/share/fonts",
  "$ENV{HOME}/Library/Fonts",
  "/Library/Fonts",
  "/c/Windows/Fonts",
  "$ENV{HOME}/AppData/Local/Microsoft/Windows/Fonts",
);
my @candidates;
for my $root (@roots) {
  next unless -d $root;
  File::Find::find({
    no_chdir => 1,
    wanted => sub {
      return unless -f $_ && /\.(ttf|otf)$/i;
      my $base = lc($_);
      $base =~ s{.*/}{}s;
      $base =~ s/[\s-]+//g;
      push @candidates, $_ if index($base, $needle) != -1;
    },
  }, $root);
}
my $font_file;
for my $c (@candidates) {
  if (lc($c) =~ /regular/) { $font_file = $c; last; }
}
$font_file = $candidates[0] if !defined($font_file) && @candidates;
if (!defined($font_file)) {
  print STDERR "font-glyphs: $font_name not found; skipping glyph coverage check\n";
  exit 0;
}

open my $fh, "<:raw", $font_file or do {
  print STDERR "font-glyphs: cannot read $font_file: $!\n";
  exit 0;
};
my $data = do { local $/; <$fh> };
close $fh;

sub u16 { return unpack("n", substr($data, $_[0], 2)); }
sub s16 { my $v = unpack("n", substr($data, $_[0], 2)); return $v >= 0x8000 ? $v - 0x10000 : $v; }
sub u32 { return unpack("N", substr($data, $_[0], 4)); }

sub has_char {
  my ($cp) = @_;
  my $num_tables = u16(4);
  my $cmap_offset;
  for (my $i = 0; $i < $num_tables; $i++) {
    my $off = 12 + $i * 16;
    my $tag = substr($data, $off, 4);
    if ($tag eq "cmap") { $cmap_offset = u32($off + 8); last; }
  }
  return 0 if !defined $cmap_offset;
  my $num_sub = u16($cmap_offset + 2);
  for (my $i = 0; $i < $num_sub; $i++) {
    my $off = $cmap_offset + 4 + $i * 8;
    my $sub_offset = u32($off + 4);
    my $table_off = $cmap_offset + $sub_offset;
    my $fmt = u16($table_off);
    if ($fmt == 4) {
      my $segCount = u16($table_off + 6) / 2;
      my $endCodes_off = $table_off + 14;
      my $startCodes_off = $endCodes_off + 2 * $segCount + 2;
      my $idRange_off = $startCodes_off + 2 * $segCount;
      my $idDelta_off = $idRange_off + 2 * $segCount;
      for (my $j = 0; $j < $segCount; $j++) {
        my $endCode = u16($endCodes_off + $j * 2);
        my $startCode = u16($startCodes_off + $j * 2);
        next if $cp < $startCode || $cp > $endCode;
        my $idRange = u16($idRange_off + $j * 2);
        my $idDelta = s16($idDelta_off + $j * 2);
        my $glyph;
        if ($idRange == 0) {
          $glyph = ($cp + $idDelta) & 0xFFFF;
        } else {
          my $glyph_off = $idRange_off + $j * 2 + $idRange + 2 * ($cp - $startCode);
          $glyph = u16($glyph_off);
          $glyph = ($glyph + $idDelta) & 0xFFFF if $glyph != 0;
        }
        return $glyph != 0 ? 1 : 0;
      }
    } elsif ($fmt == 12) {
      my $nGroups = u32($table_off + 12);
      my $p = $table_off + 16;
      for (my $g = 0; $g < $nGroups; $g++) {
        my $startChar = u32($p);
        my $endChar = u32($p + 4);
        return 1 if $cp >= $startChar && $cp <= $endChar;
        $p += 12;
      }
    }
  }
  return 0;
}

my @missing;
my $count = 0;
while (my $line = <STDIN>) {
  chomp $line;
  $line =~ s/^\s+|\s+$//g;
  next if $line eq "";
  next unless $line =~ /^\\u([0-9a-fA-F]{4})$/;
  $count++;
  my $cp = hex($1);
  push @missing, [$line, $cp] if !has_char($cp);
}

if (@missing) {
  print STDERR "font-glyphs: $font_name ($font_file) is missing UI glyphs:\n";
  for my $m (@missing) {
    printf STDERR "  %s  U+%04X\n", $m->[0], $m->[1];
  }
  exit 1;
}

print "font-glyphs: $count glyph(s) present in $font_name\n";
' -- "$font"
