package symbol

import (
	"fmt"
	"image"
	"image/png"
	"io"
	"math"
	"strconv"

	"github.com/galenzo17/gs1-go"
)

const mmPerInch = 25.4

// GS1 X-dimension limits in millimeters (GS1 General Specifications section
// 5.12.3): symbol specification table 1 for EAN/UPC at retail point of sale
// (80 % to 200 % of the nominal 0.330 mm) and table 2 for ITF-14 in general
// distribution.
const (
	eanMinX   = 0.264
	eanMaxX   = 0.660
	itf14MinX = 0.495
	itf14MaxX = 1.016
)

// Physical is a print size: the target X-dimension (the width of the
// narrowest bar) and the resolution of the printer.
type Physical struct {
	XDimensionMM float64
	DPI          int
}

// Sized is a symbol resolved to the dots of a printer by Linear.Resolve.
type Sized struct {
	// XDimensionMM is the X-dimension that prints: a whole number of dots,
	// never above the one requested.
	XDimensionMM float64
	// DotsPerX is the same X-dimension in printer dots.
	DotsPerX int
	// Linear is the symbol with the bar height, bearer bars and digit
	// spacing that GS1 requires at XDimensionMM.
	Linear *Linear

	scale int // dots per module of Linear
	dpi   int
}

// Resolve sizes the symbol for a printer. The X-dimension is rounded down to
// whole dots, so the symbol never exceeds the requested size; with a 2.5:1
// ITF-14 it is an even number of dots, which keeps the wide bars exact.
//
// Both the requested and the resulting X-dimension must be in the GS1 range
// of the symbology: 0.264 mm to 0.660 mm for EAN/UPC at retail point of sale
// and 0.495 mm to 1.016 mm for ITF-14 in general distribution. Otherwise the
// error wraps gs1.ErrInvalidData and, when rounding is the cause, names the
// next X-dimension the printer can produce. At 300 dpi, for instance, 0.330
// mm rounds down to 0.254 mm and is rejected, while 0.339 mm prints as four
// dots.
//
// The bars are at least as high as the symbol specification tables require.
// For ITF-14 that is 31.75 mm at any X-dimension, unless ITF14Options.Height
// sets another height for an item too small to carry it.
func (l *Linear) Resolve(p Physical) (*Sized, error) {
	if p.DPI <= 0 {
		return nil, fmt.Errorf("%w: printer resolution must be positive, got %d dpi", gs1.ErrInvalidData, p.DPI)
	}
	minX, maxX := eanMinX, eanMaxX
	if l.Symbology == "ITF-14" {
		minX, maxX = itf14MinX, itf14MaxX
	}
	// Written so that NaN fails too.
	if !(p.XDimensionMM >= minX && p.XDimensionMM <= maxX) {
		return nil, fmt.Errorf("%w: %s X-dimension must be %.3f to %.3f mm, got %.3f mm",
			gs1.ErrInvalidData, l.Symbology, minX, maxX, p.XDimensionMM)
	}
	// Each module of l is a whole number of dots; the tolerance absorbs the
	// floating point error of an X-dimension given as an exact multiple.
	module := mmPerInch / float64(p.DPI) * float64(l.ModulesPerX)
	scale := int(p.XDimensionMM/module + 1e-6)
	x := float64(scale) * module
	if x < minX-1e-9 {
		next := math.Ceil(minX/module-1e-6) * module
		if next > maxX+1e-9 {
			return nil, fmt.Errorf("%w: a %d dpi printer cannot produce a %s X-dimension between %.3f and %.3f mm",
				gs1.ErrInvalidData, p.DPI, l.Symbology, minX, maxX)
		}
		return nil, fmt.Errorf("%w: %s X-dimension of %.3f mm rounds down to %.3f mm at %d dpi, below the minimum of %.3f mm; use at least %.4f mm",
			gs1.ErrInvalidData, l.Symbology, p.XDimensionMM, x, p.DPI, minX, math.Ceil(next*1e4-1e-6)/1e4)
	}
	return &Sized{XDimensionMM: x, DotsPerX: scale * l.ModulesPerX, Linear: l.fitted(x), scale: scale, dpi: p.DPI}, nil
}

// fitted returns a copy of l with the vertical dimensions GS1 requires at an
// X-dimension of x millimeters.
func (l *Linear) fitted(x float64) *Linear {
	if l.fit != nil {
		return l.fit(x)
	}
	// The EAN/UPC heights are proportional to X. The nominal layout rounds
	// them to the nearest module, which is a fraction short of the minimum.
	c := *l
	c.Height++
	c.text = append([]textRun(nil), l.text...)
	for i := range c.text {
		if c.text[i].y >= l.Height {
			c.text[i].y++
		}
	}
	return &c
}

// ceilModules returns the fewest modules of x millimeters that cover mm.
func ceilModules(mm, x float64) int { return int(math.Ceil(mm/x - 1e-9)) }

// Size returns the width and height in printer dots, quiet zones, bearer
// bars and HRI included.
func (s *Sized) Size() (width, height int) { return s.Linear.Size(s.scale) }

// SizeMM returns the printed width and height in millimeters.
func (s *Sized) SizeMM() (width, height float64) {
	w, h := s.Size()
	return s.mm(w), s.mm(h)
}

func (s *Sized) mm(dots int) float64 { return float64(dots) * mmPerInch / float64(s.dpi) }

// Image renders the symbol with one pixel per printer dot; see Linear.Image.
func (s *Sized) Image() *image.Gray { return s.Linear.Image(s.scale) }

// PNG writes the symbol as a PNG image with one pixel per printer dot. The
// file does not record the resolution, so print it without rescaling.
func (s *Sized) PNG(w io.Writer) error { return png.Encode(w, s.Image()) }

// SVG returns the symbol as a standalone SVG document whose width and height
// are in millimeters, so a print pipeline places it at its real size. One
// user unit is one printer dot.
func (s *Sized) SVG() string {
	w, h := s.SizeMM()
	return s.Linear.svg(s.scale, formatMM(w), formatMM(h))
}

func formatMM(mm float64) string { return strconv.FormatFloat(mm, 'f', 4, 64) + "mm" }
