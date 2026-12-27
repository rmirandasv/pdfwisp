package pdfium

import (
	"context"
	"fmt"
	"image"
	"os"
	"strings"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/responses"
	"github.com/rmirandasv/pdfwisp/internal/domain"
)

// Renderer rasteriza páginas de un PDF usando PDFium.
// El backend concreto (nativo con CGO o WebAssembly) se selecciona con
// build tags: "pdfium_native" activa el backend nativo.
type Renderer struct {
	pool     pdfium.Pool
	instance pdfium.Pdfium
	backend  string
}

// New inicializa el pool de PDFium y devuelve un renderer listo.
func New() (*Renderer, error) {
	pool, instance, backend, err := initBackend()
	if err != nil {
		return nil, fmt.Errorf("no se pudo inicializar PDFium (%s): %w", backend, err)
	}
	return &Renderer{pool: pool, instance: instance, backend: backend}, nil
}

// Backend devuelve el nombre del backend activo para mostrarlo en la UI.
func (r *Renderer) Backend() string { return r.backend }

// Close libera el pool de PDFium.
func (r *Renderer) Close() error {
	if r.pool == nil {
		return nil
	}
	return r.pool.Close()
}

// PageCount devuelve el número de páginas del documento.
func (r *Renderer) PageCount(ctx context.Context, path string) (int, error) {
	doc, file, err := r.open(path)
	if err != nil {
		return 0, err
	}
	defer r.closeDoc(doc, file)

	resp, err := r.instance.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: doc.Document})
	if err != nil {
		return 0, translate(err)
	}
	return resp.PageCount, nil
}

// RenderPages renderiza las páginas indicadas (base 1) y entrega cada imagen
// mediante emit. El documento se abre una sola vez y la imagen se libera
// antes de continuar con la siguiente página.
func (r *Renderer) RenderPages(ctx context.Context, path string, pages []int, dpi int, emit func(page int, img image.Image) error) error {
	doc, file, err := r.open(path)
	if err != nil {
		return err
	}
	defer r.closeDoc(doc, file)

	for _, page := range pages {
		if err := ctx.Err(); err != nil {
			return domain.ErrCancelled
		}

		resp, err := r.instance.RenderPageInDPI(&requests.RenderPageInDPI{
			Page: requests.Page{
				ByIndex: &requests.PageByIndex{Document: doc.Document, Index: page - 1},
			},
			DPI: dpi,
		})
		if err != nil {
			return translate(err)
		}

		img := resp.Result.RenderedImage
		if resp.Result.Width > domain.MaxRenderSide || resp.Result.Height > domain.MaxRenderSide {
			resp.Cleanup()
			return fmt.Errorf("%w: %dx%d px", domain.ErrRenderLimit, resp.Result.Width, resp.Result.Height)
		}

		err = emit(page, img)
		resp.Cleanup()
		if err != nil {
			return err
		}
	}
	return nil
}

// open carga el documento desde disco.
//
// El contenido se pasa como io.ReadSeeker en lugar de por ruta: el backend
// WebAssembly no admite rutas de Windows con letra de volumen, asi que
// abrir por ruta solo funcionaria en Unix.
func (r *Renderer) open(path string) (*responses.OpenDocument, *os.File, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: no se pudo abrir el PDF", domain.ErrInvalidPDF)
	}

	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, nil, fmt.Errorf("%w: no se pudo leer el PDF", domain.ErrInvalidPDF)
	}

	doc, err := r.instance.OpenDocument(&requests.OpenDocument{
		FileReader:     file,
		FileReaderSize: info.Size(),
	})
	if err != nil {
		file.Close()
		return nil, nil, translate(err)
	}
	return doc, file, nil
}

func (r *Renderer) closeDoc(doc *responses.OpenDocument, file *os.File) {
	if doc != nil {
		_, _ = r.instance.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: doc.Document})
	}
	if file != nil {
		file.Close()
	}
}

// translate convierte los errores de PDFium en errores de dominio.
func translate(err error) error {
	if err == nil {
		return nil
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "password"), strings.Contains(msg, "encrypted"):
		return fmt.Errorf("%w (%s)", domain.ErrEncryptedPDF, err)
	case strings.Contains(msg, "not a pdf"), strings.Contains(msg, "format error"):
		return fmt.Errorf("%w (%s)", domain.ErrInvalidPDF, err)
	}
	return err
}
