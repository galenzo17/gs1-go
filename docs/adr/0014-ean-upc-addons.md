# ADR 0014 — EAN/UPC add-on symbols

## Status

Proposed.

## Context

Books and periodicals can carry supplementary digits beside the main GTIN.
The `symbol` package already renders the main digits and their quiet zones.
Issue [#60](https://github.com/galenzo17/gs1-go/issues/60) requests both
parts as one printable symbol.

## Decision

Accept `WithAddOn(digits)` on the four EAN/UPC constructors. Keep the add-on
separate from the GTIN so the main check digit and UPC-E expansion retain
their existing meaning. Print the add-on above its bars and include it after
a space in `HRI()`. Represent the gap and add-on in the existing module row
so `Dark`, PNG and SVG describe the same combined symbol.

GS1 General Specifications sections 5.2.2.5 and 5.2.3 define the encoding
and placement of add-ons for EAN-13, UPC-A and UPC-E. The EAN-8 combination
requested in #60 follows the Zint extension. Applications requiring one of the
GS1 combinations can select EAN-13, UPC-A or UPC-E.

## Consequences

Existing single-argument calls retain their output. The constructor type gains
a variadic `...EANOption` parameter, so code storing a constructor as a function
value must update its type or wrap the call. The `symbol` package is listed as
unreleased in the changelog. Zint goldens and an independent scanner exercise
encoded module rows and rendered output respectively.
