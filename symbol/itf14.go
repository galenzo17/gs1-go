package symbol

import (
	"fmt"

	"github.com/galenzo17/gs1-go"
)

// Bearer selects the bearer bars of an ITF-14 symbol. GS1 General
// Specifications section 5.3 (ITF-14) require them: a full frame when the symbol
// is printed from a plate, otherwise at least horizontal bars touching the
// top and bottom of the bars. They stop the scanner from reading a partial
// symbol and even out print pressure.
type Bearer int

const (
	// BearerHorizontal draws a bar along the top and the bottom of the
	// symbol, quiet zones included. It is the default.
	BearerHorizontal Bearer = iota
	// BearerFrame draws a closed frame; the vertical bars sit outside the
	// quiet zones.
	BearerFrame
	// BearerNone draws no bearer bar.
	BearerNone
)

// Ratio is the wide-to-narrow ratio of the bars of an ITF-14 symbol. GS1
// accepts 2.25:1 to 3:1 at every X-dimension, with a target of 2.5:1 (GS1
// General Specifications sections 5.3.2.2 and 5.12.3.2).
type Ratio int

const (
	// Ratio3 makes wide bars three times the narrow ones. It is the default.
	Ratio3 Ratio = iota
	// Ratio2_5 makes wide bars two and a half times the narrow ones, the GS1
	// target, for a symbol about a tenth narrower. The symbol then has two
	// modules per X-dimension; see Linear.ModulesPerX.
	Ratio2_5
)

// ITF14Options configures an ITF-14 symbol. The zero value is the GS1
// nominal symbol with horizontal bearer bars.
type ITF14Options struct {
	// Bearer selects the bearer bar style.
	Bearer Bearer
	// Ratio selects the wide-to-narrow ratio.
	Ratio Ratio
	// BearerWidth is the bearer bar thickness in X-dimensions. Zero selects the
	// GS1 minimum for the style: two for horizontal bars and five
	// (4.83 mm at the nominal X-dimension of 1.016 mm) for a frame. A
	// smaller explicit value is drawn as given but does not conform.
	BearerWidth int
	// Height is the bar height in X-dimensions. Zero selects the GS1 minimum
	// of 31.75 mm: 32 at the nominal X-dimension, more when Linear.Resolve
	// prints the symbol smaller.
	Height int
}

// itf14Patterns gives, per digit, the five elements of an Interleaved 2 of 5
// character (ISO/IEC 16390 encodation table): a set bit is a wide element, bit 4
// being the first.
var itf14Patterns = [10]uint8{
	0b00110, 0b10001, 0b01001, 0b11000, 0b00101,
	0b10100, 0b01100, 0b00011, 0b10010, 0b01010,
}

// ITF-14 geometry in X-dimensions. The default wide-to-narrow ratio of 3:1
// is the one Zebra printers and zint use, and makes the symbol 135X wide.
// Quiet zones are 10X each (GS1 General Specifications section 5.3).
const (
	itf14Narrow    = 1
	itf14Wide      = 3
	itf14Quiet     = 10
	itf14BearerMin = 2
	itf14Digits    = 14
)

// Dimensions GS1 fixes in millimeters whatever the X-dimension: the bar
// height (General Specifications table 2 of section 5.12.3), the frame
// printed from a plate (5.3.2.4) and the distance to the digits (0.040 inch,
// 5.3.2.2). The symbol is laid out for the nominal X-dimension until
// Linear.Resolve gives the real one.
const (
	itf14NominalX = 1.016
	itf14HeightMM = 31.75
	itf14FrameMM  = 4.83
	itf14HRIGapMM = 1.016
)

// ITF14 encodes a 14-digit GTIN-14 as an ITF-14 symbol with the digits
// printed below the bottom bearer bar. The check digit is validated.
func ITF14(gtin string, opts ITF14Options) (*Linear, error) {
	if err := checkGTIN("ITF-14", gtin, itf14Digits); err != nil {
		return nil, err
	}
	if opts.BearerWidth < 0 || opts.Height < 0 {
		return nil, fmt.Errorf("%w: ITF-14 bearer width and height must not be negative", gs1.ErrInvalidData)
	}
	if opts.Ratio != Ratio3 && opts.Ratio != Ratio2_5 {
		return nil, fmt.Errorf("%w: unknown ITF-14 ratio %d", gs1.ErrInvalidData, opts.Ratio)
	}
	if opts.Bearer < BearerHorizontal || opts.Bearer > BearerNone {
		return nil, fmt.Errorf("%w: unknown ITF-14 bearer style %d", gs1.ErrInvalidData, opts.Bearer)
	}
	return itf14(gtin, opts, itf14NominalX), nil
}

// itf14 lays out a validated symbol for an X-dimension of x millimeters.
func itf14(gtin string, opts ITF14Options, x float64) *Linear {
	// Modules per X, and the width of a wide element in modules.
	unit, wide := 1, itf14Wide
	if opts.Ratio == Ratio2_5 {
		unit, wide = 2, 5
	}
	height := unit * orDefault(opts.Height, ceilModules(itf14HeightMM, x))
	var bearer bearerBars
	switch opts.Bearer {
	case BearerHorizontal:
		bearer.horizontal = unit * orDefault(opts.BearerWidth, itf14BearerMin)
	case BearerFrame:
		bearer.horizontal = unit * orDefault(opts.BearerWidth, ceilModules(itf14FrameMM, x))
		bearer.vertical = bearer.horizontal
	}

	l := newLinear("ITF-14", height, itf14Quiet*unit, itf14Quiet*unit)
	l.ModulesPerX = unit
	l.fit = func(x float64) *Linear { return itf14(gtin, opts, x) }
	l.hri = gtin
	l.bearer = bearer
	// Start pattern: narrow bar, space, bar, space.
	narrow := itf14Narrow * unit
	l.bar(narrow)
	l.space(narrow)
	l.bar(narrow)
	l.space(narrow)
	for i := 0; i < itf14Digits; i += 2 {
		bars, spaces := itf14Patterns[gtin[i]-'0'], itf14Patterns[gtin[i+1]-'0']
		for e := 4; e >= 0; e-- {
			l.bar(itf14Width(bars, e, narrow, wide))
			l.space(itf14Width(spaces, e, narrow, wide))
		}
	}
	// Stop pattern: wide bar, narrow space, narrow bar.
	l.bar(wide)
	l.space(narrow)
	l.bar(narrow)

	text := unit * (glyphPitch*itf14Digits - (glyphPitch - glyphWidth))
	gap := unit * ceilModules(itf14HRIGapMM, x)
	l.text = []textRun{{(l.Modules - text) / 2, height + bearer.horizontal + gap, gtin}}
	return l
}

// orDefault returns the requested dimension, or def when it is zero.
func orDefault(requested, def int) int {
	if requested == 0 {
		return def
	}
	return requested
}

// itf14Width returns the width of element e (bit e of pattern) in modules.
func itf14Width(pattern uint8, e, narrow, wide int) int {
	if pattern&(1<<e) != 0 {
		return wide
	}
	return narrow
}
