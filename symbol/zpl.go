package symbol

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/galenzo17/gs1-go"
)

// ZPLOptions places a symbol on a ZPL II label. The zero value prints at the
// label origin with two dots per module and the digits.
type ZPLOptions struct {
	// ModuleWidth is the width of a module (the X-dimension) in printer
	// dots, 1 to 10. Zero selects 2, the power-up default of the printer.
	ModuleWidth int
	// X and Y place the top-left corner of the symbol, in dots from the
	// label origin. The quiet zones and bearer bars count as part of the
	// symbol, as in Image.
	X, Y int
	// HideHRI omits the human readable digits.
	HideHRI bool
}

// Limits of the ZPL II commands, in dots.
const (
	zplDefaultModule = 2
	zplMaxModule     = 10    // ^BY module width
	zplMaxDots       = 32000 // ^FO position, ^GB side and bar code height
	zplMinFont       = 10    // ^A0 character height
)

// ZPL returns the ZPL II fields that make a Zebra printer draw the symbol
// itself, with bars that follow its dot pitch: ^BE for EAN-13, ^B8 for
// EAN-8, ^BU for UPC-A, ^B9 for UPC-E and ^B2 for ITF-14. Like
// gs1.EncodeZPL it returns only the fields; place them between ^XA and ^XZ.
//
// The printer derives the check digit of the EAN/UPC symbols from the data
// digits. It is the one already validated when the symbol was built. ^B2
// receives all fourteen digits with its own check digit turned off. Since
// ^B2 has no bearer bars they are drawn with ^GB, and the ITF-14 digits are
// a text field below them.
//
// ^B9 only supports number system 0, so a UPC-E symbol with number system 1
// returns an error wrapping gs1.ErrInvalidData, as do options out of range,
// placements that extend beyond the 32000-dot ZPL limit and symbols with an
// add-on, which these commands do not draw.
//
// A 2.5:1 ITF-14 needs an even module width, so that its wide bars are whole
// dots. To print a symbol at the size Linear.Resolve chose, call ZPL on
// Sized.Linear with Sized.DotsPerX as the module width.
//
// The ^BY command in the result also sets the module width and ratio for
// every later bar code field on the label. A field placed after this one
// that relies on the printer default, such as a GS1-128 ^BC from
// gs1.EncodeZPL, must set its own ^BY.
func (l *Linear) ZPL(opts ZPLOptions) (string, error) {
	w := opts.ModuleWidth
	if w == 0 {
		w = zplDefaultModule
	}
	width, d, err := l.zplCheck(opts, w)
	if err != nil {
		return "", err
	}
	font := max(glyphHeight*w, zplMinFont)
	command, data, err := l.zplField()
	if err != nil {
		return "", err
	}

	var b strings.Builder
	x := opts.X + (l.bearer.vertical+l.QuietLeft)*d
	y := opts.Y + l.bearer.horizontal*d
	hri := zplFlag(!opts.HideHRI)
	if l.Symbology != "ITF-14" {
		fmt.Fprintf(&b, "^FO%d,%d^BY%d^%sN,%d,%s,N^FD%s^FS\n", x, y, w, command, l.Height*d, hri, data)
		return b.String(), nil
	}
	fmt.Fprintf(&b, "^FO%d,%d^BY%d,%s^%sN,%d,N,N,N^FD%s^FS\n", x, y, w, l.zplRatio(), command, l.Height*d, data)
	l.zplBearer(&b, opts.X, opts.Y, width*d, d)
	if !opts.HideHRI {
		textY := opts.Y + l.zplTextRow()*d
		fmt.Fprintf(&b, "^FO%d,%d^A0N,%d^FB%d,1,0,C^FD%s^FS\n", opts.X, textY, font, width*d, l.hri)
	}
	return b.String(), nil
}

// zplCheck validates the options. It returns the symbol width in modules and
// the width of a module in dots: the module width of the options, or half of
// it for a 2.5:1 ITF-14, whose modules are half an X-dimension.
func (l *Linear) zplCheck(opts ZPLOptions, w int) (width, d int, err error) {
	if w < 1 || w > zplMaxModule {
		return 0, 0, fmt.Errorf("%w: ZPL module width must be 1 to %d dots, got %d", gs1.ErrInvalidData, zplMaxModule, w)
	}
	unit := max(l.ModulesPerX, 1)
	if w%unit != 0 {
		return 0, 0, fmt.Errorf("%w: a 2.5:1 ITF-14 needs an even ZPL module width, got %d", gs1.ErrInvalidData, w)
	}
	if opts.X < 0 || opts.X > zplMaxDots || opts.Y < 0 || opts.Y > zplMaxDots {
		return 0, 0, fmt.Errorf("%w: ZPL position %d,%d is outside 0 to %d dots", gs1.ErrInvalidData, opts.X, opts.Y, zplMaxDots)
	}
	d = w / unit
	width, err = l.zplFit(opts, d, max(glyphHeight*w, zplMinFont))
	return width, d, err
}

// zplFit returns the symbol width in modules, or an error if a field ZPL
// emits would extend beyond the 32000-dot range of the printer. Modules are
// d dots wide and the ITF-14 digits font dots high.
func (l *Linear) zplFit(opts ZPLOptions, d, font int) (int, error) {
	tooLarge := fmt.Errorf("%w: ZPL symbol extends beyond %d dots", gs1.ErrInvalidData, zplMaxDots)
	// No dimension alone may exceed the limit, so that the sums in layout
	// and below cannot overflow.
	bh := l.bearer.horizontal
	if l.Height > zplMaxDots || bh > zplMaxDots || l.bearer.vertical > zplMaxDots {
		return 0, tooLarge
	}
	width, height, _ := l.layout()
	itf := l.Symbology == "ITF-14"
	if itf {
		// The digits are a ZPL text field with a minimum font height, not
		// the glyphs of layout.
		height = 2*bh + l.Height
	}
	// Compared in modules, so that no product can overflow.
	if width > (zplMaxDots-opts.X)/d || height > (zplMaxDots-opts.Y)/d {
		return 0, tooLarge
	}
	if itf && !opts.HideHRI && opts.Y+l.zplTextRow()*d > zplMaxDots-font {
		return 0, tooLarge
	}
	return width, nil
}

// zplRatio returns the wide-to-narrow ratio of an ITF-14 for ^BY.
func (l *Linear) zplRatio() string {
	if l.ModulesPerX == 2 {
		return "2.5"
	}
	return strconv.Itoa(itf14Wide)
}

// zplTextRow returns the top row of the ITF-14 digits, in modules from the
// top of the symbol, where layout draws them.
func (l *Linear) zplTextRow() int {
	if len(l.text) == 0 {
		return 2*l.bearer.horizontal + l.Height + hriGap
	}
	return l.bearer.horizontal + l.text[0].y
}

// zplBearer draws the bearer bars at (x, y): two solid bars, or a box whose
// border is the frame. Modules are d dots wide.
func (l *Linear) zplBearer(b *strings.Builder, x, y, width, d int) {
	t := l.bearer.horizontal * d
	if t == 0 {
		return
	}
	bottom := y + t + l.Height*d
	if l.bearer.vertical > 0 {
		fmt.Fprintf(b, "^FO%d,%d^GB%d,%d,%d^FS\n", x, y, width, bottom+t-y, t)
		return
	}
	fmt.Fprintf(b, "^FO%d,%d^GB%d,%d,%d^FS\n", x, y, width, t, t)
	fmt.Fprintf(b, "^FO%d,%d^GB%d,%d,%d^FS\n", x, bottom, width, t, t)
}

// zplField returns the native command of the symbology and its ^FD data.
func (l *Linear) zplField() (command, data string, err error) {
	var digits int
	switch l.Symbology {
	case "EAN-13":
		command, digits = "BE", 13
	case "EAN-8":
		command, digits = "B8", 8
	case "UPC-A":
		command, digits = "BU", 12
	case "UPC-E":
		command, digits = "B9", 8
	case "ITF-14":
		command, digits = "B2", 14
	}
	// A symbol that carries anything else must not print without it.
	if command == "" || len(l.hri) != digits {
		return "", "", fmt.Errorf("%w: no ZPL command draws %s %q", gs1.ErrInvalidData, l.Symbology, l.hri)
	}
	switch command {
	case "B2":
		return command, l.hri, nil
	case "B9":
		if l.hri[0] != '0' {
			return "", "", fmt.Errorf("%w: ZPL ^B9 only prints UPC-E number system 0, got %c", gs1.ErrInvalidData, l.hri[0])
		}
		// ^B9 takes the manufacturer and product codes of the UPC-A and
		// suppresses the zeros itself.
		return command, expandUPCE('0', l.hri[1:7])[1:11], nil
	}
	return command, l.hri[:digits-1], nil
}

func zplFlag(on bool) string {
	if on {
		return "Y"
	}
	return "N"
}
