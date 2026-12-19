package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/galenzo17/gs1-go/symbol"
)

const (
	defaultScale = 10
	// maxScale bounds the bitmap size. 100 pixels per module covers the
	// largest GS1 X-dimension for linear symbols (1.016 mm) at 2400 dpi.
	maxScale = 100
)

// bearers maps the -bearer values to the ITF-14 bearer bar styles.
var bearers = map[string]symbol.Bearer{
	"horizontal": symbol.BearerHorizontal,
	"frame":      symbol.BearerFrame,
	"none":       symbol.BearerNone,
}

// linearSymbol builds the symbol a rendering command is named after.
func linearSymbol(command, key string, bearer symbol.Bearer) (*symbol.Linear, error) {
	switch command {
	case "ean13":
		return symbol.EAN13(key)
	case "ean8":
		return symbol.EAN8(key)
	case "upca":
		return symbol.UPCA(key)
	case "upce":
		return symbol.UPCE(key)
	case "itf14":
		return symbol.ITF14(key, symbol.ITF14Options{Bearer: bearer})
	}
	return nil, fmt.Errorf("unknown symbology %q", command)
}

// runSymbol renders one linear symbol. Flags may come before or after the
// key, so that "gs1 ean13 4006381333931 -o out.png" works.
func runSymbol(command string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gs1 "+command, flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("o", "", "write to `FILE`, as PNG or SVG by its extension (default SVG on stdout)")
	scale := fs.Int("scale", defaultScale, "pixels per module, 1 to 100")
	bearerName := "horizontal"
	synopsis := "usage: gs1 " + command + " [-o FILE] [-scale N] KEY"
	if command == "itf14" {
		fs.StringVar(&bearerName, "bearer", bearerName, "bearer bars: horizontal, frame or none")
		synopsis = "usage: gs1 itf14 [-o FILE] [-scale N] [-bearer horizontal|frame|none] GTIN14"
	}
	keys, err := parseInterspersed(fs, args)
	if err != nil {
		return 2
	}
	if len(keys) != 1 {
		fmt.Fprintln(stderr, synopsis)
		return 2
	}
	if *scale < 1 || *scale > maxScale {
		fmt.Fprintf(stderr, "gs1: -scale must be between 1 and %d, got %d\n", maxScale, *scale)
		return 2
	}
	bearer, ok := bearers[bearerName]
	if !ok {
		fmt.Fprintf(stderr, "gs1: unknown bearer style %q (valid: horizontal, frame, none)\n", bearerName)
		return 2
	}
	ext := strings.ToLower(filepath.Ext(*out))
	if *out != "" && ext != ".png" && ext != ".svg" {
		fmt.Fprintf(stderr, "gs1: cannot tell the format of %q: the extension must be .png or .svg\n", *out)
		return 2
	}

	l, err := linearSymbol(command, keys[0], bearer)
	if err == nil {
		err = writeSymbol(l, *scale, *out, ext, stdout)
	}
	if err != nil {
		fmt.Fprintln(stderr, "gs1:", err)
		return 1
	}
	return 0
}

// parseInterspersed parses flags placed anywhere among the positional
// arguments, which it returns; the flag package stops at the first one. It
// feeds fs one flag at a time, because fs.Parse does not report whether it
// stopped at a "--" terminator. Every flag of fs must take a value.
func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for len(args) > 0 {
		arg := args[0]
		if arg == "--" {
			return append(positional, args[1:]...), nil
		}
		if len(arg) < 2 || arg[0] != '-' {
			positional = append(positional, arg)
			args = args[1:]
			continue
		}
		n := 1
		if !strings.Contains(arg, "=") && len(args) > 1 {
			n = 2 // the value is the next argument, even if it is "--"
		}
		if err := fs.Parse(args[:n]); err != nil {
			return nil, err
		}
		args = args[n:]
	}
	return positional, nil
}

// writeSymbol writes l to path in the format of ext, or as SVG to stdout
// when path is empty. The symbol is rendered before the file is created, so
// a rendering error leaves an existing file untouched; an I/O error while
// writing does not.
func writeSymbol(l *symbol.Linear, scale int, path, ext string, stdout io.Writer) error {
	if path == "" {
		_, err := io.WriteString(stdout, l.SVG(scale))
		return err
	}
	var buf bytes.Buffer
	if ext == ".png" {
		if err := l.PNG(&buf, scale); err != nil {
			return err
		}
	} else {
		buf.WriteString(l.SVG(scale))
	}
	f, err := os.Create(filepath.Clean(path))
	if err != nil {
		return err
	}
	_, err = f.Write(buf.Bytes())
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}
