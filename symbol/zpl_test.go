package symbol

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/galenzo17/gs1-go"
)

var updateZPL = flag.Bool("update-zpl", false, "rewrite testdata/zpl from the current output")

func build(t *testing.T) func(*Linear, error) *Linear {
	return func(l *Linear, err error) *Linear {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
}

// TestZPLGolden compares complete labels with testdata/zpl. The files can be
// sent to a printer as they are. Regenerate them with -update-zpl.
func TestZPLGolden(t *testing.T) {
	must := build(t)
	const gtin14 = "10614141000019"
	tests := []struct {
		file string
		l    *Linear
		opts ZPLOptions
	}{
		{"ean13", must(EAN13("4006381333931")), ZPLOptions{X: 40, Y: 40, ModuleWidth: 3}},
		{"ean8", must(EAN8("96385074")), ZPLOptions{X: 40, Y: 40, ModuleWidth: 3}},
		{"upca", must(UPCA("036000291452")), ZPLOptions{X: 40, Y: 40, ModuleWidth: 3}},
		{"upce", must(UPCE("01234565")), ZPLOptions{X: 40, Y: 40, ModuleWidth: 3}},
		{"itf14-horizontal", must(ITF14(gtin14, ITF14Options{})), ZPLOptions{X: 40, Y: 40, ModuleWidth: 4}},
		{"itf14-frame", must(ITF14(gtin14, ITF14Options{Bearer: BearerFrame})), ZPLOptions{X: 40, Y: 40, ModuleWidth: 4}},
		{"itf14-none", must(ITF14(gtin14, ITF14Options{Bearer: BearerNone})), ZPLOptions{X: 40, Y: 40, ModuleWidth: 4}},
	}
	for _, tc := range tests {
		t.Run(tc.file, func(t *testing.T) {
			fields, err := tc.l.ZPL(tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			got := "^XA\n" + fields + "^XZ\n"
			path := filepath.Join("testdata", "zpl", tc.file+".zpl")
			if *updateZPL {
				if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("got\n%swant\n%s", got, want)
			}
		})
	}
}

// TestZPLData checks the digits sent to the printer against the key: the
// EAN/UPC commands omit the check digit, which the printer recomputes.
func TestZPLData(t *testing.T) {
	must := build(t)
	tests := []struct {
		l    *Linear
		want string
	}{
		{must(EAN13("0036000291452")), "^BEN,138,Y,N^FD003600029145^FS"},
		{must(EAN8("96385074")), "^B8N,110,Y,N^FD9638507^FS"},
		{must(UPCA("036000291452")), "^BUN,138,Y,N^FD03600029145^FS"},
		// ^B9 takes the ten digits before suppression, one case per rule.
		{must(UPCE("123450")), "^B9N,138,Y,N^FD1200000345^FS"},
		{must(UPCE("234563")), "^B9N,138,Y,N^FD2340000056^FS"},
		{must(UPCE("234564")), "^B9N,138,Y,N^FD2345000006^FS"},
		{must(UPCE("123456")), "^B9N,138,Y,N^FD1234500006^FS"},
		{must(ITF14("00012345678905", ITF14Options{})), "^BY2,3^B2N,64,N,N,N^FD00012345678905^FS"},
	}
	for _, tc := range tests {
		got, err := tc.l.ZPL(ZPLOptions{})
		if err != nil {
			t.Errorf("%s %s: %v", tc.l.Symbology, tc.l.HRI(), err)
		} else if !strings.Contains(got, tc.want) {
			t.Errorf("%s %s = %q, want it to contain %q", tc.l.Symbology, tc.l.HRI(), got, tc.want)
		}
	}
}

func TestZPLHideHRI(t *testing.T) {
	must := build(t)
	got, err := must(EAN13("4006381333931")).ZPL(ZPLOptions{HideHRI: true})
	if want := "^FO22,0^BY2^BEN,138,N,N^FD400638133393^FS\n"; err != nil || got != want {
		t.Errorf("EAN-13 = %q, %v; want %q", got, err, want)
	}
	got, err = must(ITF14("10614141000019", ITF14Options{Bearer: BearerNone})).ZPL(ZPLOptions{HideHRI: true})
	if want := "^FO20,0^BY2,3^B2N,64,N,N,N^FD10614141000019^FS\n"; err != nil || got != want {
		t.Errorf("ITF-14 = %q, %v; want %q", got, err, want)
	}
}

func TestZPLErrors(t *testing.T) {
	must := build(t)
	ean := must(EAN13("4006381333931"))
	other := *ean
	other.hri += " 12"
	tests := []struct {
		name string
		l    *Linear
		opts ZPLOptions
	}{
		{"module width negative", ean, ZPLOptions{ModuleWidth: -1}},
		{"module width above ^BY", ean, ZPLOptions{ModuleWidth: 11}},
		{"negative position", ean, ZPLOptions{X: -1}},
		{"position out of range", ean, ZPLOptions{Y: math.MaxInt}},
		{"runs off the range", ean, ZPLOptions{X: zplMaxDots - 10}},
		{"too high", must(ITF14("10614141000019", ITF14Options{Height: 20000})), ZPLOptions{}},
		{"height that overflows layout", must(ITF14("10614141000019", ITF14Options{Height: math.MaxInt})), ZPLOptions{}},
		{"bearer that overflows layout", must(ITF14("10614141000019", ITF14Options{Bearer: BearerFrame, BearerWidth: math.MaxInt / 2})), ZPLOptions{}},
		{"ITF-14 digits below the range", must(ITF14("10614141000019", ITF14Options{})), ZPLOptions{ModuleWidth: 1, Y: 31956}},
		{"UPC-E number system 1", must(UPCE("11234562")), ZPLOptions{}},
		{"data the command cannot carry", &other, ZPLOptions{}},
		{"zero Linear", &Linear{}, ZPLOptions{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := tc.l.ZPL(tc.opts); got != "" || !errors.Is(err, gs1.ErrInvalidData) {
				t.Errorf("got %q, %v; want ErrInvalidData", got, err)
			}
		})
	}
}

// TestZPLAddOn checks that an add-on is reported rather than left out of the
// printed symbol.
func TestZPLAddOn(t *testing.T) {
	for name, build := range map[string]func() (*Linear, error){
		"EAN-13": func() (*Linear, error) { return EAN13("9771234567003", WithAddOn("12")) },
		"EAN-8":  func() (*Linear, error) { return EAN8("96385074", WithAddOn("12")) },
		"UPC-A":  func() (*Linear, error) { return UPCA("036000291452", WithAddOn("52495")) },
		"UPC-E":  func() (*Linear, error) { return UPCE("0123456", WithAddOn("52495")) },
	} {
		t.Run(name, func(t *testing.T) {
			l, err := build()
			if err != nil {
				t.Fatal(err)
			}
			if got, err := l.ZPL(ZPLOptions{}); got != "" || !errors.Is(err, gs1.ErrInvalidData) {
				t.Errorf("ZPL = %q, %v; want ErrInvalidData", got, err)
			}
		})
	}
}

// TestZPLITF14Bottom checks the last placements that keep the ITF-14 digits,
// or the bearer bar when they are hidden, within the ZPL range.
func TestZPLITF14Bottom(t *testing.T) {
	l, err := ITF14("10614141000019", ITF14Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, opts := range []ZPLOptions{
		{ModuleWidth: 1, Y: 31953},
		{ModuleWidth: 1, Y: 31956, HideHRI: true},
		{ModuleWidth: 1, Y: zplMaxDots - 36, HideHRI: true},
	} {
		if _, err := l.ZPL(opts); err != nil {
			t.Errorf("ZPL(%+v): %v", opts, err)
		}
	}
	if _, err := l.ZPL(ZPLOptions{ModuleWidth: 1, Y: zplMaxDots - 35, HideHRI: true}); !errors.Is(err, gs1.ErrInvalidData) {
		t.Errorf("ZPL below the range with hidden digits: got %v, want ErrInvalidData", err)
	}
}

// TestZPLRatio25 checks that a 2.5:1 ITF-14 sends its ratio to ^BY and that
// its half-X modules map to whole dots.
func TestZPLRatio25(t *testing.T) {
	l, err := ITF14("10614141000019", ITF14Options{Ratio: Ratio2_5})
	if err != nil {
		t.Fatal(err)
	}
	got, err := l.ZPL(ZPLOptions{ModuleWidth: 4})
	want := "^FO40,8^BY4,2.5^B2N,128,N,N,N^FD10614141000019^FS\n" +
		"^FO0,0^GB562,8,8^FS\n" +
		"^FO0,136^GB562,8,8^FS\n" +
		"^FO0,148^A0N,28^FB562,1,0,C^FD10614141000019^FS\n"
	if err != nil || got != want {
		t.Errorf("ZPL = %q, %v; want %q", got, err, want)
	}
	if got, err := l.ZPL(ZPLOptions{ModuleWidth: 3}); got != "" || !errors.Is(err, gs1.ErrInvalidData) {
		t.Errorf("odd module width: got %q, %v; want ErrInvalidData", got, err)
	}
}

// TestZPLResolved prints a symbol at the size Resolve chose.
func TestZPLResolved(t *testing.T) {
	l, err := ITF14("10614141000019", ITF14Options{Ratio: Ratio2_5})
	if err != nil {
		t.Fatal(err)
	}
	s, err := l.Resolve(Physical{XDimensionMM: 0.6, DPI: 203})
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Linear.ZPL(ZPLOptions{ModuleWidth: s.DotsPerX})
	if err != nil || !strings.Contains(got, fmt.Sprintf("^BY%d,2.5^B2N,", s.DotsPerX)) {
		t.Errorf("ZPL of the resolved symbol = %q, %v", got, err)
	}
}
