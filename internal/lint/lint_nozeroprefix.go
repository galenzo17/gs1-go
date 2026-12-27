// Translated from lint_nozeroprefix.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// NoZeroPrefix checks that data is numeric and does not start with zero.
func NoZeroPrefix(data string) Result {
	if len(data) > 0 && data[0] == '0' {
		return fail(IllegalZeroPrefix, 0, 1)
	}
	if pos := firstNonDigit(data); pos >= 0 {
		return fail(NonDigitCharacter, pos, 1)
	}
	return pass()
}
