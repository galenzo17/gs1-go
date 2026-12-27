// Translated from lint_iso3166999.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// ISO3166999 checks that data is an ISO 3166-1 three-digit country code or
// "999".
func ISO3166999(data string) Result {
	if data == "999" {
		return pass()
	}
	if r := ISO3166(data); r.Code != OK {
		r.Code = NotISO3166Or999
		return r
	}
	return pass()
}
