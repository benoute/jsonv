import { strict as assert } from "node:assert";
import { readFile } from "node:fs/promises";
import { describe, it } from "node:test";
import { loadWasm } from "../extension/wasm.js";

const wasmBytes = await readFile(new URL("../extension/jsonv.wasm", import.meta.url));
const wasm = await loadWasm(wasmBytes);

describe("jsonv TinyGo WASM module", () => {
  it("is a standalone zero-import WASM module", () => {
    assert.deepEqual(WebAssembly.Module.imports(wasm.module), []);
  });

  it("detects JSON content types", async () => {
    const yes = [
      "application/json",
      "Application/JSON; charset=utf-8",
      "application/hal+json",
      "application/ld+json; charset=utf-8",
      "application/vnd.api+json",
      "application/problem+json",
    ];
    const no = ["text/html", "text/json", "text/plain", "application/xml", "", "application/+json"];

    for (const ct of yes) {
      assert.equal(await wasm.isJSONContentType(ct), true, `expected true for ${ct}`);
    }
    for (const ct of no) {
      assert.equal(await wasm.isJSONContentType(ct), false, `expected false for ${ct}`);
    }
  });

  it("formats valid JSON while preserving key order and 64-bit integer precision", async () => {
    const input = `{"z": 9117199254740991, "a": "https://example.com/a?b=1&c=2", "xss": "<script>alert(1)</script>", "emoji": "\\uD83D\\uDE00"}`;
    const res = await wasm.formatBody(input);

    assert.equal(res.ok, true);
    assert.ok(res.html.includes(`<span class="num">9117199254740991</span>`));
    assert.ok(res.html.indexOf(`data-path="$.z"`) < res.html.indexOf(`data-path="$.a"`));
    assert.ok(res.html.includes(`<a href="https://example.com/a?b=1&amp;c=2" rel="noopener noreferrer">`));
    assert.ok(res.html.includes(`&lt;script&gt;alert(1)&lt;/script&gt;`));
    assert.ok(!res.html.includes(`<script>`));
    assert.ok(res.html.includes(`😀`));
  });

  it("returns highlighted error HTML for invalid JSON", async () => {
    const input = `{\n  "ok": 1,\n}`;
    const res = await wasm.formatBody(input);

    assert.equal(res.ok, false);
    assert.ok(res.html.includes(`id="error"`));
    assert.ok(res.html.includes(`line 3, column 1`));
    assert.ok(res.html.includes(`<span class="errorcolumn">}</span>`));
  });

  it("handles nesting up to maxDepth and rejects deeper nesting without trapping", async () => {
    const validDeep = "[".repeat(512) + "1" + "]".repeat(512);
    const okRes = await wasm.formatBody(validDeep);
    assert.equal(okRes.ok, true);

    const tooDeep = "[".repeat(513) + "1" + "]".repeat(513);
    const errRes = await wasm.formatBody(tooDeep);
    assert.equal(errRes.ok, false);
    assert.ok(errRes.html.includes("maximum nesting depth exceeded"));
  });

  it("handles large payloads across repeated fresh instances", async () => {
    const items = Array.from({ length: 4000 }, (_, i) => ({
      id: i,
      name: `item-${i}`,
      url: `https://example.com/items/${i}`,
      active: i % 2 === 0,
    }));
    const payload = JSON.stringify({ count: items.length, items });

    for (let run = 0; run < 5; run++) {
      const res = await wasm.formatBody(payload);
      assert.equal(res.ok, true);
      assert.ok(res.html.length > payload.length);
    }
  });
});
