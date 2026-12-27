// Translated from lint_cset64.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2023-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// cset64 has a bit set for each byte value in the URL-safe base64
// alphabet, numbered from the most significant bit of the first word.
var cset64 = []uint64{0x000000000004ffc0, 0x7fffffe17fffffe0, 0x0000000000000000, 0x0000000000000000}

// CSet64 checks that data is URL-safe base64, with at most two "=" padding
// characters and only when the length is a multiple of three.
func CSet64(data string) Result {
	n := len(data)
	pads := 0
	for pads < n && data[n-pads-1] == '=' {
		pads++
	}
	length := n - pads
	if pads > 2 || (pads > 0 && n%3 != 0) {
		return fail(InvalidCSET64Padding, length, pads)
	}
	for i := 0; i < length; i++ {
		if !bitSet64(cset64, int(data[i])) {
			return fail(InvalidCSET64Character, i, 1)
		}
	}
	return pass()
}
