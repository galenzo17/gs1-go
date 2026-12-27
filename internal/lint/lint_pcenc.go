// Translated from lint_pcenc.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// PCEnc checks that every percent sign in data starts a "%hh" sequence of
// two hexadecimal digits.
func PCEnc(data string) Result {
	n := len(data)
	for pos := 0; pos < n; pos++ {
		if data[pos] != '%' {
			continue
		}
		if pos+2 >= n {
			return fail(InvalidPercentSequence, pos, n-pos)
		}
		if !isHexDigit(data[pos+1]) || !isHexDigit(data[pos+2]) {
			return fail(InvalidPercentSequence, pos, 3)
		}
		pos += 2
	}
	return pass()
}
