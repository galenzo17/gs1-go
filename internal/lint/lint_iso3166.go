// Translated from lint_iso3166.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// iso3166 has a bit set for each ISO 3166-1 numeric country code, numbered
// from the most significant bit of the first word.
var iso3166 = []uint64{
	0x08a888898888b888, 0x8aa80a2888888888, 0x0888888a22232889, 0x88188a2221e322a2,
	0x2a2a180088888888, 0x888a888888888888, 0x888288a2622a22a2, 0x222222228808b888,
	0x8888970808222222, 0x2de102888888a222, 0x320a1b222222a203, 0xe20808c8088888a8,
	0x8888889a89002021, 0xe080222a00082102, 0x0000000000000000, 0x0000000000000000,
}

// ISO3166 checks that data is an ISO 3166-1 three-digit country code.
func ISO3166(data string) Result {
	if v, ok := threeDigits(data); ok && bitSet64(iso3166, v) {
		return pass()
	}
	return fail(NotISO3166, 0, len(data))
}

// threeDigits returns the value of data when it is exactly three digits.
func threeDigits(data string) (int, bool) {
	if len(data) != 3 || firstNonDigit(data) >= 0 {
		return 0, false
	}
	return int(data[0]-'0')*100 + twoDigits(data[1:]), true
}
