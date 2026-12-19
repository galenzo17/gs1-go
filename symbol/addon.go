package symbol

import (
	"fmt"

	"github.com/galenzo17/gs1-go"
)

// EANOption configures an EAN-13, EAN-8, UPC-A or UPC-E symbol.
// Use WithAddOn to attach a supplement.
type EANOption struct{ addOn string }

// WithAddOn appends two or five ASCII digits to an EAN/UPC symbol. Leading
// zeros are significant. A symbol may carry one add-on. GS1 specifies add-ons
// for EAN-13, UPC-A and UPC-E. EAN-8 is supported for compatibility with Zint.
func WithAddOn(digits string) EANOption { return EANOption{addOn: digits} }

// Five-digit add-on number sets, by the weighted check value (GS1 General
// Specifications, table 5-9). A set bit selects set B, most significant first.
var addOn5Parity = [10]uint8{
	0b11000, 0b10100, 0b10010, 0b10001, 0b01100,
	0b00110, 0b00011, 0b01010, 0b01001, 0b00101,
}

func (l *Linear) withOptions(opts []EANOption) (*Linear, error) {
	if len(opts) == 0 {
		return l, nil
	}
	if len(opts) != 1 {
		return nil, fmt.Errorf("%w: %s accepts one add-on", gs1.ErrInvalidData, l.Symbology)
	}
	digits := opts[0].addOn
	if len(digits) != 2 && len(digits) != 5 {
		return nil, fmt.Errorf("%w: add-on requires 2 or 5 digits, got %d", gs1.ErrInvalidData, len(digits))
	}
	if err := checkDigits("add-on", digits); err != nil {
		return nil, err
	}
	var parity uint8
	if len(digits) == 2 {
		parity = (10*(digits[0]-'0') + (digits[1] - '0')) % 4
	} else {
		var sum int
		for i := range len(digits) {
			weight := 3
			if i%2 == 1 {
				weight = 9
			}
			sum += int(digits[i]-'0') * weight
		}
		parity = addOn5Parity[sum%10]
	}
	// The add-on clears the main symbol's quiet zone. Table 5-11 gives
	// 7–12X for EAN and 9–12X for UPC, and 5X after the add-on.
	gap := 7
	if l.Symbology == "UPC-A" || l.Symbology == "UPC-E" {
		gap = 9
	}
	l.space(gap)
	l.addOnStart = l.Modules
	l.QuietRight = 5
	l.pattern(0b1011, 4)
	for i := range len(digits) {
		if i != 0 {
			l.pattern(0b01, 2)
		}
		l.text = append(l.text, textRun{l.Modules + glyphIndent, 0, digits[i : i+1]})
		l.setAB(digits[i], parity&(1<<(len(digits)-1-i)) != 0)
	}
	l.hri += " " + digits
	return l, nil
}
