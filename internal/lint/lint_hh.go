// Translated from lint_hh.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// HH checks that data is an hour of the day, 00 to 23.
func HH(data string) Result { return twoDigitValue(data, 23, HourTooShort, HourTooLong, IllegalHour) }

// twoDigitValue checks that data is two digits whose value is at most limit,
// the shared shape of the hh, mi and ss linters.
func twoDigitValue(data string, limit int, short, long, illegal Code) Result {
	if len(data) != 2 {
		return fail(tooShortOrLong(len(data), 2, short, long), 0, len(data))
	}
	if pos := firstNonDigit(data); pos >= 0 {
		return fail(NonDigitCharacter, pos, 1)
	}
	if twoDigits(data) > limit {
		return fail(illegal, 0, 2)
	}
	return pass()
}
