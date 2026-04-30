.PHONY: build clean

build: pci_sanitizer.wasm

pci_sanitizer.wasm: main.go
	GOOS=wasip1 GOARCH=wasm go build -o $@ .

build-tinygo: main.go
	tinygo build -target=wasi -o pci_sanitizer.wasm .

clean:
	rm -f pci_sanitizer.wasm
