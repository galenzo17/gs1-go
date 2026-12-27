# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and the project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `ParseOptions.ValidateLinters` applies the character set linter and the
  dictionary linters of every AI component while parsing. A rejected value
  returns a `*LintError` with the AI, the linter, the reference return code
  and the offset. It matches `ErrInvalidData`, and also
  `ErrInvalidCheckDigit` for a wrong check digit or check character pair.
  With it the conformance suites agree on 5,978 of 5,989 reference vectors.

- `internal/lint` translates the 39 linters of GS1 Barcode Syntax Dictionary
  release 2026-01-27 to Go (ADR 0016): character sets, check digits and
  check character pairs, GS1 Company Prefix positions, dates and times,
  coordinates, country, currency, media and package type codes, IBAN and
  the coupon codes. Each agrees with every unit test of its reference
  source, return code and error position included. Parsing does not apply
  them yet. `NOTICE` lists the material taken from GS1.

- Parse combined `]E3` scans with a two- or five-digit add-on. AI (01)
  identifies the main item and `Barcode.Raw` retains the complete scan (#60).

- `ValidateGMN` and `KeyGMN` for Global Model Numbers. Check-digit validation
  and encoding now verify both check characters of AIs 8013 and 8014 (#61).

- `symbol.WithAddOn` attaches a two- or five-digit supplement to EAN-13,
  EAN-8, UPC-A and UPC-E barcodes. The printed supplement retains leading
  zeros and appears above its bars.

- `symbol` package: EAN-13, EAN-8, UPC-A and UPC-E (ISO/IEC 15420) and
  ITF-14 (ISO/IEC 16390) symbols from a GTIN, with no new dependencies.
  `EAN13`, `EAN8`, `UPCA`, `UPCE` and `ITF14` validate the check digit (and
  the UPC-E zero-suppression rules) and return a `Linear` that carries the
  bar pattern and the GS1 layout: nominal bar heights, extended guard bars,
  ITF-14 bearer bars (horizontal, frame or none), the minimum quiet zones
  and the HRI digits drawn with built-in glyphs. `Image`, `PNG` and `SVG`
  render it at a chosen number of pixels per module and `Size` reports the
  result. Every symbol is compared module for module with zint golden data,
  read back by a test-only decoder with fuzz targets, and `make
  verify-symbol` decodes rendered PNGs with zxing-cpp outside the module.
- `gs1 ean13`, `ean8`, `upca`, `upce` and `itf14` render those symbols from
  the command line as PNG or SVG, and the WebAssembly functions of the same
  names return the SVG with its size and digits (#57).
- `symbol.Linear.ZPL` emits the native ZPL II fields of each symbol (`^BE`,
  `^B8`, `^BU`, `^B9` and `^B2` with `^GB` bearer bars), so Zebra printers
  draw the bars at their own dot pitch (#58).
- `symbol.Linear.Resolve` sizes a symbol from an X-dimension in millimeters
  and a printer resolution. It rounds down to whole dots, rejects sizes
  outside the GS1 limits, applies the minimum bar heights and renders SVG in
  millimeters. `ITF14Options.Ratio` adds the GS1 target ratio of 2.5:1, which
  `Linear.ZPL` sends to `^BY` with an even module width (#59).

### Fixed

- Bracket notation is never read as a bare GTIN. `(91)1234567897` now
  yields AI 91 instead of GTIN `00911234567897`, so the HRI of a parsed
  element string parses back to the same elements (#77).
- `ExpandUPCE` preserves number system 1 in an eight-digit UPC-E and
  rejects unsupported number systems.
- Apply check-digit validation to AI 03, the 13-digit GCN key in AI 255,
  and the 14-digit GTIN prefix in AI 8006 and AI 8026. Strict parsing,
  `Barcode.Validate` and encoding now reject incorrect check digits for
  these AIs; serial and piece/total components remain outside the checksum.
- Preserve literal parentheses in raw element-string values. Bracket
  notation is detected only at the first AI after scanner cleaning and
  prefixes, so `10LOT(90)X` retains the lot value `LOT(90)X`.
- `ParseDateWithOptions` now returns a zero `time.Time` for valid inputs
  when `DateFormatRaw` is selected.

### Changed

- Strict association validation applies the complete dictionary rules, so
  inputs such as (12) without (8020) or (10) without an item key now fail
  under `ValidateAssociations`. Lenient parsing is unchanged.
- Twelve-digit input whose leading AI cannot fit its fixed data, such as
  `010415000002`, parses as a bare UPC-A instead of a truncated AI (01).
- Association error messages name the AI and alternatives from the
  dictionary, e.g. `AI (3102) excludes AI (3103)`.

### Added

- GoReleaser release pipeline (`.goreleaser.yaml`): the same six binaries
  as before with their bare names plus tar.gz/zip archives, SHA-256
  checksums, SPDX SBOMs, deb/rpm/apk packages, a Homebrew cask in
  `galenzo17/homebrew-tap`, the `gs1-bin` AUR package, a `FROM scratch`
  multi-arch image at `ghcr.io/galenzo17/gs1`, a changelog grouped by
  conventional-commit type and the WebAssembly artifacts attached to the
  release. `gs1 version` reports commit and date on release builds;
  `make snapshot` runs the pipeline locally.
- npm package `@galenzo17/gs1-wasm`: `wasm/package.json` with ESM exports
  and types, a loader that resolves `gs1.wasm` and `wasm_exec.js` next to
  itself (bundlers, CDNs and Node 20+ work without a path argument), a
  package README, publication with npm provenance from the release
  workflow with the version taken from the git tag, and a CI smoke test
  that loads the package through its own loader and checks the published
  file list.
- `RELEASING.md` with the module proxy rules (immutable tags, `retract`,
  `v0.x` versus `v1.0.0` versus `/v2`), the pre-tag checklist, what a tag
  publishes and the criteria for `v1.0.0`. A `hygiene` CI job and
  `make tidy-check` enforce the zero-dependency promise (`go mod tidy`
  produces no diff, no `require` block, no `go.sum`) and gofmt. Runnable
  examples for strict parsing, association and umbrella validation, HRI,
  the identifier builders, UPC-E expansion, check-digit computation,
  measures, warnings and raw dates, so pkg.go.dev shows every entry point.
- EPC Tag Data Standard decoding: `ParseEPC` and `DecodeEPC` read the
  hexadecimal memory content of SGTIN-96/198, SSCC-96, SGLN-96/195,
  GRAI-96/170 and GIAI-96/202 tags, `ParseEPCURI` and `DecodeEPCURI` read
  tag and pure-identity URIs, and both yield the equivalent element string
  ((01)+(21), (00), (414)+(254), (8003), (8004)) with `Symbology` `SymEPC`.
  CLI `gs1 epc` and WASM `parseEPC()` expose it with an `epc` object in the
  JSON result.
- Conformance suite against the GS1 Barcode Syntax Engine 1.4.1 and Syntax
  Dictionary 2026-01-27 test vectors, vendored under `testdata/gs1` with
  their licences: 1281 vectors run through the parser, 92% agree, and the
  100 documented divergences in `known-divergences.txt` must change
  deliberately. `make conformance` and a CI job report the rate.
  `ValidateAssociations` rejects an AI repeated with different values, the
  encoder enforces character set 82 exactly, and base64url components
  accept standard padding. `testdata/labels` holds logistic label element
  strings per carrier.
- The AI table is generated from the GS1 Barcode Syntax Dictionary
  (release 2026-01-27, Apache 2.0) by `go generate`, growing from 63 to 541
  Application Identifiers with typed components, predefined-length flags,
  Digital Link attributes and the dictionary's `req`/`ex` association rules.
  `ValidateAssociations` evaluates those rules for every AI; `LookupAI`
  reports `Title` and `Predefined` and renders `Format` in dictionary
  notation; `SyntaxDictionaryRelease()` exposes the release. CI fails when
  the committed table differs from the dictionary.
- CLI and WASM parity: WASM elements carry `name`, `measure` and the ISO
  `date` like the CLI JSON output, `assumeBareGTIN8` in WASM and `-gtin8` in the CLI expose
  `ParseOptions.AssumeBareGTIN8`, and the identifier builders reach both
  entry points as `gs1 gtin13`, `gs1 gtin14`, `newSSCC`, `newGTIN13` and
  `newGTIN14`.
- `Encode` enforces AI association rules, so an element string it accepts
  also parses with `ValidateAssociations`. `EncodeZPL` emits ZPL `^FD` field
  data with `>8` FNC1 escapes and `ParseHRI` splits bracket notation
  literally for encoder input. CLI `gs1 encode [-hri] [-zpl]` and WASM
  `encode()` expose both, and golden tests cover the GS1 Logistics Label
  Guideline and Syntax Engine example strings.
- Check-digit validation for SSCC, GLN, GSIN and GSRN through
  `ValidateSSCC`, `ValidateGLN`, `ValidateGSIN`, `ValidateGSRN`, the generic
  `ComputeCheckDigit`, and `ValidateKey` with `KeyType` detection by length.
  `ParseOptions.ValidateCheckDigits`, `Barcode.Validate()` and `Encode` now
  cover AIs 00, 402, 410–417, 8017, 8018 and the numeric prefix of 253 and
  8003 in addition to 01 and 02. CLI `gs1 key KEY` and WASM `validateKey`.
- Opt-in GTIN check-digit validation for AI 01 and AI 02 through
  `ParseOptions.ValidateCheckDigits`, CLI `-check-digits`, and WASM
  `validateCheckDigits`, independently of association validation.
- Typed `Barcode` accessors and matching CLI JSON, WebAssembly and TypeScript fields.
- SSCC/GTIN identifier builders and check-digit validation helpers.
- Identification AIs 253, 401, 8003, 8004, 8017 and 8018, with `GDTI()` and
  `GRAI()` accessors.
- Missing-FNC1 recovery coverage for mixed-format identification AIs.
- Add dependency-free element string encoding and HRI formatting.
- Element encoding validates 01/02 GTIN check digits.
- Made unsupported carrier variants fail explicitly and exposed detected
  symbology names in CLI and WASM results.
- Added AIM symbology carrier detection and support for EAN/UPC, ITF-14, and
  opt-in bare GTIN-8 parsing.
- `Measure` and typed barcode measurement accessors for net and gross weight.
- Measurement data in CLI JSON output.
- `DueDate()` and `Warnings()` support, including due-date advisories in CLI
  and WASM JSON output.

### Changed

- `Barcode.Validate()` now checks GTIN check digits for AI 01 and AI 02
  after AI associations, using the current elements without reparsing raw
  input. Association errors retain priority; existing strict parsing options
  remain association-only and default parsing remains lenient.
- Corrected strict AI association rules to match the GS1 Syntax Dictionary.

## [0.1.0] - 2026-09-22

First release as a standalone module. The code was extracted from the `gs1`
sub-module of [health-interop](https://github.com/galenzo17/health-interop)
with its full history.

### Added

- `Parse` and `ParseInto` for GS1-128 / GS1 DataMatrix element strings with
  FNC1 (ASCII 29) separators, bracket notation, AIM symbology identifiers and
  bare EAN-13 / UPC-A / GTIN-14.
- Scanner resilience by default: BOM, CR/LF, NUL and duplicated FNC1 are
  normalized before parsing.
- Recovery from missing FNC1 between variable-length fields using a
  balanced-split heuristic.
- `Barcode` accessors: `GTIN`, `Lot`, `SerialNumber`, `SSCC`, `Count`,
  `ExpirationDate`, `ProductionDate`, `BestBeforeDate`, `Get`.
- `LookupAI` exposing AI name and GS1 Syntax Dictionary format (`N14`, `X..20`).
- `ValidateGTIN`, `ComputeGTINCheckDigit` and `ExpandUPCE`.
- `ParseDate`, `ParseDateWithOptions` (configurable day-zero policy) and
  `ParseDateRaw`.
- Regulatory profiles for ANVISA (BR), ANMAT (AR), SNFA (CL) and COFEPRIS (MX).
- `cmd/gs1`: dependency-free CLI with text/JSON output, stdin streaming for
  scanner loops, GTIN and AI lookup subcommands.
- `cmd/gs1-wasm`: WebAssembly bindings with a JavaScript loader and
  TypeScript declarations.
- Fuzz target `FuzzParse` run on every CI build and nightly.

[Unreleased]: https://github.com/galenzo17/gs1-go/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/galenzo17/gs1-go/releases/tag/v0.1.0
