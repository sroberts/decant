package pdf

import (
	"strings"
	"testing"
)

func TestTeXMathEncodingSelection(t *testing.T) {
	cases := []struct {
		name  string
		want  *[256]rune
		found bool
	}{
		{"BKSOJG+CMMI10", &OMLEncoding, true},
		{"CMMI7", &OMLEncoding, true},
		// The bold companion shares CMMI's prefix and must not fall through
		// to it by accident; both use OML, so the table is the same, but the
		// ordering in texMathEncodings is what keeps that true.
		{"YFAHJF+CMMIB10", &OMLEncoding, true},
		{"BIKXFS+CMSY10", &OMSEncoding, true},
		{"CMBSY10", &OMSEncoding, true},
		{"YMYJLL+CMEX10", &OMXEncoding, true},
		{"DUGPCC+MSAM10", &AMSAEncoding, true},
		{"BMXTTE+MSBM10", &AMSBEncoding, true},

		// Math families whose layout is not transcribed. Reading these with
		// someone else's table would produce confident nonsense.
		{"MZFLCI+EUFM10", nil, false},
		{"RSFS10", nil, false},
		{"WASY10", nil, false},
		{"STMARY10", nil, false},

		// Text families keep OT1, and non-TeX fonts are untouched.
		{"FJKNGJ+SFRM1095", nil, false},
		{"CMR10", nil, false},
		{"Helvetica", nil, false},
		{"AAAAAP+LINE10", nil, false},
	}
	for _, c := range cases {
		got, ok := texMathEncoding(c.name)
		if ok != c.found {
			t.Errorf("texMathEncoding(%q) found = %v, want %v", c.name, ok, c.found)
			continue
		}
		if ok && got != c.want {
			t.Errorf("texMathEncoding(%q) returned the wrong table", c.name)
		}
	}
}

// TestTeXMathEncodingsDecodeKnownCodes pins a sample of each table against
// the source AFM. These are the codes a mathematics document hits most, so a
// silent transcription slip would show here first.
func TestTeXMathEncodingsDecodeKnownCodes(t *testing.T) {
	cases := []struct {
		table *[256]rune
		name  string
		code  byte
		want  rune
	}{
		// OML: Greek, then the italic Latin that shares ASCII positions.
		{&OMLEncoding, "OML", 0x00, 'Γ'},
		{&OMLEncoding, "OML", 0x0B, 'α'},
		{&OMLEncoding, "OML", 0x16, 'μ'},
		{&OMLEncoding, "OML", 0x21, 'ω'},
		{&OMLEncoding, "OML", 0x40, '∂'},
		{&OMLEncoding, "OML", 0x41, 'A'},
		{&OMLEncoding, "OML", 0x78, 'x'},

		// OMS: the symbols that carry set-theoretic prose.
		{&OMSEncoding, "OMS", 0x00, '−'},
		{&OMSEncoding, "OMS", 0x0F, '•'}, // itemize bullets come from here
		{&OMSEncoding, "OMS", 0x14, '≤'},
		{&OMSEncoding, "OMS", 0x1A, '⊂'},
		{&OMSEncoding, "OMS", 0x21, '→'},
		{&OMSEncoding, "OMS", 0x32, '∈'},
		{&OMSEncoding, "OMS", 0x38, '∀'},
		{&OMSEncoding, "OMS", 0x3B, '∅'},
		{&OMSEncoding, "OMS", 0x40, 'ℵ'},

		// OMX: the display operators, which are the mappable half.
		{&OMXEncoding, "OMX", 0x50, '∑'},
		{&OMXEncoding, "OMX", 0x51, '∏'},
		{&OMXEncoding, "OMX", 0x5A, '∫'},

		// AMS.
		{&AMSAEncoding, "AMSA", 0x03, '□'},
		{&AMSBEncoding, "AMSB", 0x40, '∄'},
	}
	for _, c := range cases {
		if got := c.table[c.code]; got != c.want {
			t.Errorf("%s[0x%02X] = %q (U+%04X), want %q (U+%04X)",
				c.name, c.code, got, got, c.want, c.want)
		}
	}
}

// TestGreekMapsIntoTheGreekBlock covers the three names corrected against
// glyphtounicode.tex.
//
// The Adobe glyph list resolves Delta, Omega and mu to compatibility
// characters -- INCREMENT, OHM SIGN, MICRO SIGN -- which is right for a text
// font honouring the list and wrong for a math font, where the code is the
// letter. Nothing else would have caught it: U+2206 and U+0394 are visually
// identical in most faces, so the output looks correct while sorting,
// searching and screen readers all disagree with it.
func TestGreekMapsIntoTheGreekBlock(t *testing.T) {
	for _, c := range []struct {
		name string
		want rune
	}{
		{"Delta", 0x0394}, {"Omega", 0x03A9}, {"mu", 0x03BC},
		{"Gamma", 0x0393}, {"nu", 0x03BD}, {"pi", 0x03C0},
	} {
		got, ok := texMathGlyphs[c.name]
		if !ok {
			t.Errorf("texMathGlyphs has no %q", c.name)
			continue
		}
		if got != c.want {
			t.Errorf("texMathGlyphs[%q] = U+%04X, want U+%04X", c.name, got, c.want)
		}
		inGreek := (got >= 0x0370 && got <= 0x03FF) || (got >= 0x1F00 && got <= 0x1FFF)
		if !inGreek {
			t.Errorf("texMathGlyphs[%q] = U+%04X is outside the Greek block", c.name, got)
		}
	}
}

// TestTeXMathGlyphsAvoidPrivateUse is load-bearing rather than tidy.
//
// glyphtounicode maps the delimiter assembly pieces into the Adobe private
// use area. Stage 5 uses that same range for its superscript sentinels, so a
// PUA rune arriving from a font would be read as decant's own marker and
// silently corrupt the text around it. Emitting one would also render as
// tofu. Both reasons say the same thing: never map into the PUA.
func TestTeXMathGlyphsAvoidPrivateUse(t *testing.T) {
	for name, r := range texMathGlyphs {
		if r >= 0xE000 && r <= 0xF8FF {
			t.Errorf("texMathGlyphs[%q] = U+%04X is in the private use area", name, r)
		}
		if r == 0 || r == 0xFFFD {
			t.Errorf("texMathGlyphs[%q] = U+%04X is not a usable rune", name, r)
		}
	}
}

// TestTeXMathTablesResolveTheirNames checks that every name the encodings
// carry either resolves or is one of the pieces documented as unmappable.
// A name that resolves to nothing by accident -- a typo in the table -- is
// otherwise indistinguishable from one left out on purpose.
func TestTeXMathTablesResolveTheirNames(t *testing.T) {
	// The delimiter and arrow segments TeX stacks to span several lines.
	// A stretched brace has no reflowable representation.
	unmappable := map[string]bool{
		"arrowaxisleft": true, "arrowaxisright": true, "arrowvertex": true,
		"axisshort": true, "braceex": true, "braceleftbt": true,
		"braceleftmid": true, "bracelefttp": true, "bracerightbt": true,
		"bracerightmid": true, "bracerighttp": true, "bracketleftbt": true,
		"bracketleftex": true, "bracketlefttp": true, "bracketrightbt": true,
		"bracketrightex": true, "bracketrighttp": true, "parenleftbt": true,
		"parenleftex": true, "parenlefttp": true, "parenrightbt": true,
		"parenrightex": true, "parenrighttp": true,
	}
	tables := map[string]*[256]string{
		"oml": &omlNames, "oms": &omsNames, "omx": &omxNames,
		"amsa": &amsaNames, "amsb": &amsbNames,
	}
	for tn, tbl := range tables {
		enc := texEncoding(tbl)
		for code, name := range tbl {
			if name == "" {
				continue
			}
			// The AFMs name a few codes after the font itself.
			if strings.HasPrefix(name, "cm") || strings.HasPrefix(name, "ms") {
				continue
			}
			if enc[code] == 0 && !unmappable[name] {
				t.Errorf("%s[0x%02X] = %q resolves to nothing", tn, code, name)
			}
			if enc[code] != 0 && unmappable[name] {
				t.Errorf("%s[0x%02X] = %q was expected to be unmappable but "+
					"resolved to U+%04X", tn, code, name, enc[code])
			}
		}
	}
}

// TestGlyphNameToRuneKnowsMathNames covers the second path into the same
// data: a PDF that does declare /Differences with TeX math names, which
// failed exactly like one declaring no encoding at all.
func TestGlyphNameToRuneKnowsMathNames(t *testing.T) {
	cases := []struct {
		name string
		want rune
	}{
		{"alpha", 'α'},
		{"summationdisplay", '∑'},
		{"lessequal", '≤'},
		{"element", '∈'},
		{"partialdiff", '∂'},
		{"emptyset", '∅'},
		// Still resolved by the Adobe list, and must not regress.
		{"bullet", '•'},
		{"A", 'A'},
	}
	for _, c := range cases {
		got, ok := GlyphNameToRune(c.name)
		if !ok || got != c.want {
			t.Errorf("GlyphNameToRune(%q) = %q, %v; want %q", c.name, got, ok, c.want)
		}
	}
	// A name in neither list still reports failure rather than a wrong rune.
	if r, ok := GlyphNameToRune("notaglyphname"); ok {
		t.Errorf("GlyphNameToRune(\"notaglyphname\") = %q, want no match", r)
	}
}

// TestTeXMathDoesNotDisturbTextFonts guards the precedence in loadSimple:
// a text family keeps OT1, which the math tables would silently break since
// both claim codes 0x00-0x7F.
func TestTeXMathDoesNotDisturbTextFonts(t *testing.T) {
	for _, n := range []string{"CMR10", "FJKNGJ+SFRM1095", "LMROMAN10-REGULAR"} {
		if _, ok := texMathEncoding(n); ok {
			t.Errorf("texMathEncoding(%q) claimed a text font", n)
		}
	}
	// OT1 and OML disagree at 0x0B: a ligature against alpha. If the two
	// were ever conflated this is where it would show.
	if OT1Encoding[0x0B] == OMLEncoding[0x0B] {
		t.Error("OT1 and OML agree at 0x0B; one of the tables is wrong")
	}
}
