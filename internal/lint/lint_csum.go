// Translated from lint_csum.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// CSum checks the GS1 mod-10 check digit at the end of data.
func CSum(data string) Result {
	n := len(data)
	if n == 0 {
		return fail(TooShortForCheckDigit, 0, 0)
	}
	weight := 1
	if n%2 == 0 {
		weight = 3
	}
	sum := 0
	for i := 0; i < n-1; i++ {
		if !isDigit(data[i]) {
			return fail(NonDigitCharacter, i, 1)
		}
		sum += weight * int(data[i]-'0')
		weight = 4 - weight
	}
	last := data[n-1]
	if !isDigit(last) {
		return fail(NonDigitCharacter, n-1, 1)
	}
	if byte((10-sum%10)%10)+'0' != last {
		return fail(IncorrectCheckDigit, n-1, 1)
	}
	return pass()
}
