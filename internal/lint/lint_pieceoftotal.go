// Translated from lint_pieceoftotal.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// PieceOfTotal checks that data is a piece number followed by a total of
// the same length, neither zero, with the piece not above the total.
func PieceOfTotal(data string) Result {
	n := len(data)
	if pos := firstNonDigit(data); pos >= 0 {
		return fail(NonDigitCharacter, pos, 1)
	}
	if n == 0 || n%2 != 0 {
		return fail(InvalidLengthForPieceOfTotal, 0, n)
	}
	piece, total := data[:n/2], data[n/2:]
	if NonZero(piece).Code != OK {
		return fail(ZeroPieceNumber, 0, n/2)
	}
	if NonZero(total).Code != OK {
		return fail(ZeroTotalPieces, n/2, n/2)
	}
	// Equal-length digit strings compare as their values do.
	if piece > total {
		return fail(PieceNumberExceedsTotal, 0, n)
	}
	return pass()
}
