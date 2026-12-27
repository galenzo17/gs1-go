// Copyright (c) 2022-2025 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// Result is the outcome of a linter: OK, or the error code with the
// position and length of the offending data, as the reference reports them
// through err_pos and err_len.
type Result struct {
	Code Code
	Pos  int
	Len  int
}

// Func lints the data of one AI component.
type Func func(data string) Result

// ByName maps the linter names of the Syntax Dictionary to their
// translations.
var ByName = map[string]Func{
	"couponcode":     CouponCode,
	"couponposoffer": CouponPosOffer,
	"cset39":         CSet39,
	"cset64":         CSet64,
	"cset82":         CSet82,
	"csetnumeric":    CSetNumeric,
	"csum":           CSum,
	"csumalpha":      CSumAlpha,
	"gcppos1":        GCPPos1,
	"gcppos2":        GCPPos2,
	"hasnondigit":    HasNonDigit,
	"hh":             HH,
	"hhmi":           HHMI,
	"hyphen":         Hyphen,
	"iban":           IBAN,
	"importeridx":    ImporterIdx,
	"iso3166":        ISO3166,
	"iso3166999":     ISO3166999,
	"iso3166alpha2":  ISO3166Alpha2,
	"iso4217":        ISO4217,
	"iso5218":        ISO5218,
	"latitude":       Latitude,
	"longitude":      Longitude,
	"mediatype":      MediaType,
	"mi":             MI,
	"nonzero":        NonZero,
	"nozeroprefix":   NoZeroPrefix,
	"packagetype":    PackageType,
	"pcenc":          PCEnc,
	"pieceoftotal":   PieceOfTotal,
	"posinseqslash":  PosInSeqSlash,
	"ss":             SS,
	"winding":        Winding,
	"yesno":          YesNo,
	"yymmd0":         YYMMD0,
	"yymmdd":         YYMMDD,
	"yyyymmd0":       YYYYMMD0,
	"yyyymmdd":       YYYYMMDD,
	"zero":           Zero,
}

func pass() Result { return Result{} }

func fail(code Code, pos, length int) Result {
	return Result{Code: code, Pos: pos, Len: length}
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isHexDigit(c byte) bool {
	return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// twoDigits returns the value of the two digits at the start of s.
func twoDigits(s string) int { return int(s[0]-'0')*10 + int(s[1]-'0') }

// firstNonDigit returns the position of the first byte of s that is not a
// digit, or -1.
func firstNonDigit(s string) int {
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return i
		}
	}
	return -1
}

// tooShortOrLong returns short when n is below want and long otherwise.
func tooShortOrLong(n, want int, short, long Code) Code {
	if n < want {
		return short
	}
	return long
}

// bitSet64 reports whether bit n of field is set, numbering the bits from
// the most significant bit of the first word, as the reference
// GS1_LINTER_BITFIELD_LOOKUP does. Bits beyond the field are clear.
func bitSet64(field []uint64, n int) bool {
	return n >= 0 && n/64 < len(field) && field[n/64]&(1<<63>>(n%64)) != 0
}

// bitSet8 is bitSet64 for a field of bytes.
func bitSet8(field []uint8, n int) bool {
	return n >= 0 && n/8 < len(field) && field[n/8]&(1<<7>>(n%8)) != 0
}

// binarySearch reports whether needle is in the sorted haystack, searching
// as the reference GS1_LINTER_BINARY_SEARCH does.
func binarySearch(haystack []string, needle string) bool {
	s, e := 0, len(haystack)
	for s < e {
		m := s + (e-s)/2
		switch {
		case needle == haystack[m]:
			return true
		case needle < haystack[m]:
			e = m
		default:
			s = m + 1
		}
	}
	return false
}
