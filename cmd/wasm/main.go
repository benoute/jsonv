//go:build tinygo.wasm

package main

import (
	"unsafe"

	"github.com/benoute/jsonv/internal/jsonv"
)

// --- State ---

// Built with -target=wasm-unknown (-gc=leaking, -scheduler=none).
// The host compiles the WASM module once and creates a fresh instance per call,
// so dropping the instance reclaims all linear memory immediately.
var (
	inBuf  []byte
	outBuf []byte
	lastOK uint32
)

// --- Exports ---

//go:wasmexport jsonv_alloc
func jsonvAlloc(size uint32) uint32 {
	if size == 0 {
		inBuf = nil
		return 0
	}
	inBuf = make([]byte, size)
	return uint32(uintptr(unsafe.Pointer(&inBuf[0])))
}

//go:wasmexport jsonv_is_json_content_type
func jsonvIsJSONContentType(length uint32) uint32 {
	n := min(int(length), len(inBuf))
	if jsonv.IsJSONContentType(string(inBuf[:n])) {
		return 1
	}
	return 0
}

//go:wasmexport jsonv_format_body
func jsonvFormatBody(length uint32) uint64 {
	n := min(int(length), len(inBuf))
	res := jsonv.FormatBody(string(inBuf[:n]))

	if res.OK {
		lastOK = 1
	} else {
		lastOK = 0
	}

	outBuf = []byte(res.HTML)
	if len(outBuf) == 0 {
		return 0
	}

	ptr := uint32(uintptr(unsafe.Pointer(&outBuf[0])))
	return (uint64(ptr) << 32) | uint64(len(outBuf))
}

//go:wasmexport jsonv_last_ok
func jsonvLastOK() uint32 {
	return lastOK
}

func main() {}
