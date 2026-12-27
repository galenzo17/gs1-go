// Translated from lint_iso4217.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// iso4217 has a bit set for each ISO 4217 numeric currency code, numbered
// from the most significant bit of the first word.
var iso4217 = []uint64{
	0x008800008808b808, 0x8880082080880808, 0x0880808800220008, 0x8010820202822000,
	0x0202000008000000, 0x8888088888888080, 0x088a88a262222002, 0x022200008800a080,
	0x88080c0008220200, 0x2022028880000020, 0x1202000000202002, 0xa200008000088888,
	0x0088880081002020, 0x2080002800002200, 0x0400000fe6adbfdf, 0xfdfdfce225000000,
}

// ISO4217 checks that data is an ISO 4217 three-digit currency code.
func ISO4217(data string) Result {
	if v, ok := threeDigits(data); ok && bitSet64(iso4217, v) {
		return pass()
	}
	return fail(NotISO4217, 0, len(data))
}
