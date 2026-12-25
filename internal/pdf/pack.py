"""Pack the exact PDFium module selected by go.mod for -tags=packed_pdfium."""
import lzma
import subprocess
from pathlib import Path


def main():
    package = "github.com/klippa-app/go-pdfium/internal/pdfium_wasm"
    directory = subprocess.check_output(["go", "list", "-f", "{{.Dir}}", package], text=True).strip()
    wasm = (Path(directory) / "pdfium.wasm").read_bytes()
    # Limit the decoder dictionary used while opening the first PDF.
    filters = [{"id": lzma.FILTER_LZMA2, "dict_size": 2 << 20}]
    packed = lzma.compress(wasm, filters=filters)
    Path(__file__).with_name("pdfium.wasm.xz").write_bytes(packed)
    print(f"PDFium: {len(wasm):,} -> {len(packed):,} bytes")


if __name__ == "__main__":
    main()
