// Translated from lint_yyyymmdd.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// YYYYMMDD checks that data is a date in YYYYMMDD format.
func YYYYMMDD(data string) Result {
	if r := YYYYMMD0(data); r.Code != OK {
		return r
	}
	if data[6:] == "00" {
		return fail(IllegalDay, 6, 2)
	}
	return pass()
}
