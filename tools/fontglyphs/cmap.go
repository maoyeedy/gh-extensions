package main

import "encoding/binary"

// font is an sfnt (TTF/OTF) held as raw bytes with its cmap subtables
// resolved. Every read is bounds-checked and yields 0 past the end of the
// data, so a truncated or malformed font degrades to "glyph missing" instead
// of panicking, mirroring the replaced perl script's undef arithmetic.
//
// The format 4 segment math follows the OpenType spec: idDelta and
// idRangeOffset are read from their spec offsets. The replaced script read
// the two arrays swapped, which false-reported present glyphs as missing (26
// codepoints on JetBrains Mono Regular, verified against fontTools over the
// whole BMP on 2026-12-19); this parser does not reproduce that bug.
type font struct {
	data []byte
	subs []cmapSubtable
}

// cmapSubtable is one cmap encoding record: the subtable format and its
// absolute offset in data.
type cmapSubtable struct {
	format uint16
	off    int
}

func parseFont(data []byte) *font {
	f := &font{data: data}
	f.subs = f.cmapSubtables()
	return f
}

func (f *font) u16(off int) uint16 {
	if off < 0 || off+2 > len(f.data) {
		return 0
	}
	return binary.BigEndian.Uint16(f.data[off:])
}

func (f *font) s16(off int) int16 {
	return int16(f.u16(off))
}

func (f *font) u32(off int) uint32 {
	if off < 0 || off+4 > len(f.data) {
		return 0
	}
	return binary.BigEndian.Uint32(f.data[off:])
}

func (f *font) tag(off int) string {
	if off < 0 || off+4 > len(f.data) {
		return ""
	}
	return string(f.data[off : off+4])
}

// cmapSubtables resolves the encoding records of the first cmap table, in
// record order. A font with no cmap table yields none.
func (f *font) cmapSubtables() []cmapSubtable {
	cmapOff := -1
	for i := 0; i < int(f.u16(4)); i++ {
		rec := 12 + i*16
		if f.tag(rec) == "cmap" {
			cmapOff = int(f.u32(rec + 8))
			break
		}
	}
	if cmapOff < 0 {
		return nil
	}
	var subs []cmapSubtable
	for i := 0; i < int(f.u16(cmapOff+2)); i++ {
		rec := cmapOff + 4 + i*8
		off := cmapOff + int(f.u32(rec+4))
		subs = append(subs, cmapSubtable{format: f.u16(off), off: off})
	}
	return subs
}

// hasChar reports whether the font maps cp to a non-zero glyph. Subtables are
// tried in encoding-record order and the first format 4 or 12 subtable that
// covers cp decides the verdict, even when it maps cp to glyph 0; other
// formats are skipped, as in the replaced script.
func (f *font) hasChar(cp uint32) bool {
	for _, sub := range f.subs {
		var present, decided bool
		switch sub.format {
		case 4:
			present, decided = f.format4(sub.off, cp)
		case 12:
			present, decided = f.format12(sub.off, cp)
		default:
			continue
		}
		if decided {
			return present
		}
	}
	return false
}

// format4 answers cp from a format 4 subtable at off. decided is false when
// no segment spans cp, so the caller moves on to the next subtable.
func (f *font) format4(off int, cp uint32) (present, decided bool) {
	segCount := int(f.u16(off+6)) / 2
	endCodes := off + 14
	startCodes := endCodes + 2*segCount + 2 // endCodes, then reservedPad
	idDeltas := startCodes + 2*segCount
	idRangeOffsets := idDeltas + 2*segCount
	for j := 0; j < segCount; j++ {
		start := uint32(f.u16(startCodes + 2*j))
		end := uint32(f.u16(endCodes + 2*j))
		if cp < start || cp > end {
			continue
		}
		delta := int32(f.s16(idDeltas + 2*j))
		ro := int(f.u16(idRangeOffsets + 2*j))
		var glyph uint32
		if ro == 0 {
			glyph = (cp + uint32(delta)) & 0xFFFF
		} else {
			addr := idRangeOffsets + 2*j + ro + 2*int(cp-start)
			glyph = uint32(f.u16(addr))
			if glyph != 0 {
				glyph = (glyph + uint32(delta)) & 0xFFFF
			}
		}
		return glyph != 0, true
	}
	return false, false
}

// format12 answers cp from a format 12 subtable at off. The glyph is
// startGlyphID + (cp - startCharCode), so a group that maps cp to glyph 0
// counts as missing. decided is false when no group spans cp.
func (f *font) format12(off int, cp uint32) (present, decided bool) {
	for g := 0; g < int(f.u32(off+12)); g++ {
		p := off + 16 + 12*g
		start := f.u32(p)
		end := f.u32(p + 4)
		if cp < start || cp > end {
			continue
		}
		glyph := f.u32(p+8) + (cp - start)
		return glyph != 0, true
	}
	return false, false
}
