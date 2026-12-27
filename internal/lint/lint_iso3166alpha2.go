// Translated from lint_iso3166alpha2.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// iso3166Alpha2 has a bit set for each ISO 3166-1 alpha-2 country code,
// at position (first letter)*26 + (second letter), numbered from the most
// significant bit of the first word.
var iso3166Alpha2 = []uint64{
	0x1e9afb77f7bdbb7b, 0xe4fc21a8012b0070, 0x003a900df9dfa800, 0xb160181ef00202c0,
	0x00b8d42f8281f2bf, 0x3fffeba4d2100080, 0x023cf1ca80000002, 0x008a8fbfe75cddf9,
	0x59820820eaa10200, 0x4002000000000800, 0x1020020080000000,
}

// ISO3166Alpha2 checks that data is an ISO 3166-1 two-letter country code.
func ISO3166Alpha2(data string) Result {
	if len(data) == 2 && isUpper(data[0]) && isUpper(data[1]) &&
		bitSet64(iso3166Alpha2, int(data[0]-'A')*26+int(data[1]-'A')) {
		return pass()
	}
	return fail(NotISO3166Alpha2, 0, len(data))
}

func isUpper(c byte) bool { return c >= 'A' && c <= 'Z' }
