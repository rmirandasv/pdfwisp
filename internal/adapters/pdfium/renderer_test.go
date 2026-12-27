package pdfium

import (
	"context"
	"image"
	"path/filepath"
	"testing"

	"github.com/rmirandasv/pdfwisp/internal/testsupport"
)

func TestRendererPageCount(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.pdf")
	if err := testsupport.WritePDF(path, []testsupport.PDFPage{
		testsupport.A4Page([3]uint8{255, 0, 0}),
		testsupport.A4Page([3]uint8{0, 255, 0}),
	}); err != nil {
		t.Fatalf("crear PDF: %v", err)
	}

	renderer, err := New()
	if err != nil {
		t.Fatalf("inicializar PDFium: %v", err)
	}
	defer renderer.Close()

	count, err := renderer.PageCount(context.Background(), path)
	if err != nil {
		t.Fatalf("contar páginas: %v", err)
	}
	if count != 2 {
		t.Fatalf("páginas = %d, se esperaban 2", count)
	}
	if renderer.Backend() == "" {
		t.Fatal("el backend debería estar identificado")
	}
	t.Logf("backend activo: %s", renderer.Backend())
}

func TestRendererRendersPage(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rojo.pdf")

	// Página completa en rojo.
	if err := testsupport.WritePDF(path, []testsupport.PDFPage{
		testsupport.A4Page([3]uint8{255, 0, 0}),
	}); err != nil {
		t.Fatalf("crear PDF: %v", err)
	}

	renderer, err := New()
	if err != nil {
		t.Fatalf("inicializar PDFium: %v", err)
	}
	defer renderer.Close()

	var rendered image.Image
	err = renderer.RenderPages(context.Background(), path, []int{1}, 72, func(page int, img image.Image) error {
		rendered = img
		return nil
	})
	if err != nil {
		t.Fatalf("renderizar: %v", err)
	}
	if rendered == nil {
		t.Fatal("no se recibió ninguna imagen")
	}

	bounds := rendered.Bounds()
	if bounds.Dx() < 500 || bounds.Dy() < 800 {
		t.Fatalf("tamaño inesperado del render: %dx%d", bounds.Dx(), bounds.Dy())
	}

	// El centro de la página debe ser rojo.
	r, g, b, _ := rendered.At(bounds.Dx()/2, bounds.Dy()/2).RGBA()
	if r < 0x8000 || g > 0x8000 || b > 0x8000 {
		t.Fatalf("el centro de la página no es rojo: r=%d g=%d b=%d", r, g, b)
	}
}
