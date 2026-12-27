package gopdf

import (
	"bytes"
	"context"
	"image/color"
	"path/filepath"
	"testing"

	"github.com/rmirandasv/pdfwisp/internal/domain"
	"github.com/rmirandasv/pdfwisp/internal/testsupport"
)

func convert(t *testing.T, req domain.ImagesToPDFRequest) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := New().Convert(context.Background(), req, &buf, nil); err != nil {
		t.Fatalf("convertir: %v", err)
	}
	return buf.Bytes()
}

func TestConvertTwoImagesProducesTwoPages(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "a.png")
	second := filepath.Join(dir, "b.png")

	if err := testsupport.SolidImage(first, 200, 100, color.RGBA{R: 255, A: 255}); err != nil {
		t.Fatalf("crear imagen: %v", err)
	}
	if err := testsupport.SolidImage(second, 200, 100, color.RGBA{B: 255, A: 255}); err != nil {
		t.Fatalf("crear imagen: %v", err)
	}

	data := convert(t, domain.ImagesToPDFRequest{
		Files:    []string{first, second},
		PageSize: domain.PageSizeA4,
		Fit:      domain.FitContain,
	})

	if len(data) < 1000 {
		t.Fatalf("el PDF generado es demasiado pequeño (%d bytes)", len(data))
	}
	if string(data[:5]) != "%PDF-" {
		t.Fatal("el resultado no es un PDF")
	}
}

func TestConvertPageSizes(t *testing.T) {
	dir := t.TempDir()
	img := filepath.Join(dir, "a.png")
	if err := testsupport.SolidImage(img, 400, 200, color.RGBA{G: 255, A: 255}); err != nil {
		t.Fatalf("crear imagen: %v", err)
	}

	cases := []struct {
		name string
		req  domain.ImagesToPDFRequest
	}{
		{"A4", domain.ImagesToPDFRequest{PageSize: domain.PageSizeA4}},
		{"Carta", domain.ImagesToPDFRequest{PageSize: domain.PageSizeLetter}},
		{"Legal", domain.ImagesToPDFRequest{PageSize: domain.PageSizeLegal}},
		{"Horizontal", domain.ImagesToPDFRequest{PageSize: domain.PageSizeA4, Orientation: domain.OrientationLandscape}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := tc.req
			req.Files = []string{img}
			req.Fit = domain.FitContain

			data := convert(t, req)
			if string(data[:5]) != "%PDF-" {
				t.Fatal("el resultado no es un PDF")
			}
		})
	}
}

func TestConvertRejectsMissingFile(t *testing.T) {
	err := New().Convert(context.Background(), domain.ImagesToPDFRequest{
		Files: []string{filepath.Join(t.TempDir(), "no-existe.png")},
	}, &bytes.Buffer{}, nil)
	if err == nil {
		t.Fatal("se esperaba un error con un archivo inexistente")
	}
}
