package symbol

import (
	"bytes"
	"errors"
	"image/png"
	"math"
	"strings"
	"testing"

	"github.com/galenzo17/gs1-go"
)

const testGTIN14 = "10614141000019"

func mustITF14(t *testing.T, opts ITF14Options) *Linear {
	t.Helper()
	l, err := ITF14(testGTIN14, opts)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// TestResolve covers the mapping to dots at the common printer resolutions.
// One dot is 0.1251 mm at 203 dpi, 0.0847 mm at 300 and 0.0423 mm at 600.
func TestResolve(t *testing.T) {
	ean := mustEAN13(t)
	itf := mustITF14(t, ITF14Options{})
	itf25 := mustITF14(t, ITF14Options{Ratio: Ratio2_5})
	tests := []struct {
		name string
		l    *Linear
		x    float64
		dpi  int
		dots int    // 0 when an error is expected
		err  string // part of the error
	}{
		{"EAN 203 nominal", ean, 0.330, 203, 0, "rounds down to 0.250 mm at 203 dpi, below the minimum of 0.264 mm; use at least 0.3754 mm"},
		{"EAN 203 suggested", ean, 0.3754, 203, 3, ""},
		{"EAN 203 maximum", ean, 0.660, 203, 5, ""},
		{"EAN 300 nominal", ean, 0.330, 300, 0, "use at least 0.3387 mm"},
		{"EAN 300 suggested", ean, 0.3387, 300, 4, ""},
		{"EAN 300 maximum", ean, 0.660, 300, 7, ""},
		{"EAN 600 minimum", ean, 0.264, 600, 0, "use at least 0.2964 mm"},
		{"EAN 600 nominal", ean, 0.330, 600, 7, ""},
		{"EAN 600 maximum", ean, 0.660, 600, 15, ""},
		{"EAN below 80 %", ean, 0.263, 600, 0, "must be 0.264 to 0.660 mm, got 0.263 mm"},
		{"EAN above 200 %", ean, 0.661, 600, 0, "must be 0.264 to 0.660 mm"},
		{"EAN exact multiple", ean, 4 * 25.4 / 300, 300, 4, ""},
		{"EAN coarse printer", ean, 0.5, 30, 0, "a 30 dpi printer cannot produce"},
		{"ITF 203 minimum", itf, 0.495, 203, 0, "use at least 0.5005 mm"},
		{"ITF 203 suggested", itf, 0.5005, 203, 4, ""},
		{"ITF 300 exact multiple", itf, 0.508, 300, 6, ""},
		{"ITF 300 nominal", itf, 1.016, 300, 12, ""},
		{"ITF 600 nominal", itf, 1.016, 600, 24, ""},
		{"ITF below minimum", itf, 0.494, 600, 0, "must be 0.495 to 1.016 mm"},
		{"ITF above maximum", itf, 1.017, 600, 0, "must be 0.495 to 1.016 mm"},
		// 2.5:1 needs an even number of dots.
		{"ITF 2.5:1 300 odd", itf25, 0.600, 300, 6, ""},
		{"ITF 3:1 300 odd", itf, 0.600, 300, 7, ""},
		{"ITF 2.5:1 203", itf25, 1.016, 203, 8, ""},
		{"zero", ean, 0, 300, 0, "must be"},
		{"NaN", ean, math.NaN(), 300, 0, "must be"},
		{"infinite", ean, math.Inf(1), 300, 0, "must be"},
		{"no resolution", ean, 0.330, 0, 0, "must be positive"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, err := tc.l.Resolve(Physical{XDimensionMM: tc.x, DPI: tc.dpi})
			if tc.dots == 0 {
				if s != nil || !errors.Is(err, gs1.ErrInvalidData) || !strings.Contains(err.Error(), tc.err) {
					t.Fatalf("got %v, %v; want ErrInvalidData with %q", s, err, tc.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want := float64(tc.dots) * 25.4 / float64(tc.dpi)
			if s.DotsPerX != tc.dots || math.Abs(s.XDimensionMM-want) > 1e-9 || s.XDimensionMM > tc.x+1e-6 {
				t.Errorf("%d dots, %.4f mm; want %d dots, %.4f mm", s.DotsPerX, s.XDimensionMM, tc.dots, want)
			}
		})
	}
}

// TestResolveHeights checks the minimum bar heights of the symbol
// specification tables, and the ITF-14 dimensions fixed in millimeters.
func TestResolveHeights(t *testing.T) {
	ean8, err := EAN8("96385074")
	if err != nil {
		t.Fatal(err)
	}
	frame := ITF14Options{Bearer: BearerFrame, Ratio: Ratio2_5}
	tests := []struct {
		name      string
		l         *Linear
		x         float64
		minHeight float64
		minBearer float64
	}{
		{"EAN-13 small", mustEAN13(t), 0.3, 22.85 / 0.33 * 0.296, 0},
		{"EAN-13 large", mustEAN13(t), 0.660, 22.85 / 0.33 * 0.635, 0},
		{"EAN-8", ean8, 0.330, 18.23 / 0.33 * 0.296, 0},
		{"ITF-14 small", mustITF14(t, ITF14Options{}), 0.51, 31.75, 2 * 0.508},
		{"ITF-14 nominal", mustITF14(t, ITF14Options{}), 1.016, 31.75, 2 * 1.016},
		{"ITF-14 small frame", mustITF14(t, frame), 0.51, 31.75, 4.83},
		{"ITF-14 explicit height", mustITF14(t, ITF14Options{Height: 25}), 0.51, 25 * 0.508, 2 * 0.508},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, err := tc.l.Resolve(Physical{XDimensionMM: tc.x, DPI: 600})
			if err != nil {
				t.Fatal(err)
			}
			module := s.XDimensionMM / float64(s.Linear.ModulesPerX)
			if h := float64(s.Linear.Height) * module; h < tc.minHeight-1e-9 || h > tc.minHeight+s.XDimensionMM {
				t.Errorf("bars %.3f mm high, want %.3f mm plus at most one X", h, tc.minHeight)
			}
			if b := float64(s.Linear.bearer.horizontal) * module; b < tc.minBearer-1e-9 || b > tc.minBearer+s.XDimensionMM {
				t.Errorf("bearer bar %.3f mm, want %.3f mm plus at most one X", b, tc.minBearer)
			}
			// The digits keep their distance from the bars and stay inside.
			gap := float64(s.Linear.text[0].y-s.Linear.Height-s.Linear.bearer.horizontal) * module
			if want := s.XDimensionMM; gap < want-1e-9 || (tc.l.Symbology == "ITF-14" && gap < 1.016-1e-9) {
				t.Errorf("HRI %.3f mm below the bars", gap)
			}
			if modules(s.Linear) != modules(tc.l) {
				t.Error("sizing changed the bars")
			}
		})
	}
}

// TestResolveKeepsLinear checks that sizing works on a copy.
func TestResolveKeepsLinear(t *testing.T) {
	l := mustEAN13(t)
	before := l.SVG(2)
	if _, err := l.Resolve(Physical{XDimensionMM: 0.5, DPI: 300}); err != nil {
		t.Fatal(err)
	}
	if l.SVG(2) != before {
		t.Error("Resolve modified the symbol")
	}
}

func TestSizedRender(t *testing.T) {
	s, err := mustITF14(t, ITF14Options{Ratio: Ratio2_5}).Resolve(Physical{XDimensionMM: 1.016, DPI: 300})
	if err != nil {
		t.Fatal(err)
	}
	// 20X of quiet zones and P(4N+6)+N+6 = 120.5X of bars at 12 dots per X:
	// 142.75 mm, the example of GS1 General Specifications section 5.3.2.2.
	w, h := s.Size()
	if w != 1686 {
		t.Errorf("width %d dots, want 1686", w)
	}
	wmm, hmm := s.SizeMM()
	if math.Abs(wmm-142.75) > 0.005 || math.Abs(hmm-float64(h)*25.4/300) > 1e-9 {
		t.Errorf("SizeMM = %.4f x %.4f", wmm, hmm)
	}
	if b := s.Image().Bounds(); b.Dx() != w || b.Dy() != h {
		t.Errorf("image %v, want %dx%d", b, w, h)
	}
	var buf bytes.Buffer
	if err := s.PNG(&buf); err != nil {
		t.Fatal(err)
	}
	if cfg, err := png.DecodeConfig(&buf); err != nil || cfg.Width != w || cfg.Height != h {
		t.Errorf("PNG %dx%d, %v", cfg.Width, cfg.Height, err)
	}
	header, body, _ := strings.Cut(s.SVG(), "\n")
	if !strings.Contains(header, ` width="142.7480mm" height="`) || !strings.Contains(header, ` viewBox="0 0 1686 `) {
		t.Errorf("SVG header %s", header)
	}
	if _, want, _ := strings.Cut(s.Linear.SVG(s.scale), "\n"); body != want {
		t.Error("the SVG in millimeters draws a different path")
	}
}

// TestResolveAddOn checks that sizing a symbol keeps its add-on, whose digits
// stay above the bars while the main digits move below the taller ones.
func TestResolveAddOn(t *testing.T) {
	l, err := EAN13("9771234567003", WithAddOn("52495"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := l.Resolve(Physical{XDimensionMM: 0.339, DPI: 300})
	if err != nil {
		t.Fatal(err)
	}
	if got := readEANUPC(t, s.Linear); got != "9771234567003 52495" {
		t.Errorf("decoded %q", got)
	}
	if s.Linear.Modules != l.Modules || s.Linear.Height != l.Height+1 {
		t.Errorf("size = %d x %d, want %d x %d", s.Linear.Modules, s.Linear.Height, l.Modules, l.Height+1)
	}
	checkAddOnImage(t, s.Linear, l.QuietLeft+l.addOnStart, 5)
}
