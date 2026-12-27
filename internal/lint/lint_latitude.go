// Translated from lint_latitude.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// Latitude checks that data is a ten-digit latitude, at most 1800000000.
func Latitude(data string) Result {
	return boundedTenDigits(data, 1800000000, LatitudeInvalidLength, InvalidLatitude)
}

// boundedTenDigits checks that data is ten digits with a value of at most
// limit, the shared shape of the latitude and longitude linters.
func boundedTenDigits(data string, limit uint64, badLength, outOfRange Code) Result {
	if len(data) != 10 {
		return fail(badLength, 0, len(data))
	}
	var value uint64
	for i := 0; i < 10; i++ {
		if !isDigit(data[i]) {
			return fail(NonDigitCharacter, i, 1)
		}
		value = value*10 + uint64(data[i]-'0')
	}
	if value > limit {
		return fail(outOfRange, 0, 10)
	}
	return pass()
}
