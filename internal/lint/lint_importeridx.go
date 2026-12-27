// Translated from lint_importeridx.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// importerIdx has a bit set for each byte value that is a valid importer
// index, numbered from the most significant bit of the first word.
var importerIdx = []uint64{
	0x000000000004ffc0, 0x7fffffe17fffffe0, 0x0000000000000000, 0x0000000000000000,
}

// ImporterIdx checks that data is a single importer index character.
func ImporterIdx(data string) Result {
	if len(data) != 1 {
		return fail(ImporterIdxMustBeOneCharacter, 0, len(data))
	}
	if !bitSet64(importerIdx, int(data[0])) {
		return fail(InvalidImportIdxCharacter, 0, 1)
	}
	return pass()
}
