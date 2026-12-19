package main

import (
	"encoding/binary"
	"testing"
)

func u16b(b []byte, v uint16) []byte {
	var x [2]byte
	binary.BigEndian.PutUint16(x[:], v)
	return append(b, x[:]...)
}

func s16b(b []byte, v int16) []byte {
	return u16b(b, uint16(v))
}

func u32b(b []byte, v uint32) []byte {
	var x [4]byte
	binary.BigEndian.PutUint32(x[:], v)
	return append(b, x[:]...)
}

// seg4 is one format 4 segment. glyphs, when non-empty, is placed in the
// glyphIdArray and the segment's idRangeOffset is computed to point at it; an
// empty glyphs slice means idRangeOffset 0 (pure delta mapping).
type seg4 struct {
	start, end uint16
	delta      int16
	glyphs     []uint16
}

func buildFmt4(segs []seg4) []byte {
	n := len(segs)
	b := make([]byte, 0, 32+16*n)
	b = u16b(b, 4) // format
	b = u16b(b, 0) // length, unused by the parser
	b = u16b(b, 0) // language
	b = u16b(b, uint16(2*n))
	b = u16b(b, 0) // searchRange
	b = u16b(b, 0) // entrySelector
	b = u16b(b, 0) // rangeShift
	for _, s := range segs {
		b = u16b(b, s.end)
	}
	b = u16b(b, 0) // reservedPad
	for _, s := range segs {
		b = u16b(b, s.start)
	}
	for _, s := range segs {
		b = s16b(b, s.delta)
	}
	ros := make([]uint16, n)
	prefix := 0
	for j, s := range segs {
		if len(s.glyphs) == 0 {
			continue
		}
		ros[j] = uint16(2 * (n - j + prefix))
		prefix += len(s.glyphs)
	}
	for _, ro := range ros {
		b = u16b(b, ro)
	}
	for _, s := range segs {
		for _, g := range s.glyphs {
			b = u16b(b, g)
		}
	}
	return b
}

type group12 struct {
	start, end, glyph uint32
}

func buildFmt12(groups []group12) []byte {
	b := make([]byte, 0, 16+12*len(groups))
	b = u16b(b, 12) // format
	b = u16b(b, 0)  // reserved
	b = u32b(b, 0)  // length, unused by the parser
	b = u32b(b, 0)  // language
	b = u32b(b, uint32(len(groups)))
	for _, g := range groups {
		b = u32b(b, g.start)
		b = u32b(b, g.end)
		b = u32b(b, g.glyph)
	}
	return b
}

// cmapRecord is one encoding record: platform, encoding, and its subtable.
type cmapRecord struct {
	platform, encoding uint16
	sub                []byte
}

// buildFont wraps records in a minimal sfnt whose only table is cmap.
func buildFont(records []cmapRecord) []byte {
	cmap := make([]byte, 0, 64)
	cmap = u16b(cmap, 0) // version
	cmap = u16b(cmap, uint16(len(records)))
	body := make([]byte, 0, 64)
	offsets := make([]uint32, 0, len(records))
	for _, r := range records {
		offsets = append(offsets, uint32(4+8*len(records)+len(body)))
		body = append(body, r.sub...)
	}
	for i, r := range records {
		cmap = u16b(cmap, r.platform)
		cmap = u16b(cmap, r.encoding)
		cmap = u32b(cmap, offsets[i])
	}
	cmap = append(cmap, body...)

	font := make([]byte, 0, 28+len(cmap))
	font = u32b(font, 0x00010000) // sfnt version
	font = u16b(font, 1)          // numTables
	font = u16b(font, 0)          // searchRange
	font = u16b(font, 0)          // entrySelector
	font = u16b(font, 0)          // rangeShift
	font = append(font, "cmap"...)
	font = u32b(font, 0)                 // checksum
	font = u32b(font, 28)                // table offset
	font = u32b(font, uint32(len(cmap))) // table length
	return append(font, cmap...)
}

func TestHasCharFormat4(t *testing.T) {
	f := parseFont(buildFont([]cmapRecord{{platform: 3, encoding: 1, sub: buildFmt4([]seg4{
		{start: 0x20, end: 0x7e, delta: -0x1f},
		{start: 0x100, end: 0x10f, delta: -0x100},
		{start: 0x2500, end: 0x2500, glyphs: []uint16{0x1234}},
		{start: 0x2713, end: 0x2713, glyphs: []uint16{0}},
		{start: 0xffff, end: 0xffff, delta: 1},
	})}}))
	tests := []struct {
		name string
		cp   uint32
		want bool
	}{
		{"delta mapping yields a glyph", 0x41, true},          // 0x41 - 0x1f = 0x22
		{"delta mapping to glyph 0 is missing", 0x100, false}, // 0x100 - 0x100 = 0
		{"delta mapping past glyph 0 is present", 0x101, true},
		{"glyphIdArray entry is present", 0x2500, true},
		{"glyphIdArray entry 0 is missing", 0x2713, false},
		{"codepoint outside every segment is missing", 0x2000, false},
		{"sentinel segment does not cover its neighbors", 0xfffe, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := f.hasChar(tt.cp); got != tt.want {
				t.Errorf("hasChar(U+%04X) = %v, want %v", tt.cp, got, tt.want)
			}
		})
	}
}

func TestHasCharFormat12(t *testing.T) {
	f := parseFont(buildFont([]cmapRecord{{platform: 3, encoding: 10, sub: buildFmt12([]group12{
		{start: 0x1f300, end: 0x1f30f, glyph: 0x500},
		{start: 0x2000, end: 0x2001, glyph: 0},
	})}}))
	tests := []struct {
		name string
		cp   uint32
		want bool
	}{
		{"group codepoint is present", 0x1f305, true}, // glyph 0x500 + 5
		{"codepoint outside every group is missing", 0x1f400, false},
		{"group start mapping to glyph 0 is missing", 0x2000, false},
		{"group offset past glyph 0 is present", 0x2001, true}, // glyph 0 + 1
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := f.hasChar(tt.cp); got != tt.want {
				t.Errorf("hasChar(U+%04X) = %v, want %v", tt.cp, got, tt.want)
			}
		})
	}
}

func TestHasCharFirstCoveringSubtableDecides(t *testing.T) {
	missing4 := buildFmt4([]seg4{{start: 0x41, end: 0x41, delta: -0x41}}) // glyph 0
	present12 := buildFmt12([]group12{{start: 0x41, end: 0x41, glyph: 7}})
	tests := []struct {
		name    string
		records []cmapRecord
		want    bool
	}{
		{
			name:    "format 4 first decides missing",
			records: []cmapRecord{{3, 1, missing4}, {3, 10, present12}},
			want:    false,
		},
		{
			name:    "format 12 first decides present",
			records: []cmapRecord{{3, 10, present12}, {3, 1, missing4}},
			want:    true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := parseFont(buildFont(tt.records))
			if got := f.hasChar(0x41); got != tt.want {
				t.Errorf("hasChar(U+0041) = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHasCharWithoutCmap(t *testing.T) {
	// A font whose only table is glyf has no cmap to answer from.
	data := make([]byte, 0, 28)
	data = u32b(data, 0x00010000)
	data = u16b(data, 1)
	data = u16b(data, 0)
	data = u16b(data, 0)
	data = u16b(data, 0)
	data = append(data, "glyf"...)
	data = u32b(data, 0)
	data = u32b(data, 28)
	data = u32b(data, 0)
	if parseFont(data).hasChar(0x41) {
		t.Error("hasChar(U+0041) = true on a font with no cmap, want false")
	}
}

func TestHasCharTruncatedData(t *testing.T) {
	full := buildFont([]cmapRecord{{3, 1, buildFmt4([]seg4{{start: 0x41, end: 0x41}})}})
	tests := []struct {
		name string
		data []byte
	}{
		{"nil", nil},
		{"empty", []byte{}},
		{"three bytes", []byte{0, 1, 2}},
		{"header without table record", make([]byte, 27)},
		{"cmap tag but truncated table", full[:30]},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if parseFont(tt.data).hasChar(0x41) {
				t.Errorf("hasChar(U+0041) = true on %d bytes, want false", len(tt.data))
			}
		})
	}
}
