//go:build !pdfium_native || !cgo

package pdfium

import (
	"time"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/webassembly"
)

// BackendName identifica el backend WebAssembly en la interfaz.
const BackendName = "PDFium WebAssembly (wazero)"

// initBackend inicializa PDFium embebido como módulo WebAssembly.
// No requiere CGO ni bibliotecas externas: es el backend por defecto en
// desarrollo, CI y compilaciones sin toolchain de C.
func initBackend() (pdfium.Pool, pdfium.Pdfium, string, error) {
	pool, err := webassembly.Init(webassembly.Config{
		MinIdle:  1,
		MaxIdle:  1,
		MaxTotal: 1,
	})
	if err != nil {
		return nil, nil, BackendName, err
	}
	instance, err := pool.GetInstance(30 * time.Second)
	if err != nil {
		pool.Close()
		return nil, nil, BackendName, err
	}
	return pool, instance, BackendName, nil
}
