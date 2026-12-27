// Translated from lint_zero.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// Zero checks that data is one or more zeros.
func Zero(data string) Result {
	if len(data) == 0 {
		return fail(NotZero, 0, 0)
	}
	for i := 0; i < len(data); i++ {
		if data[i] != '0' {
			return fail(NotZero, 0, len(data))
		}
	}
	return pass()
}
