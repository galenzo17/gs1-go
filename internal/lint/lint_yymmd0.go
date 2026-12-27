// Translated from lint_yymmd0.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// currentYear is the CURRENT_YEAR of the reference, which places a
// two-digit year in a century for the leap year check: YY from 72 is in the
// 1900s and below it in the 2000s.
const currentYear = 21

// YYMMD0 checks that data is a date in YYMMDD format, where a day of 00 is
// allowed.
func YYMMD0(data string) Result {
	if len(data) != 6 {
		return fail(tooShortOrLong(len(data), 6, DateTooShort, DateTooLong), 0, len(data))
	}
	if pos := firstNonDigit(data); pos >= 0 {
		return fail(NonDigitCharacter, pos, 1)
	}
	century := "21"
	switch yy := twoDigits(data); {
	case yy-currentYear >= 51:
		century = "19"
	case yy-currentYear > -50:
		century = "20"
	}
	r := YYYYMMD0(century + data)
	if r.Code != OK {
		r.Pos -= 2
	}
	return r
}
