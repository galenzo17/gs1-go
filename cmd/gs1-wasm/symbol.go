//go:build js && wasm

package main

import (
	"fmt"
	"syscall/js"

	"github.com/galenzo17/gs1-go/symbol"
)

// Same default and bounds as the -scale flag of the CLI.
const (
	defaultScale = 10
	maxScale     = 100
)

// renderer returns the JavaScript function name(key, options), which renders
// the symbol build returns as { svg, width, height, hri }, or {error}. PNG
// is left to the host page, which can rasterize the SVG.
func renderer(name string, build func(key string, opts js.Value) (*symbol.Linear, error)) js.Func {
	return js.FuncOf(func(_ js.Value, args []js.Value) any {
		in, err := stringArgs(name, args, "key")
		if err != nil {
			return errorResult(err.Error())
		}
		opts := js.Undefined()
		if len(args) > 1 {
			opts = args[1]
		}
		if t := opts.Type(); t != js.TypeUndefined && t != js.TypeNull && t != js.TypeObject {
			return errorResult(name + ": options must be an object")
		}
		scale, err := scaleOption(opts)
		if err != nil {
			return errorResult(name + ": " + err.Error())
		}
		l, err := build(in[0], opts)
		if err != nil {
			return errorResult(err.Error())
		}
		width, height := l.Size(scale)
		result := js.Global().Get("Object").New()
		result.Set("svg", l.SVG(scale))
		result.Set("width", width)
		result.Set("height", height)
		result.Set("hri", l.HRI())
		return result
	})
}

// option returns opts[name], or undefined when opts or the field is absent.
func option(opts js.Value, name string) js.Value {
	if opts.Type() != js.TypeObject {
		return js.Undefined()
	}
	return opts.Get(name)
}

func scaleOption(opts js.Value) (int, error) {
	v := option(opts, "scale")
	if v.IsUndefined() {
		return defaultScale, nil
	}
	if v.Type() == js.TypeNumber {
		if f := v.Float(); f >= 1 && f <= maxScale && f == float64(int(f)) {
			return int(f), nil
		}
	}
	return 0, fmt.Errorf("scale must be an integer between 1 and %d", maxScale)
}

func bearerOption(opts js.Value) (symbol.Bearer, error) {
	v := option(opts, "bearer")
	if v.IsUndefined() {
		return symbol.BearerHorizontal, nil
	}
	if v.Type() == js.TypeString {
		switch v.String() {
		case "horizontal":
			return symbol.BearerHorizontal, nil
		case "frame":
			return symbol.BearerFrame, nil
		case "none":
			return symbol.BearerNone, nil
		}
	}
	return 0, fmt.Errorf(`itf14: bearer must be "horizontal", "frame" or "none"`)
}

// registerSymbols adds the linear symbol renderers to the gs1 namespace.
func registerSymbols(ns js.Value) {
	ns.Set("ean13", renderer("ean13", func(key string, _ js.Value) (*symbol.Linear, error) { return symbol.EAN13(key) }))
	ns.Set("ean8", renderer("ean8", func(key string, _ js.Value) (*symbol.Linear, error) { return symbol.EAN8(key) }))
	ns.Set("upca", renderer("upca", func(key string, _ js.Value) (*symbol.Linear, error) { return symbol.UPCA(key) }))
	ns.Set("upce", renderer("upce", func(key string, _ js.Value) (*symbol.Linear, error) { return symbol.UPCE(key) }))
	ns.Set("itf14", renderer("itf14", func(key string, opts js.Value) (*symbol.Linear, error) {
		bearer, err := bearerOption(opts)
		if err != nil {
			return nil, err
		}
		return symbol.ITF14(key, symbol.ITF14Options{Bearer: bearer})
	}))
}
