// Translated from lint_cset82.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// cset82 has a bit set for each byte value in GS1 AI encodable character
// set 82, numbered from the most significant bit of the first word.
var cset82 = []uint64{0x0000000067ffffff, 0x7fffffe17fffffe0, 0x0000000000000000, 0x0000000000000000}

// CSet82 checks that data contains only characters of GS1 AI encodable
// character set 82.
func CSet82(data string) Result {
	for i := 0; i < len(data); i++ {
		if !bitSet64(cset82, int(data[i])) {
			return fail(InvalidCSET82Character, i, 1)
		}
	}
	return pass()
}
