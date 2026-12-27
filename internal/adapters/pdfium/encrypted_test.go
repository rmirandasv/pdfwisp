package pdfium

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/rmirandasv/pdfwisp/internal/domain"
	"github.com/rmirandasv/pdfwisp/internal/testsupport"
)

// TestRenderEncryptedPDF comprueba que PDFium informa con claridad cuando el
// documento está protegido con contraseña.
func TestRenderEncryptedPDF(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "plano.pdf")
	locked := filepath.Join(dir, "cifrado.pdf")

	if err := testsupport.WritePDF(plain, []testsupport.PDFPage{
		testsupport.A4Page([3]uint8{255, 0, 0}),
	}); err != nil {
		t.Fatalf("crear PDF: %v", err)
	}
	if err := testsupport.EncryptPDF(plain, locked, "secreto"); err != nil {
		t.Fatalf("cifrar PDF: %v", err)
	}

	renderer, err := New()
	if err != nil {
		t.Fatalf("inicializar PDFium: %v", err)
	}
	defer renderer.Close()

	_, err = renderer.PageCount(context.Background(), locked)
	if err == nil {
		t.Fatal("se esperaba un error con un PDF cifrado")
	}
	if !errors.Is(err, domain.ErrEncryptedPDF) {
		t.Fatalf("error = %v, se esperaba ErrEncryptedPDF", err)
	}
}
