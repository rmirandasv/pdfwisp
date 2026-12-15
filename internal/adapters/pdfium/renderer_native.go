//go:build pdfium_native && cgo

package pdfium

import (
	"time"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/single_threaded"
)

// BackendName identifica el backend nativo en la interfaz.
const BackendName = "PDFium nativo (CGO)"

// initBackend inicializa PDFium como biblioteca nativa del sistema.
// Requiere libpdfium y pdfium.pc (pkg-config) en tiempo de compilación.
func initBackend() (pdfium.Pool, pdfium.Pdfium, string, error) {
	pool := single_threaded.Init(single_threaded.Config{})
	instance, err := pool.GetInstance(30 * time.Second)
	if err != nil {
		pool.Close()
		return nil, nil, BackendName, err
	}
	return pool, instance, BackendName, nil
}
