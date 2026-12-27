// Translated from lint_posinseqslash.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// PosInSeqSlash checks that data has the form "<pos>/<end>", two numbers
// without leading zeros, with pos not above end.
func PosInSeqSlash(data string) Result {
	n := len(data)
	slash := 0
	for slash < n && isDigit(data[slash]) {
		slash++
	}
	if slash == 0 || slash >= n || data[slash] != '/' {
		return fail(PositionInSequenceMalformed, 0, n)
	}
	pos, end := data[:slash], data[slash+1:]
	if len(end) == 0 || firstNonDigit(end) >= 0 {
		return fail(PositionInSequenceMalformed, 0, n)
	}
	if pos[0] == '0' {
		return fail(IllegalZeroPrefix, 0, slash)
	}
	if end[0] == '0' {
		return fail(IllegalZeroPrefix, slash+1, len(end))
	}
	// Without leading zeros, the longer number is the larger one.
	if len(pos) > len(end) || (len(pos) == len(end) && pos > end) {
		return fail(PositionExceedsEnd, 0, n)
	}
	return pass()
}
