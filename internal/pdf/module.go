//go:build !packed_pdfium

package pdf

import (
	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/webassembly"
)

// Development builds use the module bundled with go-pdfium directly.
func initPDFium(config webassembly.Config) (pdfium.Pool, error) {
	return webassembly.Init(config)
}
