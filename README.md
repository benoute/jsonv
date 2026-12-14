# <img src="docs/icon.svg" alt="jsonv icon" width="32" height="32" align="absmiddle" /> jsonv

A fast, clean JSON viewer for Chrome and Brave. Open any JSON API endpoint or local `.json` / `.ndjson` file for an instant, searchable tree.

## Highlights

- **Exact precision & key order:** Preserves original object key order and exact number formatting, so 64-bit IDs and high-precision decimals never get rounded.
- **Fast WebAssembly engine:** Powered by a tiny (~27 KB) TinyGo WebAssembly parser for quick formatting with minimal memory overhead.
- **Live search & filtering:** Press `/` or `Cmd/Ctrl+K` to filter the tree by keys and values. Matches highlight inline, and objects whose keys match stay expanded so you see their full contents.
- **One-click node inspector:** Click any property or array item to copy its **JSONPath** (`$.users[0].id`), **jq** path (`.users[0].id`), pretty-printed subtree JSON, or unescaped string value.
- **Smart value hints:** Selecting a value shows helpful context right in the bottom bar:
  - Human-readable UTC and local time for Unix timestamps and ISO-8601 dates
  - Live color swatches for hex, `rgb()`, and `hsl()` strings
  - Exact key/item count and byte size for objects and arrays
- **Broad format support:** Handles standard JSON (`application/json`, `application/*+json`), NDJSON / JSON Lines streams, UTF-8 BOMs, and XSSI prefixes (`)]}'`, `while(1);`, `for(;;);`), turns URLs into clickable links, and highlights syntax errors with exact line and column markers.
- **Private & local:** Runs 100% locally in your browser with zero tracking or external requests.

## Shortcuts

| Action | Shortcut |
| --- | --- |
| Search & filter keys/values | `/` or `Cmd/Ctrl+K` |
| Next / previous search match | `Enter` / `Shift+Enter` |
| Clear search or close inspector | `Esc` |
| Collapse to nesting depth 1 to 5 | `1` to `5` |
| Collapse / expand all nodes | `ArrowLeft` / `ArrowRight` |
| Toggle a single node | Click `▸` (or `Enter` / `Space`) |
| Toggle all sibling nodes at the same level | `Alt+Click` `▸` |
| Inspect a node & copy paths/values | Click any key or value |

## Install in Chrome or Brave

1. Download the latest `jsonv-v*.zip` from the [Releases](https://github.com/benoute/jsonv/releases) page and unzip it.
2. Open `chrome://extensions` (Chrome) or `brave://extensions` (Brave).
3. Turn on **Developer mode** in the top-right corner.
4. Click **Load unpacked** and select the unzipped folder (or `extension/` if you built from source).
5. *(Optional)* Open **Details** for `jsonv` and enable **Allow access to file URLs** to view local `.json`, `.ndjson`, and `.jsonl` files directly in your browser.

## Development

Requires [Go](https://go.dev/) 1.26+, [TinyGo](https://tinygo.org/) 0.45+ (pinned in `mise.toml` if you use [mise](https://mise.jdx.dev/)), and [Binaryen](https://github.com/WebAssembly/binaryen) `wasm-opt` (`brew install binaryen` on macOS).

```bash
make build   # Generate icons and compile extension/jsonv.wasm
make test    # Run Go tests (-race) and Node.js WASM integration tests
make serve   # Start local fixture server at http://127.0.0.1:8080
make zip     # Package extension/ into jsonv-extension.zip
```
