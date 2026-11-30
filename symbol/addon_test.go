package symbol

import (
	"errors"
	"testing"

	"github.com/galenzo17/gs1-go"
)

func TestAddOn(t *testing.T) {
	cases := []struct {
		name, main, digits, readMain string
		build                        func(string, ...EANOption) (*Linear, error)
		gap                          int
	}{
		{"EAN-13 periodical", "4006381333931", "12", "4006381333931", EAN13, 7},
		{"EAN-13 price", "9771234567003", "52495", "9771234567003", EAN13, 7},
		{"EAN-8", "96385074", "00", "96385074", EAN8, 7},
		{"UPC-A", "036000291452", "00123", "0036000291452", UPCA, 9},
		{"UPC-E", "0123456", "03", "01234565", UPCE, 9},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			main, err := tc.build(tc.main)
			if err != nil {
				t.Fatal(err)
			}
			l, err := tc.build(tc.main, WithAddOn(tc.digits))
			if err != nil {
				t.Fatal(err)
			}
			if got := l.HRI(); got != main.HRI()+" "+tc.digits {
				t.Errorf("HRI = %q", got)
			}
			if got := readEANUPC(t, l); got != tc.readMain+" "+tc.digits {
				t.Errorf("decoded %q", got)
			}
			width := main.Modules + tc.gap + 4 + 7*len(tc.digits) + 2*(len(tc.digits)-1)
			if l.Modules != width || l.QuietRight != 5 || l.QuietLeft != main.QuietLeft {
				t.Fatalf("width = %d, quiet zones = %d, %d", l.Modules, l.QuietLeft, l.QuietRight)
			}
			checkAddOnImage(t, l, l.QuietLeft+main.Modules+tc.gap, len(tc.digits))
		})
	}
}

func checkAddOnImage(t *testing.T, l *Linear, x, digits int) {
	t.Helper()
	img := l.Image(1)
	for y := 0; y < img.Bounds().Dy(); y++ {
		want := y >= glyphHeight+hriGap && y < l.Height+guardExtension
		if dark := img.GrayAt(x, y).Y == 0; dark != want {
			t.Errorf("first add-on bar at row %d = %t, want %t", y, dark, want)
		}
	}
	for i := range digits {
		// The first glyph row is nonempty for every HRI digit.
		dark := false
		for col := x + 4 + i*9; col < x+4+i*9+7; col++ {
			dark = dark || img.GrayAt(col, 0).Y == 0
		}
		if !dark {
			t.Errorf("missing HRI above add-on digit %d", i)
		}
	}
}

func TestAddOnValidation(t *testing.T) {
	for _, digits := range []string{"", "1", "123", "1234", "123456", "１２", "a1", "12a45"} {
		if l, err := EAN13("4006381333931", WithAddOn(digits)); l != nil || !errors.Is(err, gs1.ErrInvalidData) {
			t.Errorf("add-on %q: symbol %v, error %v", digits, l, err)
		}
	}
	if _, err := EAN13("4006381333931", WithAddOn("12"), WithAddOn("12345")); !errors.Is(err, gs1.ErrInvalidData) {
		t.Errorf("two add-ons: %v", err)
	}
	if _, err := EAN13("4006381333930", WithAddOn("12")); !errors.Is(err, gs1.ErrInvalidCheckDigit) {
		t.Errorf("main check digit: %v", err)
	}
}
