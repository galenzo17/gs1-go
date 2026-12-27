// Translated from lint_couponcode.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2025 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// coupon reads the fields of a coupon code in the order of the reference,
// with p the position of the next unread digit. The data is all digits.
type coupon struct {
	data string
	p    int
}

func (c *coupon) done() bool     { return c.p == len(c.data) }
func (c *coupon) left() int      { return len(c.data) - c.p }
func (c *coupon) at(d byte) bool { return !c.done() && c.data[c.p] == d }

// missing is the reference error for a field absent at the end of the
// data: the whole data is highlighted.
func (c *coupon) missing(code Code) Result { return fail(code, 0, len(c.data)) }

// truncated is the reference error for a field cut short at p: the rest of
// the data, or the whole data when nothing is left.
func (c *coupon) truncated(code Code) Result {
	if c.done() {
		return c.missing(code)
	}
	return fail(code, c.p, c.left())
}

// skip moves past a field of n digits, or fails with code when fewer
// remain.
func (c *coupon) skip(n int, code Code) Result {
	if c.left() < n {
		return c.truncated(code)
	}
	c.p += n
	return pass()
}

// indicator reads a length indicator digit, which valid accepts, and
// checks that the field of size(digit) digits after it is complete. It
// leaves p at the start of that field and returns its length.
func (c *coupon) indicator(missing, invalid, truncated Code, valid func(byte) bool, size func(byte) int) (int, Result) {
	if c.done() {
		return 0, c.missing(missing)
	}
	d := c.data[c.p]
	if !valid(d) {
		return 0, fail(invalid, c.p, 1)
	}
	c.p++
	n := size(d)
	if c.left() < n {
		return 0, c.truncated(truncated)
	}
	return n, pass()
}

// gcp checks the n-digit GS1 Company Prefix at p and moves past it.
func (c *coupon) gcp(n int) Result {
	if r := GCPPos1(c.data[c.p : c.p+n]); r.Code != OK {
		return fail(r.Code, c.p, n)
	}
	c.p += n
	return pass()
}

func anyDigit(byte) bool        { return true }
func upToSix(d byte) bool       { return d <= '6' }
func upToSixOrNine(d byte) bool { return d <= '6' || d == '9' }
func oneToFive(d byte) bool     { return d >= '1' && d <= '5' }
func oneToSeven(d byte) bool    { return d >= '1' && d <= '7' }
func digitValue(d byte) int     { return int(d - '0') }
func sixMore(d byte) int        { return int(d-'0') + 6 }
func gcpLengthOrNone(d byte) int {
	if d == '9' {
		return 0
	}
	return sixMore(d)
}

// purchase holds the return codes for one purchase requirement of a
// coupon code.
type purchase struct {
	missingVLI, invalidLength, truncated      Code
	missingCode, invalidCode, truncatedFamily Code
	missingGCPVLI, invalidGCPLength, truncGCP Code
}

var (
	firstPurchase = purchase{
		CouponMissing1stPurchaseRequirementVLI, CouponInvalid1stPurchaseRequirementLength, CouponTruncated1stPurchaseRequirement,
		CouponMissing1stPurchaseRequirementCode, CouponInvalid1stPurchaseRequirementCode, CouponTruncated1stPurchaseFamilyCode,
		OK, OK, OK,
	}
	secondPurchase = purchase{
		CouponMissing2ndPurchaseRequirementVLI, CouponInvalid2ndPurchaseRequirementLength, CouponTruncated2ndPurchaseRequirement,
		CouponMissing2ndPurchaseRequirementCode, CouponInvalid2ndPurchaseRequirementCode, CouponTruncated2ndPurchaseFamilyCode,
		CouponMissing2ndPurchaseGCPVLI, CouponInvalid2ndPurchaseGCPLength, CouponTruncated2ndPurchaseGCP,
	}
	thirdPurchase = purchase{
		CouponMissing3rdPurchaseRequirementVLI, CouponInvalid3rdPurchaseRequirementLength, CouponTruncated3rdPurchaseRequirement,
		CouponMissing3rdPurchaseRequirementCode, CouponInvalid3rdPurchaseRequirementCode, CouponTruncated3rdPurchaseFamilyCode,
		CouponMissing3rdPurchaseGCPVLI, CouponInvalid3rdPurchaseGCPLength, CouponTruncated3rdPurchaseGCP,
	}
)

// requirement reads a purchase requirement: its length indicator and
// value, its code and its three-digit family code, then, for the second
// and third, a GS1 Company Prefix whose indicator 9 means none.
func (c *coupon) requirement(pc purchase, withGCP bool) Result {
	n, r := c.indicator(pc.missingVLI, pc.invalidLength, pc.truncated, oneToFive, digitValue)
	if r.Code != OK {
		return r
	}
	c.p += n
	if c.done() {
		return c.missing(pc.missingCode)
	}
	if d := c.data[c.p]; d > '4' && d != '9' {
		return fail(pc.invalidCode, c.p, 1)
	}
	c.p++
	if r := c.skip(3, pc.truncatedFamily); r.Code != OK || !withGCP {
		return r
	}
	if n, r = c.indicator(pc.missingGCPVLI, pc.invalidGCPLength, pc.truncGCP, upToSixOrNine, gcpLengthOrNone); r.Code != OK || n == 0 {
		return r
	}
	return c.gcp(n)
}

// CouponCode checks the structure of a North American coupon code: the
// mandatory company prefix, offer code, save value and first purchase
// requirement, then the optional fields in their order.
func CouponCode(data string) Result {
	if i := firstNonDigit(data); i >= 0 {
		return fail(NonDigitCharacter, i, 1)
	}
	c := &coupon{data: data}
	for _, step := range []func() Result{c.mandatory, c.purchases, c.dates, c.retail} {
		if r := step(); r.Code != OK {
			return r
		}
	}
	if !c.done() {
		return fail(CouponExcessData, c.p, c.left())
	}
	return pass()
}

func (c *coupon) mandatory() Result {
	n, r := c.indicator(CouponMissingGCPVLI, CouponInvalidGCPLength, CouponTruncatedGCP, upToSix, sixMore)
	if r.Code != OK {
		return r
	}
	if r := c.gcp(n); r.Code != OK {
		return r
	}
	if r := c.skip(6, CouponTruncatedOfferCode); r.Code != OK {
		return r
	}
	if n, r = c.indicator(CouponMissingSaveValueVLI, CouponInvalidSaveValueLength, CouponTruncatedSaveValue, oneToFive, digitValue); r.Code != OK {
		return r
	}
	c.p += n
	return c.requirement(firstPurchase, false)
}

// purchases reads the optional second (field 1) and third (field 2)
// purchase requirements.
func (c *coupon) purchases() Result {
	if c.at('1') {
		c.p++
		if c.done() {
			return c.missing(CouponMissingAdditionalPurchaseRulesCode)
		}
		if c.data[c.p] > '3' {
			return fail(CouponInvalidAdditionalPurchaseRulesCode, c.p, 1)
		}
		c.p++
		if r := c.requirement(secondPurchase, true); r.Code != OK {
			return r
		}
	}
	if c.at('2') {
		c.p++
		return c.requirement(thirdPurchase, true)
	}
	return pass()
}

// date checks the six-digit date after a one-digit field code and leaves p
// at its start.
func (c *coupon) date(short, invalid Code) Result {
	c.p++
	if c.left() < 6 {
		return c.truncated(short)
	}
	if YYMMDD(c.data[c.p:c.p+6]).Code != OK {
		return fail(invalid, c.p, 6)
	}
	return pass()
}

// dates reads the optional expiration (field 3) and start (field 4) dates.
func (c *coupon) dates() Result {
	expiry := ""
	if c.at('3') {
		if r := c.date(CouponTooShortForExpirationDate, CouponInvalidExipirationDate); r.Code != OK {
			return r
		}
		expiry = c.data[c.p : c.p+6]
		c.p += 6
	}
	if c.at('4') {
		if r := c.date(CouponTooShortForStartDate, CouponInvalidStartDate); r.Code != OK {
			return r
		}
		// The expiration date and its field code end just before field 4.
		if expiry != "" && c.data[c.p:c.p+6] > expiry {
			return fail(CouponExpirationBeforeStart, c.p-8, 14)
		}
		c.p += 6
	}
	return pass()
}

// retail reads the optional serial number (field 5), retailer company
// prefix or GLN (field 6) and miscellaneous elements (field 9).
func (c *coupon) retail() Result {
	if c.at('5') {
		c.p++
		n, r := c.indicator(CouponMissingSerialNumberVLI, OK, CouponTruncatedSerialNumber, anyDigit, sixMore)
		if r.Code != OK {
			return r
		}
		c.p += n
	}
	if c.at('6') {
		c.p++
		n, r := c.indicator(CouponMissingRetailerGCPOrGlnVLI, CouponInvalidRetailerGCPOrGlnLength, CouponTruncatedRetailerGCPOrGln, oneToSeven, sixMore)
		if r.Code != OK {
			return r
		}
		if r := c.gcp(n); r.Code != OK {
			return r
		}
	}
	if c.at('9') {
		return c.miscellaneous()
	}
	return pass()
}

// miscellaneous reads field 9: the save value code, the item it applies
// to, the store coupon flag and the don't multiply flag.
func (c *coupon) miscellaneous() Result {
	c.p++
	if c.done() {
		return c.missing(CouponMissingSaveValueCode)
	}
	switch c.data[c.p] {
	case '0', '1', '2', '5', '6':
	default:
		return fail(CouponInvalidSaveValueCode, c.p, 1)
	}
	c.p++
	if c.done() {
		return c.missing(CouponMissingSaveValueAppliesToItem)
	}
	if c.data[c.p] > '2' {
		return fail(CouponInvalidSaveValueAppliesToItem, c.p, 1)
	}
	c.p++
	if c.done() {
		return c.missing(CouponMissingStoreCouponFlag)
	}
	c.p++
	if c.done() {
		return c.missing(CouponMissingDontMultiplyFlag)
	}
	if d := c.data[c.p]; d != '0' && d != '1' {
		return fail(CouponInvalidDontMultiplyFlag, c.p, 1)
	}
	c.p++
	return pass()
}
