// Translated from lint_yymmdd.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// YYMMDD checks that data is a date in YYMMDD format.
func YYMMDD(data string) Result {
	if r := YYMMD0(data); r.Code != OK {
		return r
	}
	if data[4:] == "00" {
		return fail(IllegalDay, 4, 2)
	}
	return pass()
}
