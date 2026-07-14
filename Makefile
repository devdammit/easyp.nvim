.PHONY: build test clean

build:
	go build -o bin/easyp-lsp ./cmd/easyp-lsp

test:
	go test ./...

clean:
	rm -rf bin
