// Translated from lint_couponposoffer.c of the GS1 Barcode Syntax Dictionary.
// Copyright (c) 2022-2024 GS1 AISBL; Go translation Copyright (c) 2026
// Agustín Bereciartúa Castillo. Licensed under the Apache License, Version
// 2.0; see LICENSE in this directory.

package lint

// CouponPosOffer checks the structure of a positive offer file coupon
// code: format code, funder company prefix, offer code and serial number.
// It reads the fields with the coupon cursor of CouponCode.
func CouponPosOffer(data string) Result {
	if i := firstNonDigit(data); i >= 0 {
		return fail(NonDigitCharacter, i, 1)
	}
	c := &coupon{data: data}
	if c.done() {
		return c.missing(CouponMissingFormatCode)
	}
	if !c.at('0') && !c.at('1') {
		return fail(CouponInvalidFormatCode, c.p, 1)
	}
	c.p++
	n, r := c.indicator(CouponMissingFunderVLI, CouponInvalidFunderLength, CouponTruncatedFunder, upToSix, sixMore)
	if r.Code != OK {
		return r
	}
	c.p += n
	if r := c.skip(6, CouponTruncatedOfferCode); r.Code != OK {
		return r
	}
	if n, r = c.indicator(CouponMissingSerialNumberVLI, OK, CouponTruncatedSerialNumber, anyDigit, sixMore); r.Code != OK {
		return r
	}
	c.p += n
	if !c.done() {
		return fail(CouponExcessData, c.p, c.left())
	}
	return pass()
}
