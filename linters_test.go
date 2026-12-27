package gs1

import (
	"errors"
	"testing"

	"github.com/galenzo17/gs1-go/internal/lint"
)

// TestTableLintersAreTranslated checks that every linter the AI table names
// has a translation, so that ValidateLinters skips none.
func TestTableLintersAreTranslated(t *testing.T) {
	for ai, spec := range aiTable {
		for _, c := range spec.Components {
			for _, name := range append([]string{c.Type.linter()}, c.Linters...) {
				if _, ok := lint.ByName[name]; !ok {
					t.Errorf("AI (%s): linter %s has no translation", ai, name)
				}
			}
		}
	}
}

func TestValidateLinters(t *testing.T) {
	tests := []struct {
		input, ai, linter, code string
		pos, len                int
		checkDigit              bool
	}{
		{"(11)991301", "11", "yymmd0", "GS1_LINTER_ILLEGAL_MONTH", 2, 2, false},
		{"(422)999", "422", "iso3166", "GS1_LINTER_NOT_ISO3166", 0, 3, false},
		{"(10)AB~", "10", "cset82", "GS1_LINTER_INVALID_CSET82_CHARACTER", 2, 1, false},
		{"(4321)2", "4321", "yesno", "GS1_LINTER_NOT_ZERO_OR_ONE", 0, 1, false},
		{"(8007)FR1234", "8007", "iban", "GS1_LINTER_IBAN_TOO_SHORT", 0, 6, false},
		{"(01)09501101530004", "01", "csum", "GS1_LINTER_INCORRECT_CHECK_DIGIT", 13, 1, true},
		// The offset counts from the start of the AI value, across components.
		{"(7007)211230211301", "7007", "yymmdd", "GS1_LINTER_ILLEGAL_MONTH", 8, 2, false},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if _, err := ParseWithOptions(tt.input, ParseOptions{}); err != nil {
				t.Fatalf("without ValidateLinters: %v", err)
			}
			_, err := ParseWithOptions(tt.input, ParseOptions{ValidateLinters: true})
			var le *LintError
			if !errors.As(err, &le) {
				t.Fatalf("err = %v, want a *LintError", err)
			}
			want := LintError{AI: tt.ai, Linter: tt.linter, Code: tt.code, Pos: tt.pos, Len: tt.len}
			if *le != want {
				t.Errorf("got %+v, want %+v", *le, want)
			}
			if !errors.Is(err, ErrInvalidData) {
				t.Error("errors.Is(err, ErrInvalidData) = false")
			}
			if got := errors.Is(err, ErrInvalidCheckDigit); got != tt.checkDigit {
				t.Errorf("errors.Is(err, ErrInvalidCheckDigit) = %v, want %v", got, tt.checkDigit)
			}
		})
	}
}

func TestValidateLintersAccepts(t *testing.T) {
	for _, input := range []string{
		"(01)09501101530003(17)261231(10)ABC123",
		"(00)106141412345678908",
		"(422)380(4321)1(8007)GB82WEST12345698765432",
	} {
		if _, err := ParseWithOptions(input, ParseOptions{ValidateLinters: true}); err != nil {
			t.Errorf("%s: %v", input, err)
		}
	}
}
