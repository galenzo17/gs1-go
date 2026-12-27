// Package lint is a Go translation of the linters of the GS1 Barcode Syntax
// Dictionary (https://github.com/gs1/gs1-syntax-dictionary), the reference
// routines that the Syntax Dictionary names for validating AI components.
//
// Each linter keeps the name, return codes and error positions of its
// reference implementation in C, so its results can be compared one for one
// with the unit tests that GS1 publishes alongside it. The translation is
// not affiliated with or endorsed by GS1.
//
// The files of this package are derived from the GS1 sources and remain
// under the Apache License, Version 2.0, which is in LICENSE in this
// directory. The rest of gs1-go is under the MIT License.
package lint
