import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { loadGS1 } from "./gs1-loader.js";

// Run after make wasm. The CLI prints the SVG of the Go symbol package
// unchanged (cmd/gs1/symbol_test.go), so it is the reference the WebAssembly
// output must match byte for byte. Needs Go on the PATH.
const root = fileURLToPath(new URL("..", import.meta.url));
const cli = (...args) => execFileSync("go", ["run", "./cmd/gs1", ...args], { cwd: root, encoding: "utf8" });

try {
  await loadGS1();
  const { gs1 } = globalThis;

  const cases = [
    ["ean13", "4006381333931", undefined, "4006381333931", 1130, 770],
    ["ean13", "4006381333931", { scale: 3 }, "4006381333931", 339, 231],
    ["ean8", "96385074", { scale: 2 }, "96385074", 162, 126],
    ["upca", "036000291452", null, "036000291452", 1130, 770],
    ["upce", "0123456", {}, "01234565", 670, 770],
    ["itf14", "10614141000019", undefined, "10614141000019", 1550, 440],
    ["itf14", "10614141000019", { bearer: "frame", scale: 4 }, "10614141000019", 660, 200],
    ["itf14", "10614141000019", { bearer: "none" }, "10614141000019", 1550, 400],
  ];
  for (const [fn, key, options, hri, width, height] of cases) {
    const flags = Object.entries(options ?? {}).flatMap(([name, value]) => [`-${name}`, String(value)]);
    const label = `${fn} ${key} ${flags.join(" ")}`;
    const got = gs1[fn](key, options);
    assert.deepEqual(Object.keys(got).sort(), ["height", "hri", "svg", "width"], label);
    assert.equal(got.svg, cli(fn, key, ...flags), label);
    assert.deepEqual([got.hri, got.width, got.height], [hri, width, height], label);
  }

  assert.match(gs1.ean13("400638133393").error, /EAN-13 requires 13 digits, got 12/);
  assert.match(gs1.ean8("96385075").error, /invalid check digit/);
  assert.match(gs1.upca("03600029145A").error, /invalid data/);
  assert.match(gs1.upce("120003").error, /not a valid zero suppression/);
  assert.match(gs1.ean13().error, /requires 1 arguments/);
  assert.match(gs1.ean13(4006381333931).error, /key must be a string/);
  assert.match(gs1.ean13("4006381333931", 3).error, /options must be an object/);
  for (const scale of [0, 101, 1.5, NaN, Infinity, "3", null]) {
    assert.match(gs1.ean13("4006381333931", { scale }).error, /scale must be an integer/, String(scale));
  }
  for (const bearer of ["box", 1, null]) {
    assert.match(gs1.itf14("10614141000019", { bearer }).error, /bearer must be/, String(bearer));
  }

  console.log("WASM symbol tests passed");
  process.exit(0);
} catch (error) {
  console.error(error);
  process.exit(1);
}
