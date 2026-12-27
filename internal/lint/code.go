// Code generated from gs1syntaxdictionary.h of the GS1 Barcode Syntax
// Dictionary by a one-off script; TestLintCodesMatchHeader keeps it in step.
// Copyright (c) 2022-2025 GS1 AISBL. Licensed under the Apache License,
// Version 2.0; see LICENSE in this directory.

package lint

// Code is a linter return code. The values and their order are those of
// gs1_lint_err_t in the reference header.
type Code int

// Linter return codes, with the descriptions of the reference header.
const (
	OK                                        Code = iota // No issues were detected by the linter.
	NonDigitCharacter                                     // A non-digit character was found where a digit is expected.
	InvalidCSET82Character                                // A non-CSET 82 character was found where a CSET 82 character is expected.
	InvalidCSET39Character                                // A non-CSET 39 character was found where a CSET 39 character is expected.
	InvalidCSET32Character                                // A non-CSET 32 character was found where a CSET 32 character is expected.
	IncorrectCheckDigit                                   // The numeric check digit is incorrect.
	TooShortForCheckDigit                                 // The component is too short to perform a numeric check digit calculation.
	IncorrectCheckPair                                    // The alphanumeric check-character pair are incorrect.
	TooShortForCheckPair                                  // The component is too short to perform an alphanumeric check character pair calculation.
	TooLongForCheckPairImplementation                     // The component is too long to perform an alphanumeric check character pair calculation.
	GCPDatasourceOffline                                  // The data source for GCP lookups is offline.
	Unused6                                               // Unused by the reference.
	InvalidGCPPrefix                                      // The GS1 Company Prefix is invalid.
	ImporterIdxMustBeOneCharacter                         // The Importer Index must be a single character.
	InvalidImportIdxCharacter                             // The Importer Index is an invalid character.
	IllegalZeroValue                                      // A non-zero value is required.
	NotZero                                               // A zero value is required.
	IllegalZeroPrefix                                     // A zero prefix is not permitted.
	NotZeroOrOne                                          // A "0" or "1" is required.
	InvalidWindingDirection                               // The winding direction must be either "0", "1" or "9".
	NotISO3166                                            // A valid ISO 3166 three-digit country code is required.
	NotISO3166Or999                                       // A valid ISO 3166 three-digit country code or "999" is required.
	NotISO3166Alpha2                                      // A valid ISO 3166 two-character country code is required.
	NotISO4217                                            // A valid ISO 4217 three-digit currency code is required.
	IBANTooShort                                          // The IBAN is too short.
	InvalidIBANCharacter                                  // The IBAN contains an invalid character.
	IllegalIBANCountryCode                                // The IBAN must start with a valid ISO 3166 two-character country code.
	IncorrectIBANChecksum                                 // The IBAN is invalid since the check characters are incorrect.
	DateTooShort                                          // The date is too short for YYMMDD format.
	DateTooLong                                           // The date is too long for YYMMDD format.
	Unused2                                               // Unused by the reference.
	Unused3                                               // Unused by the reference.
	Unused5                                               // Unused by the reference.
	HourWithMinuteTooShort                                // The hour with minute is too short for HHMI format.
	HourWithMinuteTooLong                                 // The hour with minute is too long for HHMI format.
	Unused4                                               // Unused by the reference.
	IllegalMonth                                          // The date contains an illegal month of the year.
	IllegalDay                                            // The date contains an illegal day of the month.
	IllegalHour                                           // The time contains an illegal hour.
	IllegalMinute                                         // The time contains an illegal minute.
	IllegalSecond                                         // The time contains an illegal seconds.
	InvalidLengthForPieceOfTotal                          // The piece with total must have an even length, having equal-length components.
	ZeroPieceNumber                                       // The piece number must not have a value of zero.
	ZeroTotalPieces                                       // The piece total must not have a value of zero.
	PieceNumberExceedsTotal                               // The piece number must not exceed the piece total.
	InvalidPercentSequence                                // The input contains an invalid percent hex-encoding "%hh" sequence.
	CouponMissingFormatCode                               // The coupon's Format Code is missing.
	CouponInvalidFormatCode                               // The coupon's Format Code must be "0" or "1".
	CouponMissingFunderVLI                                // The coupon's Funder VLI is missing.
	CouponInvalidFunderLength                             // The coupon's Funder VLI must be "0" to "6".
	CouponTruncatedFunder                                 // The coupon's Funder is shorter than what is indicated by its VLI.
	CouponTruncatedOfferCode                              // The coupon's Offer Code is shorter than the required six digits.
	CouponMissingSerialNumberVLI                          // The coupon's Serial Number VLI is missing.
	CouponTruncatedSerialNumber                           // The coupon's Serial Number is shorter than what is indicated by its VLI.
	CouponMissingGCPVLI                                   // The coupon's primary GS1 Company Prefix VLI is missing.
	CouponInvalidGCPLength                                // The coupon's primary GS1 Company Prefix VLI must be "0" to "6".
	CouponTruncatedGCP                                    // The coupon's primary GS1 Company Prefix is shorter than what is indicated by its VLI.
	CouponMissingSaveValueVLI                             // The coupon's Save Value VLI is missing.
	CouponInvalidSaveValueLength                          // The coupon's Save Value VLI must be "1" to "5".
	CouponTruncatedSaveValue                              // The coupon's Save Value is shorter than what is indicated by its VLI.
	CouponMissing1stPurchaseRequirementVLI                // The coupon's primary purchase Requirement VLI is missing.
	CouponInvalid1stPurchaseRequirementLength             // The coupon's primary purchase Requirement VLI must be "1" to "5".
	CouponTruncated1stPurchaseRequirement                 // The coupon's primary purchase Requirement is shorter than what is indicated by its VLI.
	CouponMissing1stPurchaseRequirementCode               // The coupon's primary purchase Requirement Code is missing.
	CouponInvalid1stPurchaseRequirementCode               // The coupon's primary purchase Requirement Code must be "0" to "4" or "9".
	CouponTruncated1stPurchaseFamilyCode                  // The coupon's primary purchase Family Code is shorter than the required three digits.
	CouponMissingAdditionalPurchaseRulesCode              // The coupon's Additional Purchase Rules Code is missing.
	CouponInvalidAdditionalPurchaseRulesCode              // The coupon's Additional Purchase Rules Code must be "0" to "3".
	CouponMissing2ndPurchaseRequirementVLI                // The coupon's second purchase Requirement VLI is missing.
	CouponInvalid2ndPurchaseRequirementLength             // The coupon's second purchase Requirement VLI must be "1" to "5".
	CouponTruncated2ndPurchaseRequirement                 // The coupon's second purchase Requirement is shorter than what is indicated by its VLI.
	CouponMissing2ndPurchaseRequirementCode               // The coupon's second purchase Requirement Code is missing.
	CouponInvalid2ndPurchaseRequirementCode               // The coupon's second purchase Requirement Code must be "0" to "4" or "9".
	CouponTruncated2ndPurchaseFamilyCode                  // The coupon's second purchase Family Code is shorter than the required three digits.
	CouponMissing2ndPurchaseGCPVLI                        // The coupon's second purchase GS1 Company Prefix VLI is missing.
	CouponInvalid2ndPurchaseGCPLength                     // The coupon's second purchase GS1 Company Prefix VLI must be "0" to "6" or "9".
	CouponTruncated2ndPurchaseGCP                         // The coupon's second purchase GS1 Company Prefix is shorter than what is indicated by its VLI.
	CouponMissing3rdPurchaseRequirementVLI                // The coupon's third purchase Requirement VLI is missing.
	CouponInvalid3rdPurchaseRequirementLength             // The coupon's third purchase Requirement VLI must be "1" to "5".
	CouponTruncated3rdPurchaseRequirement                 // The coupon's third purchase Requirement is shorter than what is indicated by its VLI.
	CouponMissing3rdPurchaseRequirementCode               // The coupon's third purchase Requirement Code is missing.
	CouponInvalid3rdPurchaseRequirementCode               // The coupon's third purchase Requirement Code must be "0" to "4" or "9".
	CouponTruncated3rdPurchaseFamilyCode                  // The coupon's third purchase Family Code is shorter than the required three digits.
	CouponMissing3rdPurchaseGCPVLI                        // The coupon's third purchase GS1 Company Prefix VLI is missing.
	CouponInvalid3rdPurchaseGCPLength                     // The coupon's third purchase GS1 Company Prefix VLI must be "0" to "6" or "9".
	CouponTruncated3rdPurchaseGCP                         // The coupon's third purchase GS1 Company Prefix is shorter than what is indicated by its VLI.
	CouponTooShortForExpirationDate                       // The coupon's expiration date is too short for YYMMDD format.
	CouponInvalidExipirationDate                          // The coupon's expiration date is invalid.
	CouponTooShortForStartDate                            // The coupon's start date is too short to YYMMDD format.
	CouponInvalidStartDate                                // The coupon's start date is invalid.
	CouponExpirationBeforeStart                           // The coupon's expiration date precede the start date.
	CouponMissingRetailerGCPOrGlnVLI                      // The coupon's Retailer GCP/GLN VLI is missing.
	CouponInvalidRetailerGCPOrGlnLength                   // The coupon's Retailer GCP/GLN VLI must be "1" to "7".
	CouponTruncatedRetailerGCPOrGln                       // The coupon's Retailer GCP/GLN is shorter than what is indicated by its VLI.
	CouponMissingSaveValueCode                            // The coupon's Save Value Code is missing.
	CouponInvalidSaveValueCode                            // The coupon's Save Value Code must be "0", "1", "2", "5" or "6".
	CouponMissingSaveValueAppliesToItem                   // The coupon's Save Value Applies to Item is missing.
	CouponInvalidSaveValueAppliesToItem                   // The coupon's Save Value Applies to Item must be "0" to "2".
	CouponMissingStoreCouponFlag                          // The coupon's Store Coupon Flag is missing.
	CouponMissingDontMultiplyFlag                         // The coupon's Don't Multiply Flag is missing.
	CouponInvalidDontMultiplyFlag                         // The coupon's Don't Multiply Flag must be "0" or "1".
	CouponExcessData                                      // The coupon contains excess data after the recognized optional fields.
	Unused1                                               // Unused by the reference.
	InvalidLatitude                                       // The latitude is outside of the range "0000000000" to "1800000000".
	InvalidLongitude                                      // The longitude is outside of the range "0000000000" to "3600000000".
	InvalidMediaType                                      // A valid AIDC media type is required.
	LatitudeInvalidLength                                 // The latitude value must be 10 digits.
	LongitudeInvalidLength                                // The longitude value must be 10 digits.
	InvalidCSET64Character                                // A non-CSET 64 character was found where a CSET 64 character is expected.
	InvalidCSET64Padding                                  // Incorrect number of CSET 64 pad characters.
	NotHyphen                                             // Only hyphens are permitted.
	InvalidBiologicalSexCode                              // A valid ISO/IEC 5218 biological sex code required.
	PositionInSequenceMalformed                           // The data must have the format "<pos>/<end>".
	PositionExceedsEnd                                    // The position number must not exceed the end number.
	RequiresNonDigitCharacter                             // A non-digit character is required
	HourTooShort                                          // The hour is too short for HH format.
	HourTooLong                                           // The hour is too long for HH format.
	MinuteTooShort                                        // The minute is too short for MI format.
	MinuteTooLong                                         // The minute is too long for MI format.
	SecondTooShort                                        // The second is too short for SS format.
	SecondTooLong                                         // The second is too long for SS format.
	InvalidPackageType                                    // A valid PackageTypeCode is required.
	TooShortForGCP                                        // The component is shorter than the minimum length GS1 Company Prefix.
	IBANTooLong                                           // The IBAN is too long.

	numCodes // __GS1_LINTER_NUM_ERRS
)

var codeNames = [numCodes]string{
	"GS1_LINTER_OK",
	"GS1_LINTER_NON_DIGIT_CHARACTER",
	"GS1_LINTER_INVALID_CSET82_CHARACTER",
	"GS1_LINTER_INVALID_CSET39_CHARACTER",
	"GS1_LINTER_INVALID_CSET32_CHARACTER",
	"GS1_LINTER_INCORRECT_CHECK_DIGIT",
	"GS1_LINTER_TOO_SHORT_FOR_CHECK_DIGIT",
	"GS1_LINTER_INCORRECT_CHECK_PAIR",
	"GS1_LINTER_TOO_SHORT_FOR_CHECK_PAIR",
	"GS1_LINTER_TOO_LONG_FOR_CHECK_PAIR_IMPLEMENTATION",
	"GS1_LINTER_GCP_DATASOURCE_OFFLINE",
	"GS1_LINTER_UNUSED_6",
	"GS1_LINTER_INVALID_GCP_PREFIX",
	"GS1_LINTER_IMPORTER_IDX_MUST_BE_ONE_CHARACTER",
	"GS1_LINTER_INVALID_IMPORT_IDX_CHARACTER",
	"GS1_LINTER_ILLEGAL_ZERO_VALUE",
	"GS1_LINTER_NOT_ZERO",
	"GS1_LINTER_ILLEGAL_ZERO_PREFIX",
	"GS1_LINTER_NOT_ZERO_OR_ONE",
	"GS1_LINTER_INVALID_WINDING_DIRECTION",
	"GS1_LINTER_NOT_ISO3166",
	"GS1_LINTER_NOT_ISO3166_OR_999",
	"GS1_LINTER_NOT_ISO3166_ALPHA2",
	"GS1_LINTER_NOT_ISO4217",
	"GS1_LINTER_IBAN_TOO_SHORT",
	"GS1_LINTER_INVALID_IBAN_CHARACTER",
	"GS1_LINTER_ILLEGAL_IBAN_COUNTRY_CODE",
	"GS1_LINTER_INCORRECT_IBAN_CHECKSUM",
	"GS1_LINTER_DATE_TOO_SHORT",
	"GS1_LINTER_DATE_TOO_LONG",
	"GS1_LINTER_UNUSED_2",
	"GS1_LINTER_UNUSED_3",
	"GS1_LINTER_UNUSED_5",
	"GS1_LINTER_HOUR_WITH_MINUTE_TOO_SHORT",
	"GS1_LINTER_HOUR_WITH_MINUTE_TOO_LONG",
	"GS1_LINTER_UNUSED_4",
	"GS1_LINTER_ILLEGAL_MONTH",
	"GS1_LINTER_ILLEGAL_DAY",
	"GS1_LINTER_ILLEGAL_HOUR",
	"GS1_LINTER_ILLEGAL_MINUTE",
	"GS1_LINTER_ILLEGAL_SECOND",
	"GS1_LINTER_INVALID_LENGTH_FOR_PIECE_OF_TOTAL",
	"GS1_LINTER_ZERO_PIECE_NUMBER",
	"GS1_LINTER_ZERO_TOTAL_PIECES",
	"GS1_LINTER_PIECE_NUMBER_EXCEEDS_TOTAL",
	"GS1_LINTER_INVALID_PERCENT_SEQUENCE",
	"GS1_LINTER_COUPON_MISSING_FORMAT_CODE",
	"GS1_LINTER_COUPON_INVALID_FORMAT_CODE",
	"GS1_LINTER_COUPON_MISSING_FUNDER_VLI",
	"GS1_LINTER_COUPON_INVALID_FUNDER_LENGTH",
	"GS1_LINTER_COUPON_TRUNCATED_FUNDER",
	"GS1_LINTER_COUPON_TRUNCATED_OFFER_CODE",
	"GS1_LINTER_COUPON_MISSING_SERIAL_NUMBER_VLI",
	"GS1_LINTER_COUPON_TRUNCATED_SERIAL_NUMBER",
	"GS1_LINTER_COUPON_MISSING_GCP_VLI",
	"GS1_LINTER_COUPON_INVALID_GCP_LENGTH",
	"GS1_LINTER_COUPON_TRUNCATED_GCP",
	"GS1_LINTER_COUPON_MISSING_SAVE_VALUE_VLI",
	"GS1_LINTER_COUPON_INVALID_SAVE_VALUE_LENGTH",
	"GS1_LINTER_COUPON_TRUNCATED_SAVE_VALUE",
	"GS1_LINTER_COUPON_MISSING_1ST_PURCHASE_REQUIREMENT_VLI",
	"GS1_LINTER_COUPON_INVALID_1ST_PURCHASE_REQUIREMENT_LENGTH",
	"GS1_LINTER_COUPON_TRUNCATED_1ST_PURCHASE_REQUIREMENT",
	"GS1_LINTER_COUPON_MISSING_1ST_PURCHASE_REQUIREMENT_CODE",
	"GS1_LINTER_COUPON_INVALID_1ST_PURCHASE_REQUIREMENT_CODE",
	"GS1_LINTER_COUPON_TRUNCATED_1ST_PURCHASE_FAMILY_CODE",
	"GS1_LINTER_COUPON_MISSING_ADDITIONAL_PURCHASE_RULES_CODE",
	"GS1_LINTER_COUPON_INVALID_ADDITIONAL_PURCHASE_RULES_CODE",
	"GS1_LINTER_COUPON_MISSING_2ND_PURCHASE_REQUIREMENT_VLI",
	"GS1_LINTER_COUPON_INVALID_2ND_PURCHASE_REQUIREMENT_LENGTH",
	"GS1_LINTER_COUPON_TRUNCATED_2ND_PURCHASE_REQUIREMENT",
	"GS1_LINTER_COUPON_MISSING_2ND_PURCHASE_REQUIREMENT_CODE",
	"GS1_LINTER_COUPON_INVALID_2ND_PURCHASE_REQUIREMENT_CODE",
	"GS1_LINTER_COUPON_TRUNCATED_2ND_PURCHASE_FAMILY_CODE",
	"GS1_LINTER_COUPON_MISSING_2ND_PURCHASE_GCP_VLI",
	"GS1_LINTER_COUPON_INVALID_2ND_PURCHASE_GCP_LENGTH",
	"GS1_LINTER_COUPON_TRUNCATED_2ND_PURCHASE_GCP",
	"GS1_LINTER_COUPON_MISSING_3RD_PURCHASE_REQUIREMENT_VLI",
	"GS1_LINTER_COUPON_INVALID_3RD_PURCHASE_REQUIREMENT_LENGTH",
	"GS1_LINTER_COUPON_TRUNCATED_3RD_PURCHASE_REQUIREMENT",
	"GS1_LINTER_COUPON_MISSING_3RD_PURCHASE_REQUIREMENT_CODE",
	"GS1_LINTER_COUPON_INVALID_3RD_PURCHASE_REQUIREMENT_CODE",
	"GS1_LINTER_COUPON_TRUNCATED_3RD_PURCHASE_FAMILY_CODE",
	"GS1_LINTER_COUPON_MISSING_3RD_PURCHASE_GCP_VLI",
	"GS1_LINTER_COUPON_INVALID_3RD_PURCHASE_GCP_LENGTH",
	"GS1_LINTER_COUPON_TRUNCATED_3RD_PURCHASE_GCP",
	"GS1_LINTER_COUPON_TOO_SHORT_FOR_EXPIRATION_DATE",
	"GS1_LINTER_COUPON_INVALID_EXIPIRATION_DATE",
	"GS1_LINTER_COUPON_TOO_SHORT_FOR_START_DATE",
	"GS1_LINTER_COUPON_INVALID_START_DATE",
	"GS1_LINTER_COUPON_EXPIRATION_BEFORE_START",
	"GS1_LINTER_COUPON_MISSING_RETAILER_GCP_OR_GLN_VLI",
	"GS1_LINTER_COUPON_INVALID_RETAILER_GCP_OR_GLN_LENGTH",
	"GS1_LINTER_COUPON_TRUNCATED_RETAILER_GCP_OR_GLN",
	"GS1_LINTER_COUPON_MISSING_SAVE_VALUE_CODE",
	"GS1_LINTER_COUPON_INVALID_SAVE_VALUE_CODE",
	"GS1_LINTER_COUPON_MISSING_SAVE_VALUE_APPLIES_TO_ITEM",
	"GS1_LINTER_COUPON_INVALID_SAVE_VALUE_APPLIES_TO_ITEM",
	"GS1_LINTER_COUPON_MISSING_STORE_COUPON_FLAG",
	"GS1_LINTER_COUPON_MISSING_DONT_MULTIPLY_FLAG",
	"GS1_LINTER_COUPON_INVALID_DONT_MULTIPLY_FLAG",
	"GS1_LINTER_COUPON_EXCESS_DATA",
	"GS1_LINTER_UNUSED_1",
	"GS1_LINTER_INVALID_LATITUDE",
	"GS1_LINTER_INVALID_LONGITUDE",
	"GS1_LINTER_INVALID_MEDIA_TYPE",
	"GS1_LINTER_LATITUDE_INVALID_LENGTH",
	"GS1_LINTER_LONGITUDE_INVALID_LENGTH",
	"GS1_LINTER_INVALID_CSET64_CHARACTER",
	"GS1_LINTER_INVALID_CSET64_PADDING",
	"GS1_LINTER_NOT_HYPHEN",
	"GS1_LINTER_INVALID_BIOLOGICAL_SEX_CODE",
	"GS1_LINTER_POSITION_IN_SEQUENCE_MALFORMED",
	"GS1_LINTER_POSITION_EXCEEDS_END",
	"GS1_LINTER_REQUIRES_NON_DIGIT_CHARACTER",
	"GS1_LINTER_HOUR_TOO_SHORT",
	"GS1_LINTER_HOUR_TOO_LONG",
	"GS1_LINTER_MINUTE_TOO_SHORT",
	"GS1_LINTER_MINUTE_TOO_LONG",
	"GS1_LINTER_SECOND_TOO_SHORT",
	"GS1_LINTER_SECOND_TOO_LONG",
	"GS1_LINTER_INVALID_PACKAGE_TYPE",
	"GS1_LINTER_TOO_SHORT_FOR_GCP",
	"GS1_LINTER_IBAN_TOO_LONG",
}

// String returns the reference name of the code, such as
// "GS1_LINTER_ILLEGAL_HOUR".
func (c Code) String() string {
	if c < 0 || c >= numCodes {
		return "GS1_LINTER_UNKNOWN"
	}
	return codeNames[c]
}
