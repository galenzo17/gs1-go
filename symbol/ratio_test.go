package symbol

import (
	"errors"
	"strings"
	"testing"

	"github.com/galenzo17/gs1-go"
)

// TestITF14RatioGolden checks the 2.5:1 pattern against zint. zint only
// draws ITF-14 at 3:1, so its golden rows supply the sequence of narrow and
// wide elements and the test redraws them two and five modules wide.
func TestITF14RatioGolden(t *testing.T) {
	n := 0
	for _, c := range readGoldenCases(t) {
		if c.sym != "itf14" {
			continue
		}
		n++
		l, err := ITF14(withCheck(t, c.data), ITF14Options{Ratio: Ratio2_5})
		if err != nil {
			t.Fatal(err)
		}
		row := strings.TrimRight(hexModules(t, c.row), "0")
		// Wide elements first; what is left is narrow.
		want := strings.NewReplacer("111", "11111", "000", "00000", "1", "11", "0", "00").Replace(row)
		if got := modules(l); got != want {
			t.Errorf("%s\n got %s\nwant %s", c.data, got, want)
		}
	}
	if n < 10 {
		t.Fatalf("only %d ITF-14 golden cases", n)
	}
}

// TestITF14RatioLayout checks that only the wide elements change: every
// other dimension is the same number of X-dimensions at both ratios.
func TestITF14RatioLayout(t *testing.T) {
	for _, bearer := range []Bearer{BearerHorizontal, BearerFrame, BearerNone} {
		l3 := mustITF14(t, ITF14Options{Bearer: bearer})
		l := mustITF14(t, ITF14Options{Bearer: bearer, Ratio: Ratio2_5})
		if l3.ModulesPerX != 1 || l.ModulesPerX != 2 || l.Modules != 241 {
			t.Fatalf("ModulesPerX %d and %d, %d modules", l3.ModulesPerX, l.ModulesPerX, l.Modules)
		}
		if l.Height != 2*l3.Height || l.QuietLeft != 2*l3.QuietLeft || l.QuietRight != 2*l3.QuietRight ||
			l.bearer.horizontal != 2*l3.bearer.horizontal || l.bearer.vertical != 2*l3.bearer.vertical {
			t.Errorf("bearer %d: layout %+v is not twice %+v", bearer, l, l3)
		}
		w3, h3 := l3.Size(2)
		w, h := l.Size(1)
		if h != h3 || w3-w != 2*135-241 {
			t.Errorf("bearer %d: %dx%d at 2.5:1, %dx%d at 3:1", bearer, w, h, w3, h3)
		}
		checkDigitsCentered(t, l)
	}
}

// checkDigitsCentered verifies that the digits of a 2.5:1 symbol are drawn
// two modules per glyph dot and centered below the bars.
func checkDigitsCentered(t *testing.T, l *Linear) {
	t.Helper()
	x0 := l.bearer.vertical + l.QuietLeft
	w, h, rects := l.layout()
	left, right := w, 0
	for _, r := range rects {
		if r.y >= h-2*glyphHeight {
			left, right = min(left, r.x), max(right, r.x+r.w)
		}
	}
	if lead, trail := left-x0, x0+l.Modules-right; right-left < 2*90 || lead-trail > 4 || trail-lead > 4 {
		t.Errorf("digits from %d to %d of %d", left, right, w)
	}
}

func TestITF14RatioInvalid(t *testing.T) {
	if l, err := ITF14(testGTIN14, ITF14Options{Ratio: Ratio(9)}); l != nil || !errors.Is(err, gs1.ErrInvalidData) {
		t.Errorf("got %v, %v", l, err)
	}
}
