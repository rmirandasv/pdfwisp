package usecase

import (
	"context"
	"errors"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/rmirandasv/pdfwisp/internal/adapters/gopdf"
	"github.com/rmirandasv/pdfwisp/internal/adapters/pdfcpu"
	"github.com/rmirandasv/pdfwisp/internal/adapters/pdfium"
	"github.com/rmirandasv/pdfwisp/internal/domain"
	"github.com/rmirandasv/pdfwisp/internal/testsupport"
)

// TestImagesToPDFThenRender recorre el camino completo: imágenes → PDF →
// imagen renderizada, comprobando que la imagen queda colocada y orientada
// correctamente en la página.
func TestImagesToPDFThenRender(t *testing.T) {
	dir := t.TempDir()
	img := filepath.Join(dir, "split.png")
	if err := testsupport.SplitImage(img, 200, 100); err != nil {
		t.Fatalf("crear imagen: %v", err)
	}

	output := filepath.Join(dir, "salida.pdf")
	converter := &ImageToPDF{Converter: gopdf.New()}
	if err := converter.Run(context.Background(), domain.ImagesToPDFRequest{
		Files:      []string{img},
		PageSize:   domain.PageSizeA4,
		Fit:        domain.FitStretch,
		MarginMM:   0,
		OutputPath: output,
	}, nil); err != nil {
		t.Fatalf("convertir: %v", err)
	}

	if _, err := os.Stat(output); err != nil {
		t.Fatalf("no se generó el PDF: %v", err)
	}

	renderer, err := pdfium.New()
	if err != nil {
		t.Fatalf("inicializar PDFium: %v", err)
	}
	defer renderer.Close()

	var rendered image.Image
	err = renderer.RenderPages(context.Background(), output, []int{1}, 72, func(page int, img image.Image) error {
		rendered = img
		return nil
	})
	if err != nil {
		t.Fatalf("renderizar: %v", err)
	}
	if rendered == nil {
		t.Fatal("no se renderizó la página")
	}

	bounds := rendered.Bounds()
	left := rendered.At(bounds.Dx()/4, bounds.Dy()/2)
	right := rendered.At(bounds.Dx()*3/4, bounds.Dy()/2)

	lr, lg, lb, _ := left.RGBA()
	rr, rg, rb, _ := right.RGBA()

	if lr < 0x8000 || lg > 0x8000 || lb > 0x8000 {
		t.Fatalf("la parte izquierda debería ser roja: r=%d g=%d b=%d", lr, lg, lb)
	}
	if rr > 0x8000 || rg > 0x8000 || rb < 0x8000 {
		t.Fatalf("la parte derecha debería ser azul: r=%d g=%d b=%d", rr, rg, rb)
	}
}

// TestMergeFlow comprueba la combinación completa a través del caso de uso.
func TestMergeFlow(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "a.pdf")
	second := filepath.Join(dir, "b.pdf")

	if err := testsupport.WritePDF(first, []testsupport.PDFPage{
		testsupport.A4Page([3]uint8{255, 0, 0}),
	}); err != nil {
		t.Fatalf("crear PDF: %v", err)
	}
	if err := testsupport.WritePDF(second, []testsupport.PDFPage{
		testsupport.A4Page([3]uint8{0, 255, 0}),
		testsupport.A4Page([3]uint8{0, 255, 0}),
	}); err != nil {
		t.Fatalf("crear PDF: %v", err)
	}

	output := filepath.Join(dir, "merged.pdf")
	engine := pdfcpu.New()
	merger := &Merge{Merger: engine}
	if err := merger.Run(context.Background(), domain.MergeRequest{
		Files:      []string{first, second},
		OutputPath: output,
	}, nil); err != nil {
		t.Fatalf("combinar: %v", err)
	}

	count, err := engine.PageCount(context.Background(), output)
	if err != nil {
		t.Fatalf("contar páginas: %v", err)
	}
	if count != 3 {
		t.Fatalf("páginas = %d, se esperaban 3", count)
	}
}

// TestPDFToImagesFlow comprueba el render a imágenes y el nombre de salida.
func TestPDFToImagesFlow(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "doc.pdf")
	if err := testsupport.WritePDF(input, []testsupport.PDFPage{
		testsupport.A4Page([3]uint8{255, 0, 0}),
		testsupport.A4Page([3]uint8{0, 255, 0}),
	}); err != nil {
		t.Fatalf("crear PDF: %v", err)
	}

	renderer, err := pdfium.New()
	if err != nil {
		t.Fatalf("inicializar PDFium: %v", err)
	}
	defer renderer.Close()

	outDir := filepath.Join(dir, "salida")
	rendererUC := &PDFToImages{Renderer: renderer}
	if err := rendererUC.Run(context.Background(), domain.PDFToImagesRequest{
		InputPath: input,
		Pages:     "all",
		Format:    domain.ImageFormatPNG,
		DPI:       72,
		OutputDir: outDir,
	}, nil); err != nil {
		t.Fatalf("convertir a imágenes: %v", err)
	}

	for _, name := range []string{"doc-001.png", "doc-002.png"} {
		info, err := os.Stat(filepath.Join(outDir, name))
		if err != nil {
			t.Fatalf("falta %s: %v", name, err)
		}
		if info.Size() == 0 {
			t.Fatalf("%s está vacío", name)
		}
	}
}

// TestPDFToImagesZip comprueba la salida empaquetada.
func TestPDFToImagesZip(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "doc.pdf")
	if err := testsupport.WritePDF(input, []testsupport.PDFPage{
		testsupport.A4Page([3]uint8{255, 0, 0}),
	}); err != nil {
		t.Fatalf("crear PDF: %v", err)
	}

	renderer, err := pdfium.New()
	if err != nil {
		t.Fatalf("inicializar PDFium: %v", err)
	}
	defer renderer.Close()

	zipPath := filepath.Join(dir, "paginas.zip")
	rendererUC := &PDFToImages{Renderer: renderer}
	if err := rendererUC.Run(context.Background(), domain.PDFToImagesRequest{
		InputPath: input,
		Pages:     "all",
		Format:    domain.ImageFormatJPG,
		DPI:       72,
		OutputZip: zipPath,
	}, nil); err != nil {
		t.Fatalf("convertir a imágenes: %v", err)
	}

	info, err := os.Stat(zipPath)
	if err != nil {
		t.Fatalf("no se generó el ZIP: %v", err)
	}
	if info.Size() == 0 {
		t.Fatal("el ZIP está vacío")
	}
}

// TestSplitFlow comprueba el particionado a través del caso de uso.
func TestSplitFlow(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "doc.pdf")

	pages := make([]testsupport.PDFPage, 0, 6)
	for i := 0; i < 6; i++ {
		pages = append(pages, testsupport.A4Page([3]uint8{0, 0, 0}))
	}
	if err := testsupport.WritePDF(input, pages); err != nil {
		t.Fatalf("crear PDF: %v", err)
	}

	outDir := filepath.Join(dir, "partes")
	engine := pdfcpu.New()
	splitter := &Split{Splitter: engine}
	if err := splitter.Run(context.Background(), domain.SplitRequest{
		InputPath: input,
		Mode:      domain.SplitEveryN,
		EveryN:    2,
		OutputDir: outDir,
	}, nil); err != nil {
		t.Fatalf("partir: %v", err)
	}

	for _, name := range []string{"doc-parte-01.pdf", "doc-parte-02.pdf", "doc-parte-03.pdf"} {
		if _, err := os.Stat(filepath.Join(outDir, name)); err != nil {
			t.Fatalf("falta %s: %v", name, err)
		}
	}
}

// TestRejectsNonPDF comprueba la validación de la entrada.
func TestRejectsNonPDF(t *testing.T) {
	dir := t.TempDir()
	notPDF := filepath.Join(dir, "texto.txt")
	if err := os.WriteFile(notPDF, []byte("esto no es un PDF"), 0o644); err != nil {
		t.Fatalf("crear archivo: %v", err)
	}

	merger := &Merge{Merger: pdfcpu.New()}
	err := merger.Run(context.Background(), domain.MergeRequest{
		Files:      []string{notPDF, notPDF},
		OutputPath: filepath.Join(dir, "salida.pdf"),
	}, nil)
	if !errors.Is(err, domain.ErrInvalidPDF) {
		t.Fatalf("error = %v, se esperaba ErrInvalidPDF", err)
	}
}

// TestRequiresOutput comprueba que la salida es obligatoria.
func TestRequiresOutput(t *testing.T) {
	merger := &Merge{Merger: pdfcpu.New()}
	err := merger.Run(context.Background(), domain.MergeRequest{
		Files: []string{"a.pdf", "b.pdf"},
	}, nil)
	if !errors.Is(err, domain.ErrNoOutput) {
		t.Fatalf("error = %v, se esperaba ErrNoOutput", err)
	}
}
