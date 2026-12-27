// Translated from lint_hhmi.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// HHMI checks that data is a time of day in HHMI format.
func HHMI(data string) Result {
	if len(data) != 4 {
		return fail(tooShortOrLong(len(data), 4, HourWithMinuteTooShort, HourWithMinuteTooLong), 0, len(data))
	}
	if r := HH(data[:2]); r.Code != OK {
		return r
	}
	if r := MI(data[2:]); r.Code != OK {
		r.Pos += 2
		return r
	}
	return pass()
}
