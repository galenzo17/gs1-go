// Translated from lint_csetnumeric.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// CSetNumeric checks that data contains only digits.
func CSetNumeric(data string) Result {
	if pos := firstNonDigit(data); pos >= 0 {
		return fail(NonDigitCharacter, pos, 1)
	}
	return pass()
}
