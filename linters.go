package gs1

import (
	"fmt"

	"github.com/galenzo17/gs1-go/internal/lint"
)

// LintError reports AI data that a linter of the GS1 Barcode Syntax
// Dictionary rejects when ParseOptions.ValidateLinters is set. It matches
// ErrInvalidData with errors.Is, and also ErrInvalidCheckDigit when a check
// digit or a check character pair is wrong.
type LintError struct {
	AI     string // the Application Identifier
	Linter string // the dictionary name of the linter, such as "yymmd0"
	Code   string // the reference return code, such as "GS1_LINTER_ILLEGAL_MONTH"
	Pos    int    // byte offset of the rejected data within the AI value
	Len    int    // length of the rejected data
}

func (e *LintError) Error() string {
	return fmt.Sprintf("%v: AI (%s) fails linter %s: %s at offset %d",
		ErrInvalidData, e.AI, e.Linter, e.Code, e.Pos)
}

// Unwrap returns ErrInvalidData, and ErrInvalidCheckDigit for a wrong check
// digit or check character pair.
func (e *LintError) Unwrap() []error {
	switch e.Code {
	case lint.IncorrectCheckDigit.String(), lint.IncorrectCheckPair.String():
		return []error{ErrInvalidData, ErrInvalidCheckDigit}
	}
	return []error{ErrInvalidData}
}

// applyLinter runs the named dictionary linter on one component of an AI
// value, which starts at offset within the value.
func applyLinter(ai, name, component string, offset int) error {
	fn, ok := lint.ByName[name]
	if !ok {
		// TestTableLintersAreTranslated keeps every name in the table
		// translated.
		return nil
	}
	if r := fn(component); r.Code != lint.OK {
		return &LintError{AI: ai, Linter: name, Code: r.Code.String(), Pos: offset + r.Pos, Len: r.Len}
	}
	return nil
}

// linter returns the dictionary linter for the character set of a
// component type.
func (t dataType) linter() string {
	switch t {
	case dataNumeric:
		return "csetnumeric"
	case dataCSET39:
		return "cset39"
	case dataBase64URL:
		return "cset64"
	}
	return "cset82"
}
