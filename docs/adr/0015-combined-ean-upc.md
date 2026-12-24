# ADR 0015: Parse combined EAN/UPC scans

## Status
Proposed

## Context
Scanning the EAN-13 examples from [#60](https://github.com/galenzo17/gs1-go/issues/60)
with ZXing-C++ gives one packet beginning with `]E3`. The parser previously
rejected that modifier. The [GS1 General Specifications 26.0, section 5.1.3,
table 5-2](https://ref.gs1.org/standards/genspecs/#page=323)
specify 15 or 18 digits for combined EAN-13, UPC-A and UPC-E transmissions.

## Decision
Require a numeric payload after scanner cleaning. Use its first 13 digits
as the main item number, with the usual GTIN padding and optional check.
Keep the supplement in the original scan. It has no separate AI in this
packet. Treating it as part of the GTIN would shift the check digit.

## Consequences
Callers can identify the product through the existing GTIN accessor. No
new field or interpretation of the supplement is introduced. This change
does not combine separate scanner messages or accept shorter EAN-8
extensions.
