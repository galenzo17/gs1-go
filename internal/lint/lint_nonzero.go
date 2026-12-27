// Translated from lint_nonzero.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// NonZero checks that data is numeric with a value other than zero.
func NonZero(data string) Result {
	if pos := firstNonDigit(data); pos >= 0 {
		return fail(NonDigitCharacter, pos, 1)
	}
	for i := 0; i < len(data); i++ {
		if data[i] != '0' {
			return pass()
		}
	}
	return fail(IllegalZeroValue, 0, len(data))
}
