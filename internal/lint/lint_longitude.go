// Translated from lint_longitude.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// Longitude checks that data is a ten-digit longitude, at most 3600000000.
func Longitude(data string) Result {
	return boundedTenDigits(data, 3600000000, LongitudeInvalidLength, InvalidLongitude)
}
