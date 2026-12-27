// Translated from lint_iban.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// IBAN length limits of the reference: an IBAN must be longer than
// ibanMinLength and at most ibanMaxLength characters.
const (
	ibanMinLength = 10
	ibanMaxLength = 34
)

// ibanWeight returns the value of an IBAN character for the checksum, 1 for
// '0' up to 36 for 'Z', or 0 for any other byte.
func ibanWeight(c byte) int {
	switch {
	case isDigit(c):
		return int(c-'0') + 1
	case isUpper(c):
		return int(c-'A') + 11
	}
	return 0
}

// IBAN checks that data is an International Bank Account Number with a
// valid country code and check digits.
func IBAN(data string) Result {
	n := len(data)
	if n < 4 {
		return fail(IBANTooShort, 0, n)
	}
	if ISO3166Alpha2(data[:2]).Code != OK {
		return fail(IllegalIBANCountryCode, 0, 2)
	}
	if n > ibanMaxLength {
		return fail(IBANTooLong, 0, n)
	}
	if n <= ibanMinLength {
		return fail(IBANTooShort, 0, n)
	}
	// The checksum runs over the data rotated left by four characters.
	sum := 0
	for i := 4; i < n+4; i++ {
		pos := i
		if pos >= n {
			pos -= n
		}
		weight := ibanWeight(data[pos])
		if weight == 0 {
			return fail(InvalidIBANCharacter, pos, 1)
		}
		if weight <= 10 {
			sum *= 10
		} else {
			sum *= 100
		}
		sum = (sum + weight - 1) % 97
	}
	if sum != 1 {
		return fail(IncorrectIBANChecksum, 2, 2)
	}
	return pass()
}
