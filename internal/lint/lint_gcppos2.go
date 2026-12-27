// Translated from lint_gcppos2.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2025 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// GCPPos2 is GCPPos1 for a GS1 Company Prefix that starts at the second
// character of data.
func GCPPos2(data string) Result {
	if len(data) < 2 {
		return fail(TooShortForGCP, 0, len(data))
	}
	if r := GCPPos1(data[1:]); r.Code != OK {
		r.Pos++
		return r
	}
	return pass()
}
