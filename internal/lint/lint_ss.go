// Translated from lint_ss.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// SS checks that data is a second of the minute, 00 to 59.
func SS(data string) Result {
	return twoDigitValue(data, 59, SecondTooShort, SecondTooLong, IllegalSecond)
}
