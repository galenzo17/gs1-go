// Translated from lint_mi.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// MI checks that data is a minute of the hour, 00 to 59.
func MI(data string) Result {
	return twoDigitValue(data, 59, MinuteTooShort, MinuteTooLong, IllegalMinute)
}
