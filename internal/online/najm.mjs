// Loads the built najm.wasm.gz in Node, for build.mjs and test.mjs. Reads the
// files the website serves, so the tests run what visitors run.
import { readFileSync } from "node:fs";
import { gunzipSync } from "node:zlib";
import vm from "node:vm";

export async function load(dir) {
  vm.runInThisContext(readFileSync(new URL("wasm_exec.js", dir), "utf8"), "wasm_exec.js");
  const go = new globalThis.Go();
  const { instance } = await WebAssembly.instantiate(gunzipSync(readFileSync(new URL("najm.wasm.gz", dir))), go.importObject);
  go.run(instance);
  return globalThis.najmRender;
}
