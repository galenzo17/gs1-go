// Translated from lint_yyyymmd0.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// daysInMonth gives the last day of each month; February is decided by
// the year.
var daysInMonth = [12]int{31, 0, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

// YYYYMMD0 checks that data is a date in YYYYMMDD format, where a day of 00
// is allowed.
func YYYYMMD0(data string) Result {
	if len(data) != 8 {
		return fail(tooShortOrLong(len(data), 8, DateTooShort, DateTooLong), 0, len(data))
	}
	if pos := firstNonDigit(data); pos >= 0 {
		return fail(NonDigitCharacter, pos, 1)
	}
	year := twoDigits(data)*100 + twoDigits(data[2:])
	month, day := twoDigits(data[4:]), twoDigits(data[6:])
	if month < 1 || month > 12 {
		return fail(IllegalMonth, 4, 2)
	}
	last := daysInMonth[month-1]
	if month == 2 {
		last = 28
		if (year%4 == 0 && year%100 != 0) || year%400 == 0 {
			last = 29
		}
	}
	if day > last {
		return fail(IllegalDay, 6, 2)
	}
	return pass()
}
