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
	"csetnumeric":   CSetNumeric,
	"hasnondigit":   HasNonDigit,
	"hh":            HH,
	"hhmi":          HHMI,
	"hyphen":        Hyphen,
	"iso5218":       ISO5218,
	"latitude":      Latitude,
	"longitude":     Longitude,
	"mi":            MI,
	"nonzero":       NonZero,
	"nozeroprefix":  NoZeroPrefix,
	"pcenc":         PCEnc,
	"pieceoftotal":  PieceOfTotal,
	"posinseqslash": PosInSeqSlash,
	"ss":            SS,
	"winding":       Winding,
	"yesno":         YesNo,
	"yymmd0":        YYMMD0,
	"yymmdd":        YYMMDD,
	"yyyymmd0":      YYYYMMD0,
	"yyyymmdd":      YYYYMMDD,
	"zero":          Zero,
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
