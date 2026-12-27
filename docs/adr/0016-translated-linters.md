# ADR 0016: Translate the Syntax Dictionary linters to Go

## Status
Proposed

## Date
2026-12-27

## Context
The Syntax Dictionary names a linter for most AI components, for example
`hhmi` for the time in AI (4324) or `iso3166` for a country code. GS1
publishes 39 reference linters in C with release 2026-01-27 of the
dictionary, each with unit tests that state the return code and the
position of the error. This
package implemented nine of them, spread over the parser, and the parser
applies only the structural ones. The engine/linters vectors agreed 13 of 99
times, mostly because the value checks were missing.

## Decision
- `internal/lint` translates each reference linter from
  `src/lint_<name>.c` into `lint_<name>.go`, keeping its name, its checks in
  the same order, its return codes and the position and length of the error.
  `Code` mirrors `gs1_lint_err_t` value for value, and `ByName` maps the
  dictionary names to the translations.
- The translations are derived works of the GS1 sources. They keep the
  Apache License 2.0, in `internal/lint/LICENSE`, and each file names its
  source and the GS1 copyright. `NOTICE` lists what the project takes from
  GS1. The rest of the project stays under the MIT License.
- Every translated linter is checked against the unit tests of its vendored
  source: `TestConformance` compares the outcome, the return code and the
  highlighted span of every `UNIT_TEST_PASS` and `UNIT_TEST_FAIL`, as the
  reference `unittest.h` prints it. `TestLintCodesMatchHeader` ties `Code` to
  the vendored header, and `TestTranslatedLintersHaveReferenceTests` requires
  a vendored source for each entry in `ByName`.
  The C tests of `gcppos1` and `gcppos2` build their inputs in loops; the
  test suite writes those vectors out for `GCP_MIN_LENGTH` 4.
- Compile-time options keep the reference defaults: `CURRENT_YEAR` 21 for
  `yymmd0`, which places YY from 72 in the 1900s for the leap year check,
  and no GCP data source for `gcppos1`, so `GCP_DATASOURCE_OFFLINE` is never
  returned. Parsing dates for callers still follows ADR 0007.
- `ParseOptions.ValidateLinters` applies the linters while parsing, opt-in
  so that existing callers keep the scanner-tolerant behaviour. For each
  component it runs the character set linter (`csetnumeric`, `cset82`,
  `cset39` or `cset64`) and then the dictionary linters in order, as the
  reference does. A failure returns a `*LintError` that wraps
  `ErrInvalidData`, and `ErrInvalidCheckDigit` for `csum` and `csumalpha`.
  The option covers AI element data. A bare GTIN or an EAN/UPC or ITF-14
  payload carries only a GTIN, and `ValidateCheckDigits` already checks the
  digit as received, before UPC-E expansion. Encoding does not apply the
  linters yet.

## Consequences
The package can show, vector by vector, that each translated linter
behaves as the reference does. Updating to a new dictionary release means
vendoring the new sources and resolving any vector that changes. The
package is not a GS1 product and its results are not endorsed by GS1.
