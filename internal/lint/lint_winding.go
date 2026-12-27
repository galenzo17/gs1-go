// Translated from lint_winding.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// Winding checks that data is a winding direction: "0", "1" or "9".
func Winding(data string) Result { return oneOf(data, "019", InvalidWindingDirection) }
