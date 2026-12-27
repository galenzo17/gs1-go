// Translated from lint_gcppos1.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2025 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// gcpMinLength is the reference GCP_MIN_LENGTH: the length of the shortest
// GS1 Company Prefix.
const gcpMinLength = 4

// GCPPos1 checks that data starts with at least the digits of the shortest
// GS1 Company Prefix. The reference can also look the prefix up in a data
// source of allocated prefixes; like its default build, this translation
// does not.
func GCPPos1(data string) Result {
	if len(data) < gcpMinLength {
		return fail(TooShortForGCP, 0, len(data))
	}
	for i := 0; i < gcpMinLength; i++ {
		if !isDigit(data[i]) {
			return fail(InvalidGCPPrefix, i, 1)
		}
	}
	return pass()
}
