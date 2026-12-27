// Translated from lint_yesno.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// YesNo checks that data is "0" or "1".
func YesNo(data string) Result { return oneOf(data, "01", NotZeroOrOne) }

// oneOf checks that data is a single character from allowed, the shared
// shape of the yesno, winding and iso5218 linters.
func oneOf(data, allowed string, code Code) Result {
	if len(data) != 1 {
		return fail(code, 0, len(data))
	}
	for i := 0; i < len(allowed); i++ {
		if data[0] == allowed[i] {
			return pass()
		}
	}
	return fail(code, 0, 1)
}
