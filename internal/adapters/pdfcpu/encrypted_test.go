package pdfcpu

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/rmirandasv/pdfwisp/internal/domain"
	"github.com/rmirandasv/pdfwisp/internal/testsupport"
)

// TestEncryptedPDFReportsClearError comprueba que un PDF protegido con
// contraseña produce un error comprensible y no un fallo genérico.
func TestEncryptedPDFReportsClearError(t *testing.T) {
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

	err := New().Merge(context.Background(), []string{locked, plain}, filepath.Join(dir, "salida.pdf"), false)
	if err == nil {
		t.Fatal("se esperaba un error al combinar un PDF cifrado")
	}
	if !errors.Is(err, domain.ErrEncryptedPDF) {
		t.Fatalf("error = %v, se esperaba ErrEncryptedPDF", err)
	}
}
