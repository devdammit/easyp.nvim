package main

import (
	"log"

	"github.com/tliron/commonlog"
	_ "github.com/tliron/commonlog/simple"

	"github.com/devdammit/easyp.nvim/internal/lsp"
)

func main() {
	// glsp logs through commonlog; keep it on stderr so stdout stays a clean
	// LSP channel.
	commonlog.Configure(0, nil)

	if err := lsp.Run(); err != nil {
		log.Fatalf("easyp-lsp: %v", err)
	}
}
