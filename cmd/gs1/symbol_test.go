package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/galenzo17/gs1-go/symbol"
)

// mustLinear returns a function that unwraps a symbol constructor's result.
func mustLinear(t *testing.T) func(*symbol.Linear, error) *symbol.Linear {
	return func(l *symbol.Linear, err error) *symbol.Linear {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
}

func TestSymbolStdout(t *testing.T) {
	must := mustLinear(t)
	frame := symbol.ITF14Options{Bearer: symbol.BearerFrame}
	none := symbol.ITF14Options{Bearer: symbol.BearerNone}
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"ean13", []string{"ean13", "4006381333931"}, must(symbol.EAN13("4006381333931")).SVG(defaultScale)},
		{"ean8", []string{"ean8", "-scale", "3", "96385074"}, must(symbol.EAN8("96385074")).SVG(3)},
		{"upca", []string{"upca", "036000291452", "-scale=1"}, must(symbol.UPCA("036000291452")).SVG(1)},
		{"upce six digits", []string{"upce", "123456"}, must(symbol.UPCE("123456")).SVG(defaultScale)},
		{"upce number system 1", []string{"upce", "11234562"}, must(symbol.UPCE("11234562")).SVG(defaultScale)},
		{"itf14", []string{"itf14", "10614141000019"}, must(symbol.ITF14("10614141000019", symbol.ITF14Options{})).SVG(defaultScale)},
		{"itf14 frame", []string{"itf14", "-bearer", "frame", "10614141000019", "-scale", "2"}, must(symbol.ITF14("10614141000019", frame)).SVG(2)},
		{"itf14 none", []string{"itf14", "10614141000019", "-bearer", "none"}, must(symbol.ITF14("10614141000019", none)).SVG(defaultScale)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errOut := exec(t, "", tc.args...)
			if code != 0 || errOut != "" {
				t.Fatalf("exit %d, stderr %q", code, errOut)
			}
			if out != tc.want {
				t.Error("stdout differs from the SVG of the symbol package")
			}
		})
	}
}

func TestSymbolFile(t *testing.T) {
	l := mustLinear(t)(symbol.EAN13("4006381333931"))
	var png bytes.Buffer
	if err := l.PNG(&png, 4); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"out.png": png.String(),
		"OUT.PNG": png.String(),
		"out.svg": l.SVG(4),
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), name)
			code, out, errOut := exec(t, "", "ean13", "4006381333931", "-o", path, "-scale", "4")
			if code != 0 || out != "" || errOut != "" {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errOut)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != want {
				t.Error("file differs from the rendering of the symbol package")
			}
		})
	}
}

func TestSymbolErrors(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantErr  string
	}{
		{"length", []string{"ean13", "400638133393"}, 1, "EAN-13 requires 13 digits, got 12"},
		{"non-digit", []string{"upca", "03600029145A"}, 1, "invalid data"},
		{"check digit", []string{"ean8", "96385075"}, 1, "invalid check digit"},
		{"not suppressible", []string{"upce", "120003"}, 1, "not a valid zero suppression"},
		{"itf14 length", []string{"itf14", "4006381333931"}, 1, "ITF-14 requires 14 digits"},
		{"no key", []string{"ean13"}, 2, "usage: gs1 ean13"},
		{"two keys", []string{"itf14", "10614141000019", "10614141000019"}, 2, "usage: gs1 itf14"},
		{"scale zero", []string{"ean13", "-scale", "0", "4006381333931"}, 2, "-scale must be between 1 and 100"},
		{"scale too large", []string{"ean13", "-scale", "101", "4006381333931"}, 2, "-scale must be between 1 and 100"},
		{"scale not a number", []string{"ean13", "-scale", "x", "4006381333931"}, 2, "invalid value"},
		{"bearer style", []string{"itf14", "-bearer", "box", "10614141000019"}, 2, `unknown bearer style "box"`},
		{"bearer on EAN", []string{"ean13", "-bearer", "none", "4006381333931"}, 2, "flag provided but not defined"},
		{"format", []string{"ean13", "-o", "out.gif", "4006381333931"}, 2, "must be .png or .svg"},
		{"missing directory", []string{"ean13", "-o", filepath.Join(t.TempDir(), "missing", "out.png"), "4006381333931"}, 1, "missing"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errOut := exec(t, "", tc.args...)
			if code != tc.wantCode || out != "" || !strings.Contains(errOut, tc.wantErr) {
				t.Errorf("exit %d, stdout %q, stderr %q; want exit %d and %q", code, out, errOut, tc.wantCode, tc.wantErr)
			}
		})
	}
}

// TestSymbolInvalidKeyKeepsFile checks that a rejected key does not truncate
// an image written earlier.
func TestSymbolInvalidKeyKeepsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.svg")
	if err := os.WriteFile(path, []byte("previous"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := exec(t, "", "ean13", "4006381333930", "-o", path); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "previous" {
		t.Errorf("file = %q, %v; want it untouched", got, err)
	}
}

// TestSymbolTerminator checks that every argument after "--" is positional,
// and that a "--" given as the value of a flag is not a terminator.
func TestSymbolTerminator(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.png")
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantErr  string
	}{
		{"key only", []string{"ean13", "-scale", "2", "--", "4006381333931"}, 0, ""},
		{"after the key", []string{"ean13", "4006381333931", "--"}, 0, ""},
		{"flags after it", []string{"ean13", "--", "4006381333931", "-o", path}, 2, "usage: gs1 ean13"},
		{"as a flag value", []string{"ean13", "-o", "--", "4006381333931", "-scale", "4"}, 2, `the format of "--"`},
		{"flag after a flag value", []string{"ean13", "-o", "--", "4006381333931", "-scale", "0"}, 2, "-scale must be between 1 and 100"},
		{"missing flag value", []string{"ean13", "4006381333931", "-o"}, 2, "flag needs an argument"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, _, errOut := exec(t, "", tc.args...)
			if code != tc.wantCode || !strings.Contains(errOut, tc.wantErr) {
				t.Errorf("exit %d, stderr %q; want exit %d and %q", code, errOut, tc.wantCode, tc.wantErr)
			}
		})
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("Stat = %v; want no file written", err)
	}
}
