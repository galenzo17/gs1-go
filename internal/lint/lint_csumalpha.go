// Translated from lint_csumalpha.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

import "strings"

// csumAlphaPrimes weight the characters before the check character pair,
// from the last of them backwards.
var csumAlphaPrimes = [...]int{
	2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37,
	41, 43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89,
	97, 101, 103, 107, 109, 113, 127, 131, 137, 139, 149, 151,
	157, 163, 167, 173, 179, 181, 191, 193, 197, 199, 211, 223,
	227, 229, 233, 239, 241, 251, 257, 263, 269, 271, 277, 281,
	283, 293, 307, 311, 313, 317, 331, 337, 347, 349, 353, 359,
	367, 373, 379, 383, 389, 397, 401, 409, 419, 421, 431, 433,
	439, 443, 449, 457, 461, 463, 467, 479, 487, 491, 499, 503,
	509,
}

// cset82Order lists character set 82 in order: the index of a character is
// its value for the check character pair.
const cset82Order = "!\"%&'()*+,-./0123456789:;<=>?ABCDEFGHIJKLMNOPQRSTUVWXYZ_abcdefghijklmnopqrstuvwxyz"

// cset32 lists the check characters by value.
const cset32 = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

// CSumAlpha checks the GS1 check character pair at the end of data.
func CSumAlpha(data string) Result {
	n := len(data)
	if n > len(csumAlphaPrimes)+2 {
		return fail(TooLongForCheckPairImplementation, 0, n)
	}
	if n < 2 {
		return fail(TooShortForCheckPair, 0, n)
	}
	// With no characters before the pair the sum is zero and the pair must
	// be "22", which the reference checks separately.
	sum := 0
	for i := 0; i < n-2; i++ {
		value := strings.IndexByte(cset82Order, data[i])
		if value < 0 {
			return fail(InvalidCSET82Character, i, 1)
		}
		sum += value * csumAlphaPrimes[n-3-i]
	}
	sum %= 1021
	if data[n-2] != cset32[sum>>5] || data[n-1] != cset32[sum&31] {
		return fail(IncorrectCheckPair, n-2, 2)
	}
	return pass()
}
