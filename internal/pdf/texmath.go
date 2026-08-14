package pdf

import "strings"

// TeX math font support, spec section 4.2.
//
// TeX sets mathematics in families -- CMMI for italic variables, CMSY for
// symbols, CMEX for large operators and delimiters, MSAM and MSBM for the
// AMS symbol sets -- which pdfTeX embeds as symbolic Type1 or CFF programs
// carrying no /Encoding and no /ToUnicode. sfnt cannot parse either format
// to recover a built-in encoding, so nothing in the PDF says how to read
// them and every glyph decodes to U+FFFD. On the corpus mathematics
// textbook that was a 2.4% document-wide decode failure rate and 12% on
// the worst page, the single largest source of mojibake on academic input.
//
// The tables below close that. Codes come from the fonts' own AFM metrics
// in TeX Live; Unicode values come from pdfTeX's glyphtounicode.tex, which
// is the mapping pdfTeX itself writes into /ToUnicode when a document asks
// for it. Both are factual correspondences about an encoding rather than
// vendored files; see THIRD_PARTY.md.
//
// This is extraction, not typesetting. A formula becomes the sequence of
// characters it is drawn from, so "x^2" arrives as "x2" and a fraction
// loses its bar. Spec section 1 puts MathML out of scope; the goal here is
// that a reader sees sigma rather than a replacement character.

// texMathGlyphs maps TeX math glyph names to Unicode.
//
// GlyphNameToRune consults it after the Adobe glyph list, so a PDF that
// does supply /Differences with these names benefits too -- dvips output
// often does, and those documents failed the same way.
//
// Names absent here are deliberate. The delimiter assembly pieces
// (parenleftex, bracelefttp, braceex and friends) are the segments TeX
// stacks to build a delimiter spanning several lines. glyphtounicode maps
// them into the Adobe private use area, which would render as tofu in a
// reader and collide with the private-use sentinels stage 5 uses for
// superscripts. A stretched brace has no reflowable representation, so it
// stays a reported decode failure rather than becoming a wrong character.
// Three names are corrected against their source. The Adobe glyph list
// resolves Delta to U+2206 INCREMENT, Omega to U+2126 OHM SIGN and mu to
// U+00B5 MICRO SIGN, and glyphtounicode.tex inherits all three. Those are
// compatibility characters -- Unicode itself normalises them to the Greek
// letters under NFKC -- and in a math font the code is unambiguously the
// letter. Every other Greek name in the table already maps into the Greek
// block, so leaving these three would have made mu alone inconsistent with
// nu beside it.
var texMathGlyphs = map[string]rune{
	"A": 'A', "B": 'B', "C": 'C', "D": 'D', "Delta": 0x0394,
	"Digamma": 0xD875, "E": 'E', "F": 'F', "Finv": 0x2132, "G": 'G',
	"Gamma": 0x0393, "Gmir": 0x2141, "H": 'H', "I": 'I', "Ifractur": 0x2111,
	"J": 'J', "K": 'K', "L": 'L', "Lambda": 0x039B, "M": 'M', "N": 'N',
	"O": 'O', "Omega": 0x03A9, "Omegainv": 0x2127, "P": 'P', "Phi": 0x03A6,
	"Pi": 0x03A0, "Psi": 0x03A8, "Q": 'Q', "R": 'R', "Rfractur": 0x211C,
	"S": 'S', "Sigma": 0x03A3, "T": 'T', "Theta": 0x0398, "U": 'U',
	"Upsilon": 0x03A5, "V": 'V', "W": 'W', "X": 'X', "Xi": 0x039E, "Y": 'Y',
	"Yen": 0x00A5, "Z": 'Z', "a": 'a', "aleph": 0x2135, "alpha": 0x03B1,
	"angbracketleft": 0x27E8, "angbracketleftBig": 0x27E8,
	"angbracketleftBigg": 0x27E8, "angbracketleftbig": 0x27E8,
	"angbracketleftbigg": 0x27E8, "angbracketright": 0x27E9,
	"angbracketrightBig": 0x27E9, "angbracketrightBigg": 0x27E9,
	"angbracketrightbig": 0x27E9, "angbracketrightbigg": 0x27E9,
	"angle": 0x2220, "anticlockwise": 0x27F2, "approxequal": 0x2248,
	"approxorequal": 0x224A, "archleftdown": 0x21B6, "archrightdown": 0x21B7,
	"arrowboth": 0x2194, "arrowbothv": 0x2195, "arrowbt": 0x2193,
	"arrowdblboth": 0x21D4, "arrowdblbothv": 0x21D5, "arrowdblbt": 0x21D3,
	"arrowdbldown": 0x21D3, "arrowdblleft": 0x21D0, "arrowdblright": 0x21D2,
	"arrowdbltp": 0x21D1, "arrowdblup": 0x21D1, "arrowdown": 0x2193,
	"arrowhookleft": 0x21AA, "arrowhookright": 0x21A9, "arrowleft": 0x2190,
	"arrowleftbothalf": 0x21BD, "arrowlefttophalf": 0x21BC,
	"arrownortheast": 0x2197, "arrownorthwest": 0x2196,
	"arrowparrleftright": 0x21C6, "arrowparrrightleft": 0x21C4,
	"arrowright": 0x2192, "arrowrightbothalf": 0x21C1,
	"arrowrighttophalf": 0x21C0, "arrowsoutheast": 0x2198,
	"arrowsouthwest": 0x2199, "arrowtailleft": 0x21A2,
	"arrowtailright": 0x21A3, "arrowtp": 0x2191, "arrowtripleleft": 0x21DA,
	"arrowtripleright": 0x21DB, "arrowup": 0x2191, "arrowvertexdbl": 0x20E6,
	"asteriskmath": 0x2217, "b": 'b', "backslash": 0x005C,
	"backslashBig": 0x005C, "backslashBigg": 0x005C, "backslashbig": 0x005C,
	"backslashbigg": 0x005C, "bar": '|', "bardbl": 0x2225, "barshort": 0x2223,
	"because": 0x2235, "beta": 0x03B2, "beth": 0x2136, "between": 0x226C,
	"bracehtipdownleft": 0x23DF, "bracehtipdownright": 0x23DF,
	"bracehtipupleft": 0x23DE, "bracehtipupright": 0x23DE, "braceleft": '{',
	"braceleftBig": '{', "braceleftBigg": '{', "braceleftbig": '{',
	"braceleftbigg": '{', "braceright": '}', "bracerightBig": '}',
	"bracerightBigg": '}', "bracerightbig": '}', "bracerightbigg": '}',
	"bracketleftBig": '[', "bracketleftBigg": '[', "bracketleftbig": '[',
	"bracketleftbigg": '[', "bracketrightBig": ']', "bracketrightBigg": ']',
	"bracketrightbig": ']', "bracketrightbigg": ']', "bullet": 0x2022,
	"c": 'c', "ceilingleft": 0x2308, "ceilingleftBig": 0x2308,
	"ceilingleftBigg": 0x2308, "ceilingleftbig": 0x2308,
	"ceilingleftbigg": 0x2308, "ceilingright": 0x2309,
	"ceilingrightBig": 0x2309, "ceilingrightBigg": 0x2309,
	"ceilingrightbig": 0x2309, "ceilingrightbigg": 0x2309, "check": 0x2713,
	"chi": 0x03C7, "circleR": 0x00AE, "circleS": 0x24C8,
	"circleasterisk": 0x229B, "circlecopyrt": 0x20DD, "circledivide": 0x2298,
	"circledot": 0x2299, "circledotdisplay": 0x2A00, "circledottext": 0x2A00,
	"circleequal": 0x229C, "circleminus": 0x2296, "circlemultiply": 0x2297,
	"circlemultiplydisplay": 0x2A02, "circlemultiplytext": 0x2A02,
	"circleplus": 0x2295, "circleplusdisplay": 0x2A01,
	"circleplustext": 0x2A01, "circlering": 0x229A, "clockwise": 0x27F3,
	"club": 0x2663, "comma": ',', "complement": 0x2201,
	"contintegraldisplay": 0x222E, "contintegraltext": 0x222E,
	"coproduct": 0x2A3F, "coproductdisplay": 0x2210, "coproducttext": 0x2210,
	"curlyleft": 0x21AB, "curlyright": 0x21AC, "d": 'd', "dagger": 0x2020,
	"daggerdbl": 0x2021, "daleth": 0x2138, "dblarrowdwn": 0x21CA,
	"dblarrowheadleft": 0x219E, "dblarrowheadright": 0x21A0,
	"dblarrowleft": 0x21D4, "dblarrowright": 0x21D2, "dblarrowup": 0x21C8,
	"defines": 0x225C, "delta": 0x03B4, "diamond": 0x2666,
	"diamondmath": 0x22C4, "diamondsolid": 0x2666, "difference": 0x224F,
	"divide": 0x00F7, "dividemultiply": 0x22C7, "dotlessi": 0x0131,
	"dotlessj": 0x0237, "dotplus": 0x2214, "downfall": 0x22CE,
	"downslope": 0x29F9, "e": 'e', "eightoldstyle": '8', "element": 0x2208,
	"emptyset": 0x2205, "epsilon": 0x03B5, "epsilon1": 0x03F5,
	"epsiloninv": 0x03F6, "equaldotleftright": 0x2252,
	"equaldotrightleft": 0x2253, "equalorfollows": 0x22DF,
	"equalorgreater": 0x2A96, "equalorless": 0x2A95,
	"equalorprecedes": 0x22DE, "equalorsimilar": 0x2242, "equalsdots": 0x2251,
	"equivalence": 0x2261, "equivasymptotic": 0x224D, "eta": 0x03B7,
	"eth": 0x00F0, "existential": 0x2203, "f": 'f', "fiveoldstyle": '5',
	"flat": 0x266D, "floorleft": 0x230A, "floorleftBig": 0x230A,
	"floorleftBigg": 0x230A, "floorleftbig": 0x230A, "floorleftbigg": 0x230A,
	"floorright": 0x230B, "floorrightBig": 0x230B, "floorrightBigg": 0x230B,
	"floorrightbig": 0x230B, "floorrightbigg": 0x230B,
	"follownotdbleqv": 0x2ABA, "follownotslnteql": 0x2AB6,
	"followornoteqvlnt": 0x22E9, "follows": 0x227B, "followsequal": 0x2AB0,
	"followsorcurly": 0x227D, "followsorequal": 0x227F, "forces": 0x22A9,
	"forcesbar": 0x22AA, "fork": 0x22D4, "fouroldstyle": '4', "frown": 0x2322,
	"g": 'g', "gamma": 0x03B3, "geomequivalent": 0x224E, "gimel": 0x05D2,
	"greater": '>', "greaterdbleqlless": 0x2A8C, "greaterdblequal": 0x2267,
	"greaterdot": 0x22D7, "greaterequal": 0x2265, "greaterlessequal": 0x22DB,
	"greatermuch": 0x226B, "greaternotdblequal": 0x2A8A,
	"greaternotequal": 0x2A88, "greaterorapproxeql": 0x2A86,
	"greaterorequalslant": 0x2A7E, "greaterorless": 0x2277,
	"greaterornotdbleql": 0x2269, "greaterornotequal": 0x2269,
	"greaterornotsimilar": 0x22E7, "greaterorsimilar": 0x2273, "h": 'h',
	"harpoondownleft": 0x21C3, "harpoondownright": 0x21C2,
	"harpoonleftright": 0x21CC, "harpoonrightleft": 0x21CB,
	"harpoonupleft": 0x21BF, "harpoonupright": 0x21BE, "hatwide": 0x02C6,
	"hatwider": 0x02C6, "hatwidest": 0x02C6, "heart": 0x2665, "i": 'i',
	"infinity": 0x221E, "integerdivide": 0x2216, "integral": 0x222B,
	"integraldisplay": 0x222B, "integraltext": 0x222B, "intercal": 0x22BA,
	"intersection": 0x2229, "intersectiondbl": 0x22D2,
	"intersectiondisplay": 0x22C2, "intersectionsq": 0x2293,
	"intersectiontext": 0x22C2, "iota": 0x03B9, "j": 'j', "k": 'k',
	"kappa": 0x03BA, "l": 'l', "lambda": 0x03BB, "latticetop": 0x22A4,
	"less": '<', "lessdbleqlgreater": 0x2A8B, "lessdblequal": 0x2266,
	"lessdot": 0x22D6, "lessequal": 0x2264, "lessequalgreater": 0x22DA,
	"lessmuch": 0x226A, "lessnotdblequal": 0x2A89, "lessnotequal": 0x2A87,
	"lessorapproxeql": 0x2A85, "lessorequalslant": 0x2A7D,
	"lessorgreater": 0x2276, "lessornotdbleql": 0x2268,
	"lessornotequal": 0x2268, "lessornotsimilar": 0x22E6,
	"lessorsimilar": 0x2272, "logicaland": 0x2227,
	"logicalanddisplay": 0x22C0, "logicalandtext": 0x22C0,
	"logicalnot": 0x00AC, "logicalor": 0x2228, "logicalordisplay": 0x22C1,
	"logicalortext": 0x22C1, "lscript": 0x2113, "m": 'm',
	"maltesecross": 0x2720, "mapsto": 0x21A6, "measuredangle": 0x2221,
	"minus": 0x2212, "minusplus": 0x2213, "mu": 0x03BC, "muchgreater": 0x226B,
	"muchless": 0x226A, "multicloseleft": 0x22C9, "multicloseright": 0x22CA,
	"multimap": 0x22B8, "multiopenleft": 0x22CB, "multiopenright": 0x22CC,
	"multiply": 0x00D7, "n": 'n', "nabla": 0x2207, "nand": 0x22BC,
	"natural": 0x266E, "negationslash": 0x0338, "nineoldstyle": '9',
	"notapproxequal": 0x2247, "notarrowboth": 0x21AE, "notarrowleft": 0x219A,
	"notarrowright": 0x219B, "notbar": 0x2224, "notdblarrowboth": 0x21CE,
	"notdblarrowleft": 0x21CD, "notdblarrowright": 0x21CF,
	"notexistential": 0x2204, "notfollows": 0x2281, "notfollowsoreql": 0x2AB0,
	"notforces": 0x22AE, "notforcesextra": 0x22AF, "notgreater": 0x226F,
	"notgreaterdblequal": 0x2267, "notgreaterequal": 0x2271,
	"notgreaterorslnteql": 0x2A7E, "notless": 0x226E,
	"notlessdblequal": 0x2266, "notlessequal": 0x2270,
	"notlessorslnteql": 0x2A7D, "notparallel": 0x2226, "notprecedes": 0x2280,
	"notprecedesoreql": 0x2AAF, "notsatisfies": 0x22AD, "notshortbar": 0x2224,
	"notshortparallel": 0x2226, "notsimilar": 0x2241, "notsubseteql": 0x2288,
	"notsubsetordbleql": 0x2AC5, "notsubsetoreql": 0x228A,
	"notsuperseteql": 0x2289, "notsupersetordbleql": 0x2AC6,
	"notsupersetoreql": 0x228B, "nottriangeqlleft": 0x22EC,
	"nottriangeqlright": 0x22ED, "nottriangleleft": 0x22EA,
	"nottriangleright": 0x22EB, "notturnstile": 0x22AC, "nu": 0x03BD,
	"o": 'o', "omega": 0x03C9, "oneoldstyle": '1', "openbullet": 0x25E6,
	"orunderscore": 0x22BB, "owner": 0x220B, "p": 'p', "paragraph": 0x00B6,
	"parallelshort": 0x2225, "parenleftBig": '(', "parenleftBigg": '(',
	"parenleftbig": '(', "parenleftbigg": '(', "parenrightBig": ')',
	"parenrightBigg": ')', "parenrightbig": ')', "parenrightbigg": ')',
	"partialdiff": 0x2202, "period": '.', "periodcentered": 0x00B7,
	"perpcorrespond": 0x2A5E, "perpendicular": 0x22A5, "phi": 0x03C6,
	"phi1": 0x03D5, "pi": 0x03C0, "pi1": 0x03D6, "planckover2pi": 0x210F,
	"planckover2pi1": 0x210F, "plusminus": 0x00B1, "precedenotdbleqv": 0x2AB9,
	"precedenotslnteql": 0x2AB5, "precedeornoteqvlnt": 0x22E8,
	"precedes": 0x227A, "precedesequal": 0x2AAF, "precedesorcurly": 0x227C,
	"precedesorequal": 0x227E, "prime": 0x2032, "primereverse": 0x2035,
	"productdisplay": 0x220F, "producttext": 0x220F, "propersubset": 0x2282,
	"propersuperset": 0x2283, "proportional": 0x221D, "psi": 0x03C8, "q": 'q',
	"r": 'r', "radical": 0x221A, "radicalBig": 0x221A, "radicalBigg": 0x221A,
	"radicalbig": 0x221A, "radicalbigg": 0x221A, "radicalbt": 0x23B7,
	"radicaltp": 0x231C, "radicalvertex": 0x20D3, "reflexsubset": 0x2286,
	"reflexsuperset": 0x2287, "revasymptequal": 0x22CD, "revsimilar": 0x223D,
	"rho": 0x03C1, "rho1": 0x03F1, "rightanglene": 0x231D,
	"rightanglenw": 0x231C, "rightanglese": 0x231F, "rightanglesw": 0x231E,
	"ringinequal": 0x2256, "s": 's', "satisfies": 0x22A8, "section": 0x00A7,
	"sevenoldstyle": '7', "sharp": 0x266F, "shiftleft": 0x21B0,
	"shiftright": 0x21B1, "sigma": 0x03C3, "sigma1": 0x03C2,
	"similar": 0x223C, "similarequal": 0x2243, "sixoldstyle": '6',
	"slash": '/', "slashBig": '/', "slashBigg": '/', "slashbig": '/',
	"slashbigg": '/', "slurabove": 0x2322, "slurbelow": 0x2323,
	"smile": 0x2323, "space": ' ', "spade": 0x2660, "sphericalangle": 0x2222,
	"square": 0x25A1, "squaredot": 0x22A1, "squareimage": 0x228F,
	"squareminus": 0x229F, "squaremultiply": 0x22A0, "squareoriginal": 0x2290,
	"squareplus": 0x229E, "squaresmallsolid": 0x25AA, "squaresolid": 0x25A0,
	"squiggleleftright": 0x21AD, "squiggleright": 0x21DD, "star": 0x22C6,
	"subsetdbl": 0x22D0, "subsetdblequal": 0x2AC5, "subsetnoteql": 0x228A,
	"subsetornotdbleql": 0x2ACB, "subsetornoteql": 0x228A,
	"subsetsqequal": 0x2291, "summationdisplay": 0x2211,
	"summationtext": 0x2211, "supersetdbl": 0x22D1,
	"supersetdblequal": 0x2AC6, "supersetnoteql": 0x228B,
	"supersetornotdbleql": 0x2ACC, "supersetornoteql": 0x228B,
	"supersetsqequal": 0x2292, "t": 't', "tau": 0x03C4, "therefore": 0x2234,
	"theta": 0x03B8, "theta1": 0x03D1, "threeoldstyle": '3', "tie": 0x2040,
	"tildewide": 0x02DC, "tildewider": 0x02DC, "tildewidest": 0x02DC,
	"triangle": 0x25B3, "triangledownsld": 0x25BC, "triangleinv": 0x25BD,
	"triangleleft": 0x25C1, "triangleleftequal": 0x22B4,
	"triangleleftsld": 0x25C0, "triangleright": 0x25B7,
	"trianglerightequal": 0x22B5, "trianglerightsld": 0x25B6,
	"trianglesolid": 0x25B2, "turnstileleft": 0x22A2,
	"turnstileright": 0x22A3, "twooldstyle": '2', "u": 'u', "union": 0x222A,
	"uniondbl": 0x22D3, "uniondisplay": 0x22C3, "unionmulti": 0x228E,
	"unionmultidisplay": 0x2A04, "unionmultitext": 0x2A04, "unionsq": 0x2294,
	"unionsqdisplay": 0x2A06, "unionsqtext": 0x2A06, "uniontext": 0x22C3,
	"universal": 0x2200, "uprise": 0x22CF, "upsilon": 0x03C5,
	"upslope": 0x29F8, "v": 'v', "vector": 0x20D7, "vextenddouble": 0x20E6,
	"vextendsingle": 0x20D3, "w": 'w', "weierstrass": 0x2118,
	"wreathproduct": 0x2240, "x": 'x', "xi": 0x03BE, "y": 'y', "z": 'z',
	"zerooldstyle": '0', "zeta": 0x03B6,
}

// omlNames is the built-in encoding of OML, TeX math italic, as used by CMMI and CMMIB.
//
// Transcribed from cmmi10.afm. Sizes within a family share an encoding, so
// one table serves every design size.
var omlNames = [256]string{
	0: "Gamma", 1: "Delta", 2: "Theta", 3: "Lambda", 4: "Xi", 5: "Pi",
	6: "Sigma", 7: "Upsilon", 8: "Phi", 9: "Psi", 10: "Omega", 11: "alpha",
	12: "beta", 13: "gamma", 14: "delta", 15: "epsilon1", 16: "zeta",
	17: "eta", 18: "theta", 19: "iota", 20: "kappa", 21: "lambda", 22: "mu",
	23: "nu", 24: "xi", 25: "pi", 26: "rho", 27: "sigma", 28: "tau",
	29: "upsilon", 30: "phi", 31: "chi", 32: "psi", 33: "omega",
	34: "epsilon", 35: "theta1", 36: "pi1", 37: "rho1", 38: "sigma1",
	39: "phi1", 40: "arrowlefttophalf", 41: "arrowleftbothalf",
	42: "arrowrighttophalf", 43: "arrowrightbothalf", 44: "arrowhookleft",
	45: "arrowhookright", 46: "triangleright", 47: "triangleleft",
	48: "zerooldstyle", 49: "oneoldstyle", 50: "twooldstyle",
	51: "threeoldstyle", 52: "fouroldstyle", 53: "fiveoldstyle",
	54: "sixoldstyle", 55: "sevenoldstyle", 56: "eightoldstyle",
	57: "nineoldstyle", 58: "period", 59: "comma", 60: "less", 61: "slash",
	62: "greater", 63: "star", 64: "partialdiff", 65: "A", 66: "B", 67: "C",
	68: "D", 69: "E", 70: "F", 71: "G", 72: "H", 73: "I", 74: "J", 75: "K",
	76: "L", 77: "M", 78: "N", 79: "O", 80: "P", 81: "Q", 82: "R", 83: "S",
	84: "T", 85: "U", 86: "V", 87: "W", 88: "X", 89: "Y", 90: "Z", 91: "flat",
	92: "natural", 93: "sharp", 94: "slurbelow", 95: "slurabove",
	96: "lscript", 97: "a", 98: "b", 99: "c", 100: "d", 101: "e", 102: "f",
	103: "g", 104: "h", 105: "i", 106: "j", 107: "k", 108: "l", 109: "m",
	110: "n", 111: "o", 112: "p", 113: "q", 114: "r", 115: "s", 116: "t",
	117: "u", 118: "v", 119: "w", 120: "x", 121: "y", 122: "z",
	123: "dotlessi", 124: "dotlessj", 125: "weierstrass", 126: "vector",
	127: "tie", 128: "psi", 160: "space", 161: "Gamma", 162: "Delta",
	163: "Theta", 164: "Lambda", 165: "Xi", 166: "Pi", 167: "Sigma",
	168: "Upsilon", 169: "Phi", 170: "Psi", 173: "Omega", 174: "alpha",
	175: "beta", 176: "gamma", 177: "delta", 178: "epsilon1", 179: "zeta",
	180: "eta", 181: "theta", 182: "iota", 183: "kappa", 184: "lambda",
	185: "mu", 186: "nu", 187: "xi", 188: "pi", 189: "rho", 190: "sigma",
	191: "tau", 192: "upsilon", 193: "phi", 194: "chi", 195: "psi",
	196: "tie",
}

// omsNames is the built-in encoding of OMS, TeX math symbols, as used by CMSY and CMBSY.
//
// Transcribed from cmsy10.afm. Sizes within a family share an encoding, so
// one table serves every design size.
var omsNames = [256]string{
	0: "minus", 1: "periodcentered", 2: "multiply", 3: "asteriskmath",
	4: "divide", 5: "diamondmath", 6: "plusminus", 7: "minusplus",
	8: "circleplus", 9: "circleminus", 10: "circlemultiply",
	11: "circledivide", 12: "circledot", 13: "circlecopyrt", 14: "openbullet",
	15: "bullet", 16: "equivasymptotic", 17: "equivalence",
	18: "reflexsubset", 19: "reflexsuperset", 20: "lessequal",
	21: "greaterequal", 22: "precedesequal", 23: "followsequal",
	24: "similar", 25: "approxequal", 26: "propersubset",
	27: "propersuperset", 28: "lessmuch", 29: "greatermuch", 30: "precedes",
	31: "follows", 32: "arrowleft", 33: "arrowright", 34: "arrowup",
	35: "arrowdown", 36: "arrowboth", 37: "arrownortheast",
	38: "arrowsoutheast", 39: "similarequal", 40: "arrowdblleft",
	41: "arrowdblright", 42: "arrowdblup", 43: "arrowdbldown",
	44: "arrowdblboth", 45: "arrownorthwest", 46: "arrowsouthwest",
	47: "proportional", 48: "prime", 49: "infinity", 50: "element",
	51: "owner", 52: "triangle", 53: "triangleinv", 54: "negationslash",
	55: "mapsto", 56: "universal", 57: "existential", 58: "logicalnot",
	59: "emptyset", 60: "Rfractur", 61: "Ifractur", 62: "latticetop",
	63: "perpendicular", 64: "aleph", 65: "A", 66: "B", 67: "C", 68: "D",
	69: "E", 70: "F", 71: "G", 72: "H", 73: "I", 74: "J", 75: "K", 76: "L",
	77: "M", 78: "N", 79: "O", 80: "P", 81: "Q", 82: "R", 83: "S", 84: "T",
	85: "U", 86: "V", 87: "W", 88: "X", 89: "Y", 90: "Z", 91: "union",
	92: "intersection", 93: "unionmulti", 94: "logicaland", 95: "logicalor",
	96: "turnstileleft", 97: "turnstileright", 98: "floorleft",
	99: "floorright", 100: "ceilingleft", 101: "ceilingright",
	102: "braceleft", 103: "braceright", 104: "angbracketleft",
	105: "angbracketright", 106: "bar", 107: "bardbl", 108: "arrowbothv",
	109: "arrowdblbothv", 110: "backslash", 111: "wreathproduct",
	112: "radical", 113: "coproduct", 114: "nabla", 115: "integral",
	116: "unionsq", 117: "intersectionsq", 118: "subsetsqequal",
	119: "supersetsqequal", 120: "section", 121: "dagger", 122: "daggerdbl",
	123: "paragraph", 124: "club", 125: "diamond", 126: "heart", 127: "spade",
	128: "arrowleft", 160: "space", 161: "minus", 162: "periodcentered",
	163: "multiply", 164: "asteriskmath", 165: "divide", 166: "diamondmath",
	167: "plusminus", 168: "minusplus", 169: "circleplus", 170: "circleminus",
	173: "circlemultiply", 174: "circledivide", 175: "circledot",
	176: "circlecopyrt", 177: "openbullet", 178: "bullet",
	179: "equivasymptotic", 180: "equivalence", 181: "reflexsubset",
	182: "reflexsuperset", 183: "lessequal", 184: "greaterequal",
	185: "precedesequal", 186: "followsequal", 187: "similar",
	188: "approxequal", 189: "propersubset", 190: "propersuperset",
	191: "lessmuch", 192: "greatermuch", 193: "precedes", 194: "follows",
	195: "arrowleft", 196: "spade",
}

// omxNames is the built-in encoding of OMX, TeX math extensions, as used by CMEX.
//
// Transcribed from cmex10.afm. Sizes within a family share an encoding, so
// one table serves every design size.
var omxNames = [256]string{
	0: "parenleftbig", 1: "parenrightbig", 2: "bracketleftbig",
	3: "bracketrightbig", 4: "floorleftbig", 5: "floorrightbig",
	6: "ceilingleftbig", 7: "ceilingrightbig", 8: "braceleftbig",
	9: "bracerightbig", 10: "angbracketleftbig", 11: "angbracketrightbig",
	12: "vextendsingle", 13: "vextenddouble", 14: "slashbig",
	15: "backslashbig", 16: "parenleftBig", 17: "parenrightBig",
	18: "parenleftbigg", 19: "parenrightbigg", 20: "bracketleftbigg",
	21: "bracketrightbigg", 22: "floorleftbigg", 23: "floorrightbigg",
	24: "ceilingleftbigg", 25: "ceilingrightbigg", 26: "braceleftbigg",
	27: "bracerightbigg", 28: "angbracketleftbigg", 29: "angbracketrightbigg",
	30: "slashbigg", 31: "backslashbigg", 32: "parenleftBigg",
	33: "parenrightBigg", 34: "bracketleftBigg", 35: "bracketrightBigg",
	36: "floorleftBigg", 37: "floorrightBigg", 38: "ceilingleftBigg",
	39: "ceilingrightBigg", 40: "braceleftBigg", 41: "bracerightBigg",
	42: "angbracketleftBigg", 43: "angbracketrightBigg", 44: "slashBigg",
	45: "backslashBigg", 46: "slashBig", 47: "backslashBig",
	48: "parenlefttp", 49: "parenrighttp", 50: "bracketlefttp",
	51: "bracketrighttp", 52: "bracketleftbt", 53: "bracketrightbt",
	54: "bracketleftex", 55: "bracketrightex", 56: "bracelefttp",
	57: "bracerighttp", 58: "braceleftbt", 59: "bracerightbt",
	60: "braceleftmid", 61: "bracerightmid", 62: "braceex", 63: "arrowvertex",
	64: "parenleftbt", 65: "parenrightbt", 66: "parenleftex",
	67: "parenrightex", 68: "angbracketleftBig", 69: "angbracketrightBig",
	70: "unionsqtext", 71: "unionsqdisplay", 72: "contintegraltext",
	73: "contintegraldisplay", 74: "circledottext", 75: "circledotdisplay",
	76: "circleplustext", 77: "circleplusdisplay", 78: "circlemultiplytext",
	79: "circlemultiplydisplay", 80: "summationtext", 81: "producttext",
	82: "integraltext", 83: "uniontext", 84: "intersectiontext",
	85: "unionmultitext", 86: "logicalandtext", 87: "logicalortext",
	88: "summationdisplay", 89: "productdisplay", 90: "integraldisplay",
	91: "uniondisplay", 92: "intersectiondisplay", 93: "unionmultidisplay",
	94: "logicalanddisplay", 95: "logicalordisplay", 96: "coproducttext",
	97: "coproductdisplay", 98: "hatwide", 99: "hatwider", 100: "hatwidest",
	101: "tildewide", 102: "tildewider", 103: "tildewidest",
	104: "bracketleftBig", 105: "bracketrightBig", 106: "floorleftBig",
	107: "floorrightBig", 108: "ceilingleftBig", 109: "ceilingrightBig",
	110: "braceleftBig", 111: "bracerightBig", 112: "radicalbig",
	113: "radicalBig", 114: "radicalbigg", 115: "radicalBigg",
	116: "radicalbt", 117: "radicalvertex", 118: "radicaltp",
	119: "arrowvertexdbl", 120: "arrowtp", 121: "arrowbt",
	122: "bracehtipdownleft", 123: "bracehtipdownright",
	124: "bracehtipupleft", 125: "bracehtipupright", 126: "arrowdbltp",
	127: "arrowdblbt", 128: "parenleftBigg", 159: "radical", 160: "space",
	161: "parenleftbig", 162: "parenrightbig", 163: "bracketleftbig",
	164: "bracketrightbig", 165: "floorleftbig", 166: "floorrightbig",
	167: "ceilingleftbig", 168: "ceilingrightbig", 169: "braceleftbig",
	170: "bracerightbig", 173: "angbracketleftbig", 174: "angbracketrightbig",
	175: "vextendsingle", 176: "vextenddouble", 177: "slashbig",
	178: "backslashbig", 179: "parenleftBig", 180: "parenrightBig",
	181: "parenleftbigg", 182: "parenrightbigg", 183: "bracketleftbigg",
	184: "bracketrightbigg", 185: "floorleftbigg", 186: "floorrightbigg",
	187: "ceilingleftbigg", 188: "ceilingrightbigg", 189: "braceleftbigg",
	190: "bracerightbigg", 191: "angbracketleftbigg",
	192: "angbracketrightbigg", 193: "slashbigg", 194: "backslashbigg",
	195: "parenleftBigg", 196: "arrowdblbt", 208: "Gamma", 209: "Delta",
	210: "Theta", 211: "Lambda", 212: "Xi", 213: "Pi", 214: "Sigma",
	215: "Upsilon", 216: "Phi", 217: "Psi", 218: "Omega",
}

// amsaNames is the built-in encoding of the AMS symbol set A, as used by MSAM.
//
// Transcribed from msam10.afm. Sizes within a family share an encoding, so
// one table serves every design size.
var amsaNames = [256]string{
	0: "squaredot", 1: "squareplus", 2: "squaremultiply", 3: "square",
	4: "squaresolid", 5: "squaresmallsolid", 6: "diamond", 7: "diamondsolid",
	8: "clockwise", 9: "anticlockwise", 10: "harpoonleftright",
	11: "harpoonrightleft", 12: "squareminus", 13: "forces", 14: "forcesbar",
	15: "satisfies", 16: "dblarrowheadright", 17: "dblarrowheadleft",
	18: "dblarrowleft", 19: "dblarrowright", 20: "dblarrowup",
	21: "dblarrowdwn", 22: "harpoonupright", 23: "harpoondownright",
	24: "harpoonupleft", 25: "harpoondownleft", 26: "arrowtailright",
	27: "arrowtailleft", 28: "arrowparrleftright", 29: "arrowparrrightleft",
	30: "shiftleft", 31: "shiftright", 32: "squiggleright",
	33: "squiggleleftright", 34: "curlyleft", 35: "curlyright",
	36: "circleequal", 37: "followsorequal", 38: "greaterorsimilar",
	39: "greaterorapproxeql", 40: "multimap", 41: "therefore", 42: "because",
	43: "equalsdots", 44: "defines", 45: "precedesorequal",
	46: "lessorsimilar", 47: "lessorapproxeql", 48: "equalorless",
	49: "equalorgreater", 50: "equalorprecedes", 51: "equalorfollows",
	52: "precedesorcurly", 53: "lessdblequal", 54: "lessorequalslant",
	55: "lessorgreater", 56: "primereverse", 57: "axisshort",
	58: "equaldotrightleft", 59: "equaldotleftright", 60: "followsorcurly",
	61: "greaterdblequal", 62: "greaterorequalslant", 63: "greaterorless",
	64: "squareimage", 65: "squareoriginal", 66: "triangleright",
	67: "triangleleft", 68: "trianglerightequal", 69: "triangleleftequal",
	70: "star", 71: "between", 72: "triangledownsld", 73: "trianglerightsld",
	74: "triangleleftsld", 75: "arrowaxisright", 76: "arrowaxisleft",
	77: "triangle", 78: "trianglesolid", 79: "triangleinv", 80: "ringinequal",
	81: "lessequalgreater", 82: "greaterlessequal", 83: "lessdbleqlgreater",
	84: "greaterdbleqlless", 85: "Yen", 86: "arrowtripleright",
	87: "arrowtripleleft", 88: "check", 89: "orunderscore", 90: "nand",
	91: "perpcorrespond", 92: "angle", 93: "measuredangle",
	94: "sphericalangle", 95: "proportional", 96: "smile", 97: "frown",
	98: "subsetdbl", 99: "supersetdbl", 100: "uniondbl",
	101: "intersectiondbl", 102: "uprise", 103: "downfall",
	104: "multiopenleft", 105: "multiopenright", 106: "subsetdblequal",
	107: "supersetdblequal", 108: "difference", 109: "geomequivalent",
	110: "muchless", 111: "muchgreater", 112: "rightanglenw",
	113: "rightanglene", 114: "circleR", 115: "circleS", 116: "fork",
	117: "dotplus", 118: "revsimilar", 119: "revasymptequal",
	120: "rightanglesw", 121: "rightanglese", 122: "maltesecross",
	123: "complement", 124: "intercal", 125: "circlering",
	126: "circleasterisk", 127: "circleminus", 128: "squiggleright",
	160: "space", 161: "squaredot", 162: "squareplus", 163: "squaremultiply",
	164: "square", 165: "squaresolid", 166: "squaresmallsolid",
	167: "diamond", 168: "diamondsolid", 169: "clockwise",
	170: "anticlockwise", 173: "harpoonleftright", 174: "harpoonrightleft",
	175: "squareminus", 176: "forces", 177: "forcesbar", 178: "satisfies",
	179: "dblarrowheadright", 180: "dblarrowheadleft", 181: "dblarrowleft",
	182: "dblarrowright", 183: "dblarrowup", 184: "dblarrowdwn",
	185: "harpoonupright", 186: "harpoondownright", 187: "harpoonupleft",
	188: "harpoondownleft", 189: "arrowtailright", 190: "arrowtailleft",
	191: "arrowparrleftright", 192: "arrowparrrightleft", 193: "shiftleft",
	194: "shiftright", 195: "squiggleright", 196: "circleminus",
}

// amsbNames is the built-in encoding of the AMS symbol set B, as used by MSBM.
//
// Transcribed from msbm10.afm. Sizes within a family share an encoding, so
// one table serves every design size.
var amsbNames = [256]string{
	0: "lessornotequal", 1: "greaterornotequal", 2: "notlessequal",
	3: "notgreaterequal", 4: "notless", 5: "notgreater", 6: "notprecedes",
	7: "notfollows", 8: "lessornotdbleql", 9: "greaterornotdbleql",
	10: "notlessorslnteql", 11: "notgreaterorslnteql", 12: "lessnotequal",
	13: "greaternotequal", 14: "notprecedesoreql", 15: "notfollowsoreql",
	16: "precedeornoteqvlnt", 17: "followornoteqvlnt", 18: "lessornotsimilar",
	19: "greaterornotsimilar", 20: "notlessdblequal",
	21: "notgreaterdblequal", 22: "precedenotslnteql", 23: "follownotslnteql",
	24: "precedenotdbleqv", 25: "follownotdbleqv", 26: "lessnotdblequal",
	27: "greaternotdblequal", 28: "notsimilar", 29: "notapproxequal",
	30: "upslope", 31: "downslope", 32: "notsubsetoreql",
	33: "notsupersetoreql", 34: "notsubsetordbleql",
	35: "notsupersetordbleql", 36: "subsetornotdbleql",
	37: "supersetornotdbleql", 38: "subsetornoteql", 39: "supersetornoteql",
	40: "subsetnoteql", 41: "supersetnoteql", 42: "notsubseteql",
	43: "notsuperseteql", 44: "notparallel", 45: "notbar", 46: "notshortbar",
	47: "notshortparallel", 48: "notturnstile", 49: "notforces",
	50: "notsatisfies", 51: "notforcesextra", 52: "nottriangeqlright",
	53: "nottriangeqlleft", 54: "nottriangleleft", 55: "nottriangleright",
	56: "notarrowleft", 57: "notarrowright", 58: "notdblarrowleft",
	59: "notdblarrowright", 60: "notdblarrowboth", 61: "notarrowboth",
	62: "dividemultiply", 63: "emptyset", 64: "notexistential", 65: "A",
	66: "B", 67: "C", 68: "D", 69: "E", 70: "F", 71: "G", 72: "H", 73: "I",
	74: "J", 75: "K", 76: "L", 77: "M", 78: "N", 79: "O", 80: "P", 81: "Q",
	82: "R", 83: "S", 84: "T", 85: "U", 86: "V", 87: "W", 88: "X", 89: "Y",
	90: "Z", 91: "hatwide", 92: "hatwider", 93: "tildewide", 94: "tildewider",
	96: "Finv", 97: "Gmir", 102: "Omegainv", 103: "eth",
	104: "equalorsimilar", 105: "beth", 106: "gimel", 107: "daleth",
	108: "lessdot", 109: "greaterdot", 110: "multicloseleft",
	111: "multicloseright", 112: "barshort", 113: "parallelshort",
	114: "integerdivide", 115: "similar", 116: "approxequal",
	117: "approxorequal", 118: "followsorequal", 119: "precedesorequal",
	120: "archleftdown", 121: "archrightdown", 122: "Digamma", 123: "kappa",
	124: "k", 125: "planckover2pi", 126: "planckover2pi1", 127: "epsiloninv",
	128: "notsubsetoreql", 160: "space", 161: "lessornotequal",
	162: "greaterornotequal", 163: "notlessequal", 164: "notgreaterequal",
	165: "notless", 166: "notgreater", 167: "notprecedes", 168: "notfollows",
	169: "lessornotdbleql", 170: "greaterornotdbleql",
	173: "notlessorslnteql", 174: "notgreaterorslnteql", 175: "lessnotequal",
	176: "greaternotequal", 177: "notprecedesoreql", 178: "notfollowsoreql",
	179: "precedeornoteqvlnt", 180: "followornoteqvlnt",
	181: "lessornotsimilar", 182: "greaterornotsimilar",
	183: "notlessdblequal", 184: "notgreaterdblequal",
	185: "precedenotslnteql", 186: "follownotslnteql",
	187: "precedenotdbleqv", 188: "follownotdbleqv", 189: "lessnotdblequal",
	190: "greaternotdblequal", 191: "notsimilar", 192: "notapproxequal",
	193: "upslope", 194: "downslope", 195: "notsubsetoreql",
	196: "epsiloninv",
}

// The resolved code->rune tables. A name the map does not cover leaves its
// code at 0, which reads as "undefined" exactly like any other encoding
// table, so the interpreter reports a decode failure rather than inventing
// a character.
var (
	OMLEncoding  = texEncoding(&omlNames)
	OMSEncoding  = texEncoding(&omsNames)
	OMXEncoding  = texEncoding(&omxNames)
	AMSAEncoding = texEncoding(&amsaNames)
	AMSBEncoding = texEncoding(&amsbNames)
)

// texEncoding resolves a table of glyph names to runes.
func texEncoding(names *[256]string) [256]rune {
	var e [256]rune
	for c, n := range names {
		if n == "" {
			continue
		}
		if r, ok := texMathGlyphs[n]; ok {
			e[c] = r
			continue
		}
		// A few codes carry ordinary text names -- "A", "period" -- which
		// the Adobe list already covers.
		if r, ok := GlyphNameToRune(n); ok {
			e[c] = r
		}
	}
	return e
}

// texMathEncodings pairs a family prefix with its built-in encoding.
//
// Only the families whose encoding is known appear. texMathPrefixes is
// deliberately wider: it also names Euler, RSFS, wasy, stmaryrd and the
// rest, which suppress emphasis under Font.Math but whose layouts are not
// transcribed here. Reading one of those with the wrong table would produce
// confident nonsense, which is worse than the replacement character it
// produces today.
var texMathEncodings = []struct {
	prefix string
	table  *[256]rune
}{
	// CMMIB before CMMI: the bold companion shares the prefix.
	{"CMMIB", &OMLEncoding},
	{"CMMI", &OMLEncoding},
	{"CMBSY", &OMSEncoding},
	{"CMSY", &OMSEncoding},
	{"CMEX", &OMXEncoding},
	{"MSAM", &AMSAEncoding},
	{"MSBM", &AMSBEncoding},
}

// texMathEncoding returns the built-in encoding for a TeX math base font
// name, when decant knows it.
func texMathEncoding(baseFont string) (*[256]rune, bool) {
	n := strings.ToUpper(stripSubsetPrefix(baseFont))
	if i := strings.IndexAny(n, "-,"); i > 0 {
		n = n[:i]
	}
	for _, e := range texMathEncodings {
		if strings.HasPrefix(n, e.prefix) {
			return e.table, true
		}
	}
	return nil, false
}
