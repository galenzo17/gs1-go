// Translated from lint_cset39.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// cset39 has a bit set for each byte value in GS1 AI encodable character
// set 39, numbered from the most significant bit of the first word.
var cset39 = []uint64{0x000000001005ffc0, 0x7fffffe000000000, 0x0000000000000000, 0x0000000000000000}

// CSet39 checks that data contains only characters of GS1 AI encodable
// character set 39.
func CSet39(data string) Result {
	for i := 0; i < len(data); i++ {
		if !bitSet64(cset39, int(data[i])) {
			return fail(InvalidCSET39Character, i, 1)
		}
	}
	return pass()
}
