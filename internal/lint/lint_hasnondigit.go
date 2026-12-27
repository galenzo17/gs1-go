// Translated from lint_hasnondigit.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// HasNonDigit checks that data contains at least one non-digit character.
func HasNonDigit(data string) Result {
	if firstNonDigit(data) >= 0 {
		return pass()
	}
	return fail(RequiresNonDigitCharacter, 0, len(data))
}
