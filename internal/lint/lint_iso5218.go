// Translated from lint_iso5218.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// ISO5218 checks that data is an ISO/IEC 5218 biological sex code: "0",
// "1", "2" or "9".
func ISO5218(data string) Result { return oneOf(data, "0129", InvalidBiologicalSexCode) }
