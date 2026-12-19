# ADR 0013: Validate GS1 check character pairs

## Status
Proposed. Extends ADR 0010.

## Date
2026-12-01

## Context
AIs 8013 and 8014 carry an alphanumeric check character pair. The GS1
Syntax Dictionary marks both with `csumalpha`. Their final two characters
depend on the preceding data and can both be digits.

## Decision
Apply the pair check through the existing `ValidateCheckDigits` option,
`Barcode.Validate` and `Encode`. Expose `ValidateGMN` for standalone keys.
Keep the length-based `KeyTypes` lookup for numeric families. Have
`ValidateKey` include `KeyGMN` whenever the check pair matches, including
when a numeric value also has a valid modulo-10 check digit. For standalone GMNs, check that the value
can contain a company prefix (at least four digits), a model reference and
the pair within the 25-character limit.

## Consequences
A pair mismatch wraps `ErrInvalidCheckDigit` and follows the existing AI
error priority. Unit tests use the [GS1 reference linter](https://github.com/gs1/gs1-syntax-dictionary/blob/2026-01-27/src/lint_csumalpha.c).
