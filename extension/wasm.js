// --- Encoder / Decoder ---

const encoder = new TextEncoder();
const decoder = new TextDecoder("utf-8");

// --- Loader ---

/**
 * Compile the standalone TinyGo jsonv WASM module once.
 * Each operation instantiates a fresh, zero-import instance and drops it
 * immediately afterward so the browser reclaims all linear memory without GC.
 */
export async function loadWasm(source) {
  let module;

  if (typeof Response !== "undefined" && source instanceof Response) {
    if (typeof WebAssembly.compileStreaming === "function") {
      try {
        module = await WebAssembly.compileStreaming(source.clone());
      } catch {
        const bytes = await source.arrayBuffer();
        module = await WebAssembly.compile(bytes);
      }
    } else {
      const bytes = await source.arrayBuffer();
      module = await WebAssembly.compile(bytes);
    }
  } else {
    module = await WebAssembly.compile(source);
  }

  // --- Per-call Instantiation ---

  async function spawn() {
    const instance = await WebAssembly.instantiate(module);
    const exports = instance.exports;
    if (typeof exports._initialize === "function") {
      exports._initialize();
    }
    return exports;
  }

  function writeInput(exports, str) {
    const encoded = encoder.encode(str);
    if (encoded.length === 0) {
      exports.jsonv_alloc(0);
      return 0;
    }
    const ptr = exports.jsonv_alloc(encoded.length);
    new Uint8Array(exports.memory.buffer, ptr, encoded.length).set(encoded);
    return encoded.length;
  }

  return {
    module,

    async isJSONContentType(contentType) {
      const exports = await spawn();
      const len = writeInput(exports, String(contentType ?? ""));
      return exports.jsonv_is_json_content_type(len) === 1;
    },

    async formatBody(raw) {
      const exports = await spawn();
      const len = writeInput(exports, String(raw ?? ""));
      const packed = exports.jsonv_format_body(len);
      const outPtr = Number(packed >> 32n);
      const outLen = Number(packed & 0xffffffffn);
      const ok = exports.jsonv_last_ok() === 1;
      const html =
        outLen > 0
          ? decoder.decode(new Uint8Array(exports.memory.buffer, outPtr, outLen))
          : "";
      return { ok, html };
    },
  };
}
