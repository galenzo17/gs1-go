// Translated from lint_mediatype.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2023-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// mediaTypes has a bit set for each AIDC media type code, numbered from
// the most significant bit of the first byte.
var mediaTypes = []uint8{
	0x7f, 0xe0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0xff, 0xff, 0xf0,
}

// MediaType checks that data is a two-digit AIDC media type.
func MediaType(data string) Result {
	if len(data) == 2 && firstNonDigit(data) < 0 && bitSet8(mediaTypes, twoDigits(data)) {
		return pass()
	}
	return fail(InvalidMediaType, 0, len(data))
}
