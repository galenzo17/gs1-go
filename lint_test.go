package gs1

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/galenzo17/gs1-go/internal/lint"
)

// TestLintCodesMatchHeader checks that the linter return codes have the
// names and order of gs1_lint_err_t in the vendored reference header.
func TestLintCodesMatchHeader(t *testing.T) {
	h := readTestdata(t, filepath.Join("testdata", "gs1", "syntax-dictionary", "gs1syntaxdictionary.h"))
	start := strings.Index(h, "typedef enum")
	end := strings.Index(h, "} gs1_lint_err_t;")
	if start < 0 || end < start {
		t.Fatal("gs1_lint_err_t not found in the vendored header")
	}
	names := regexp.MustCompile(`(?m)^\s*(_*GS1_LINTER_[A-Z0-9_]+)`).FindAllStringSubmatch(h[start:end], -1)
	if len(names) < 2 || names[len(names)-1][1] != "__GS1_LINTER_NUM_ERRS" {
		t.Fatalf("unexpected enumeration shape: %d names", len(names))
	}
	for i, m := range names[:len(names)-1] {
		if got := lint.Code(i).String(); got != m[1] {
			t.Errorf("Code(%d) = %s, header has %s", i, got, m[1])
		}
	}
	if got := lint.Code(len(names) - 1).String(); got != "GS1_LINTER_UNKNOWN" {
		t.Errorf("Code(%d) = %s, want the end of the enumeration", len(names)-1, got)
	}
}

// TestTranslatedLintersHaveReferenceTests checks that every translated
// linter is checked against the unit tests of its vendored reference
// source, which TestConformance runs.
func TestTranslatedLintersHaveReferenceTests(t *testing.T) {
	for name := range lint.ByName {
		path := filepath.Join("testdata", "gs1", "syntax-dictionary", "lint_"+name+".c")
		src, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("linter %s: reference source not vendored: %v", name, err)
			continue
		}
		if !strings.Contains(string(src), "UNIT_TEST_FAIL(gs1_lint_"+name+",") {
			t.Errorf("linter %s: no failing reference tests in %s", name, path)
		}
	}
}
