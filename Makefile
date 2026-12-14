TINYGO ?= tinygo
EXT_DIR := extension

.PHONY: all build icons test fuzz lint clean serve zip

all: build

build: icons
	$(TINYGO) build -target=wasm-unknown -opt=z -no-debug -panic=trap -stack-size=16KB -o $(EXT_DIR)/jsonv.wasm ./cmd/wasm

icons:
	go run ./cmd/genicons

test: build
	go test -race ./...
	node --test test/wasm.test.mjs

fuzz:
	go test -fuzz=FuzzFormatBody -fuzztime=10s ./internal/jsonv/...

lint:
	go vet ./...
	go fix -diff ./...

serve:
	go run ./cmd/testserver

zip: build
	cd $(EXT_DIR) && zip -r ../jsonv-extension.zip . -x "*.DS_Store"

clean:
	rm -rf $(EXT_DIR)/icons $(EXT_DIR)/jsonv.wasm jsonv-extension.zip
