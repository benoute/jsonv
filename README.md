# jsonv

A Google Chrome / Brave Manifest V3 extension that formats and displays `application/json` (and `application/*+json`) pages, powered by a TinyGo WebAssembly module.

## Features

- Detects JSON and NDJSON responses via `Content-Type` headers (`application/json`, `application/*+json`, `application/x-ndjson`, `application/jsonl`, `application/json-seq`) and local `file://*.json` / `.ndjson` / `.jsonl` files.
- Parses and formats JSON in a standalone, zero-import TinyGo WebAssembly module (~27 KB `.wasm`, built with `-target=wasm-unknown`, `-gc=leaking`, `-scheduler=none`, and no `wasm_exec.js` runtime glue):
  - Compiles the WASM module once and instantiates a fresh instance per call so the browser reclaims all linear memory immediately with zero GC overhead.
  - Iterative RFC 8259 parser preserves original object key order and exact number precision (including 64-bit integers and arbitrary decimals).
  - Handles real-world API responses: strips leading UTF-8 BOMs, strips common XSSI prefixes (`)]}'`, `while(1);`, `for(;;);`) with a notice banner, and formats NDJSON / JSON Lines streams as inspectable records.
  - Highlights syntax errors with exact line and column markers.
  - Turns `http://`, `https://`, and `file://` values into safe clickable links while escaping all HTML.
- Collapsible objects and arrays with collapsed item/key counts:
  - Click `▸` (or press `Enter` / `Space`) to toggle a node.
  - `Alt+Click` `▸` to toggle all sibling nodes at the same level.
  - Click a collapsed `…` badge to expand it.
  - Press `ArrowLeft` to collapse all nested nodes, `ArrowRight` to expand all, or `1`–`5` to collapse to a specific nesting depth.
- Filter JSON by keys and values:
  - Press `/` or `Cmd/Ctrl+K` to filter the tree to matching keys and values (with case sensitivity and `Enter` / `Shift+Enter` match navigation).
  - Highlights matched substrings inline and shows the full contents of objects whose keys match.
- Node inspector bar (click any property or array item):
  - Copy **JSONPath** (`$.nested["special.key"]`), **jq** selector (`.nested["special.key"]`), exact pretty-printed **subtree JSON** (preserving 64-bit numbers and key order), or the unescaped **string value**.
  - Displays contextual hints: UTC + local date for Unix timestamps, local date for ISO-8601 strings, color swatches for CSS colors, and key/item count + byte size for subtrees.
- Sticky top toolbar with payload size & top-level count, collapse/expand, alphabetical **A–Z** key sort toggle, and copy/download icon buttons.
- Automatic light and dark theme (`prefers-color-scheme`), copy-friendly selection, and full support for strict host-page CSP (`Content-Security-Policy: default-src 'none'`) because WASM executes inside the MV3 service worker and styles inject via `chrome.scripting.insertCSS`.

## Requirements

- Go 1.26+
- [TinyGo](https://tinygo.org/) 0.45+ (pinned in `mise.toml`)
- [Binaryen](https://github.com/WebAssembly/binaryen) (`wasm-opt`, e.g. `brew install binaryen`)
- Node.js 20+ (optional, for WASM integration tests)

## Build & Test

```bash
make build
make test
```

## Load in Chrome or Brave

1. Run `make build` (already built in `extension/`).
2. Open `chrome://extensions` (Chrome) or `brave://extensions` (Brave).
3. Enable **Developer mode**.
4. Click **Load unpacked** and select the `extension/` folder.
5. (Optional) Enable **Allow access to file URLs** on the extension details page if you want `jsonv` to format local `.json` files.

### Manual Testing with Local Fixtures

Start the included fixture server to test standard `application/json`, `application/ld+json`, strict CSP (`default-src 'none'`), large numbers, XSS payloads, and malformed JSON:

```bash
make serve
```

Then open <http://127.0.0.1:8080> in Chrome or Brave.

## Project Layout

```text
cmd/
  wasm/        TinyGo WASM entrypoint (//go:wasmexport)
  genicons/    Generates extension PNG icons
  testserver/  Local HTTP server for manual extension testing
internal/
  jsonv/       RFC 6838 Content-Type check + iterative RFC 8259 JSON-to-HTML formatter
extension/     Unpacked Manifest V3 Chrome/Brave extension
test/          Node.js integration tests against the compiled .wasm binary
testdata/      Sample JSON fixtures
```
