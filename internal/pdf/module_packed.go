//go:build packed_pdfium

package pdf

import (
	"bytes"
	_ "embed"
	"strings"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/webassembly"
	"github.com/ulikunitz/xz"
)

//go:embed pdfium.wasm.xz
var packedModule string

// Called once by instancePool, in parallel with the first PDF download.
// Only InitWithWASM lets the linker discard the uncompressed module.
func initPDFium(config webassembly.Config) (pdfium.Pool, error) {
	reader, err := xz.NewReader(strings.NewReader(packedModule))
	if err != nil {
		return nil, err
	}
	var wasm bytes.Buffer
	wasm.Grow(6 << 20) // PDFium is about 5.5 MiB before compression.
	if _, err := wasm.ReadFrom(reader); err != nil {
		return nil, err
	}
	config.WASM = wasm.Bytes()
	return webassembly.InitWithWASM(config)
}
