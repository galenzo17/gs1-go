package gs1

import (
	"fmt"
	"strings"
)

// KeyType identifies a family of GS1 identification keys. A value may
// satisfy the checks for more than one family; ValidateKey reports them all.
type KeyType int

const (
	// KeyUnknown is returned for lengths that no supported key family uses.
	KeyUnknown KeyType = iota
	// KeyGTIN is a Global Trade Item Number: GTIN-8, GTIN-12, GTIN-13 or GTIN-14.
	KeyGTIN
	// KeySSCC is an 18-digit Serial Shipping Container Code, AI (00).
	KeySSCC
	// KeyGLN is a 13-digit Global Location Number, AIs (410) to (417).
	KeyGLN
	// KeyGSIN is a 17-digit Global Shipment Identification Number, AI (402).
	KeyGSIN
	// KeyGSRN is an 18-digit Global Service Relation Number, AIs (8017) and (8018).
	KeyGSRN
	// KeyGMN is a Global Model Number, AI (8013).
	KeyGMN
)

// String returns the GS1 abbreviation of the key family.
func (k KeyType) String() string {
	switch k {
	case KeyGTIN:
		return "GTIN"
	case KeySSCC:
		return "SSCC"
	case KeyGLN:
		return "GLN"
	case KeyGSIN:
		return "GSIN"
	case KeyGSRN:
		return "GSRN"
	case KeyGMN:
		return "GMN"
	}
	return "unknown"
}

// ComputeCheckDigit computes the GS1 modulo-10 check digit for the data
// digits of any numeric GS1 key (GS1 General Specifications section 7.9).
// partial holds every digit except the check digit and must be between 1
// and 30 digits long. The result is returned as a byte ('0'-'9').
func ComputeCheckDigit(partial string) (byte, error) {
	if len(partial) == 0 {
		return 0, fmt.Errorf("%w: partial key must not be empty", ErrInvalidData)
	}
	return computeCheckDigit(partial)
}

// ValidateSSCC validates an 18-digit Serial Shipping Container Code,
// including its modulo-10 check digit.
func ValidateSSCC(sscc string) error {
	return validateFixedKey("SSCC", sscc, 18)
}

// ValidateGLN validates a 13-digit Global Location Number, including its
// modulo-10 check digit.
func ValidateGLN(gln string) error {
	return validateFixedKey("GLN", gln, 13)
}

// ValidateGSIN validates a 17-digit Global Shipment Identification Number,
// including its modulo-10 check digit.
func ValidateGSIN(gsin string) error {
	return validateFixedKey("GSIN", gsin, 17)
}

// ValidateGSRN validates an 18-digit Global Service Relation Number,
// including its modulo-10 check digit.
func ValidateGSRN(gsrn string) error {
	return validateFixedKey("GSRN", gsrn, 18)
}

const (
	minGMNLength = 4 + 1 + 2 // shortest GS1 Company Prefix, one model character and the pair
	maxGMNLength = 25
	cset32       = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
)

// ValidateGMN validates the GS1 check character pair of a Global Model Number
// of up to 25 characters. It checks the four leading GS1 Company Prefix
// digits, data alphabet and checksum without looking up the prefix allocation.
func ValidateGMN(value string) error {
	if len(value) < minGMNLength {
		return fmt.Errorf("%w: GMN needs a company prefix, a model reference and two check characters", ErrInvalidData)
	}
	if err := validateDigits("GS1 Company Prefix", value[:4]); err != nil {
		return err
	}
	return validateModelCheckPair(value)
}

// Both model identifier AIs specify a single X..25 component with csumalpha.
func validateModelCheckPair(value string) error {
	if len(value) > maxGMNLength {
		return fmt.Errorf("%w: check character pair field exceeds %d characters", ErrInvalidData, maxGMNLength)
	}
	return validateCheckCharacterPair(value)
}

// Successive prime weights, starting at the rightmost data character.
var checkPairWeights = [...]int{
	2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61, 67, 71,
	73, 79, 83, 89, 97, 101, 103, 107, 109, 113, 127, 131, 137, 139, 149, 151,
	157, 163, 167, 173, 179, 181, 191, 193, 197, 199, 211, 223, 227, 229, 233,
	239, 241, 251, 257, 263, 269, 271, 277, 281, 283, 293, 307, 311, 313, 317,
	331, 337, 347, 349, 353, 359, 367, 373, 379, 383, 389, 397, 401, 409, 419,
	421, 431, 433, 439, 443, 449, 457, 461, 463, 467, 479, 487, 491, 499, 503, 509,
}

// validateCheckCharacterPair implements the Syntax Dictionary's csumalpha
// linter. The data character nearest the pair takes the first prime weight.
func validateCheckCharacterPair(value string) error {
	if len(value) < 2 || len(value) > len(checkPairWeights)+2 {
		return fmt.Errorf("%w: length %d not valid for check character pair", ErrInvalidData, len(value))
	}
	data := value[:len(value)-2]
	sum := 0
	for i := 0; i < len(data); i++ {
		weight := strings.IndexByte(cset82, data[i])
		if weight < 0 {
			return fmt.Errorf("%w: byte %q at %d is not in character set 82", ErrInvalidData, data[i], i)
		}
		sum += weight * checkPairWeights[len(data)-1-i]
	}
	sum %= 1021
	first, second := cset32[sum/32], cset32[sum%32]
	if value[len(data)] != first || value[len(data)+1] != second {
		return fmt.Errorf("%w: expected check characters %c%c, got %q", ErrInvalidCheckDigit, first, second, value[len(data):])
	}
	return nil
}

// validateFixedKey enforces the length and digit constraints of a numeric
// key before checking its modulo-10 check digit. Length and data errors wrap
// ErrInvalidData; a check-digit mismatch wraps ErrInvalidCheckDigit.
func validateFixedKey(label, key string, length int) error {
	if len(key) != length {
		return fmt.Errorf("%w: %s must be %d digits, got %d", ErrInvalidData, label, length, len(key))
	}
	if err := validateDigits(label, key); err != nil {
		return err
	}
	return ValidateCheckDigit(key)
}

// KeyTypes reports the key families that a numeric string of this length
// can represent, in the order GTIN, SSCC, GLN, GSIN, GSRN. GTIN-13 and GLN
// share 13 digits, and SSCC and GSRN share 18, so those lengths yield two
// candidates. Other lengths return nil. Use ValidateKey to check the digits
// and to detect a GMN, whose length varies.
func KeyTypes(key string) []KeyType {
	switch len(key) {
	case 8, 12, 14:
		return []KeyType{KeyGTIN}
	case 13:
		return []KeyType{KeyGTIN, KeyGLN}
	case 17:
		return []KeyType{KeyGSIN}
	case 18:
		return []KeyType{KeySSCC, KeyGSRN}
	}
	return nil
}

// ValidateKey reports every supported family whose checksum matches key. A
// numeric key may satisfy both modulo-10 and GMN check character rules.
func ValidateKey(key string) ([]KeyType, error) {
	types := KeyTypes(key)
	if len(key) >= minGMNLength && len(key) <= maxGMNLength {
		if err := ValidateGMN(key); err == nil {
			if types != nil && ValidateCheckDigit(key) == nil {
				return append(types, KeyGMN), nil
			}
			return []KeyType{KeyGMN}, nil
		} else if types == nil && !isDigits(key) {
			return nil, err
		}
	}
	if types == nil {
		return nil, fmt.Errorf("%w: length %d matches no GS1 key with a valid checksum", ErrInvalidData, len(key))
	}
	if err := ValidateCheckDigit(key); err != nil {
		return nil, err
	}
	return types, nil
}

// validateElementCheckDigit checks the pair in AI 8013 or 8014 and every
// numeric key with a csum constraint in the GS1 Syntax Dictionary:
// GTIN (01, 02, 03), SSCC (00), GSIN (402), the GLN family (410-417), GSRN
// (8017, 8018), the 13-digit key of GDTI (253), GCN (255) and GRAI (8003),
// and the 14-digit GTIN prefix of ITIP (8006, 8026). Other AIs pass unchanged.
func validateElementCheckDigit(element Element) error {
	var err error
	switch element.AI {
	case "01", "02", "03":
		err = ValidateGTIN(element.Value)
	case "00":
		err = ValidateSSCC(element.Value)
	case "402":
		err = ValidateGSIN(element.Value)
	case "410", "411", "412", "413", "414", "415", "416", "417":
		err = ValidateGLN(element.Value)
	case "8013", "8014":
		err = validateModelCheckPair(element.Value)
	case "8017", "8018":
		err = ValidateGSRN(element.Value)
	case "253", "255":
		err = validateKeyPrefix(element.Value, 0, 13)
	case "8003":
		err = validateKeyPrefix(element.Value, 1, 14)
	case "8006", "8026":
		err = validateKeyPrefix(element.Value, 0, 14)
	default:
		return nil
	}
	if err != nil {
		return fmt.Errorf("AI (%s): %w", element.AI, err)
	}
	return nil
}

// validateKeyPrefix validates the check digit of the numeric key embedded in
// value[start:end]. The parser and encoder check lengths before check
// digits, so a short value here can only come from a hand-built Barcode
// passed to Validate; it is rejected rather than silently skipped.
func validateKeyPrefix(value string, start, end int) error {
	if len(value) < end {
		return fmt.Errorf("%w: key needs at least %d digits, got %d", ErrInvalidData, end, len(value))
	}
	return ValidateCheckDigit(value[start:end])
}
