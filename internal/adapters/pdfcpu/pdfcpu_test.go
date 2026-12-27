package pdfcpu

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/rmirandasv/pdfwisp/internal/domain"
	"github.com/rmirandasv/pdfwisp/internal/testsupport"
)

func TestPageCount(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.pdf")
	if err := testsupport.WritePDF(path, []testsupport.PDFPage{
		testsupport.A4Page([3]uint8{255, 0, 0}),
		testsupport.A4Page([3]uint8{0, 255, 0}),
	}); err != nil {
		t.Fatalf("crear PDF: %v", err)
	}

	count, err := New().PageCount(context.Background(), path)
	if err != nil {
		t.Fatalf("contar páginas: %v", err)
	}
	if count != 2 {
		t.Fatalf("páginas = %d, se esperaban 2", count)
	}
}

func TestMergeKeepsOrder(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "a.pdf")
	second := filepath.Join(dir, "b.pdf")

	if err := testsupport.WritePDF(first, []testsupport.PDFPage{
		testsupport.A4Page([3]uint8{255, 0, 0}),
		testsupport.A4Page([3]uint8{255, 0, 0}),
	}); err != nil {
		t.Fatalf("crear PDF a: %v", err)
	}

	letter := testsupport.PDFPage{Width: 612, Height: 792, Fill: [3]uint8{0, 0, 255}}
	if err := testsupport.WritePDF(second, []testsupport.PDFPage{letter}); err != nil {
		t.Fatalf("crear PDF b: %v", err)
	}

	out := filepath.Join(dir, "merged.pdf")
	if err := New().Merge(context.Background(), []string{first, second}, out, false); err != nil {
		t.Fatalf("combinar: %v", err)
	}

	engine := New()
	count, err := engine.PageCount(context.Background(), out)
	if err != nil {
		t.Fatalf("contar páginas: %v", err)
	}
	if count != 3 {
		t.Fatalf("páginas = %d, se esperaban 3", count)
	}

	dims, err := engine.PageDims(context.Background(), out)
	if err != nil {
		t.Fatalf("dimensiones: %v", err)
	}
	if len(dims) != 3 {
		t.Fatalf("dimensiones = %d, se esperaban 3", len(dims))
	}
	// Las dos primeras páginas vienen del PDF A4 y la última del PDF Carta.
	if dims[0].Width != 595 || dims[1].Width != 595 {
		t.Fatalf("orden incorrecto: %+v", dims)
	}
	if dims[2].Width != 612 {
		t.Fatalf("orden incorrecto: %+v", dims)
	}
}

func TestSplitEveryN(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.pdf")

	pages := make([]testsupport.PDFPage, 0, 10)
	for i := 0; i < 10; i++ {
		pages = append(pages, testsupport.A4Page([3]uint8{0, 0, 0}))
	}
	if err := testsupport.WritePDF(path, pages); err != nil {
		t.Fatalf("crear PDF: %v", err)
	}

	outDir := filepath.Join(dir, "out")
	if _, err := New().Split(context.Background(), path, outDir, "doc", domain.SplitSpec{Mode: domain.SplitEveryN, EveryN: 3}); err != nil {
		t.Fatalf("partir: %v", err)
	}

	engine := New()
	expected := []int{3, 3, 3, 1}
	for i, want := range expected {
		file := filepath.Join(outDir, "doc-parte-"+pad(i+1)+".pdf")
		count, err := engine.PageCount(context.Background(), file)
		if err != nil {
			t.Fatalf("contar %s: %v", file, err)
		}
		if count != want {
			t.Fatalf("%s tiene %d páginas, se esperaban %d", file, count, want)
		}
	}
}

func TestSplitRanges(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.pdf")

	pages := make([]testsupport.PDFPage, 0, 8)
	for i := 0; i < 8; i++ {
		pages = append(pages, testsupport.A4Page([3]uint8{0, 0, 0}))
	}
	if err := testsupport.WritePDF(path, pages); err != nil {
		t.Fatalf("crear PDF: %v", err)
	}

	outDir := filepath.Join(dir, "out")
	spec := domain.SplitSpec{Mode: domain.SplitRanges, Ranges: []domain.PageRange{{From: 1, To: 3}, {From: 5, To: 7}}}
	if _, err := New().Split(context.Background(), path, outDir, "doc", spec); err != nil {
		t.Fatalf("partir: %v", err)
	}

	engine := New()
	for i, want := range []int{3, 3} {
		file := filepath.Join(outDir, "doc-parte-"+pad(i+1)+".pdf")
		count, err := engine.PageCount(context.Background(), file)
		if err != nil {
			t.Fatalf("contar %s: %v", file, err)
		}
		if count != want {
			t.Fatalf("%s tiene %d páginas, se esperaban %d", file, count, want)
		}
	}
}

func TestSplitNumbers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.pdf")

	pages := make([]testsupport.PDFPage, 0, 6)
	for i := 0; i < 6; i++ {
		pages = append(pages, testsupport.A4Page([3]uint8{0, 0, 0}))
	}
	if err := testsupport.WritePDF(path, pages); err != nil {
		t.Fatalf("crear PDF: %v", err)
	}

	outDir := filepath.Join(dir, "out")
	spec := domain.SplitSpec{Mode: domain.SplitNumbers, Ranges: []domain.PageRange{{From: 2, To: 2}, {From: 5, To: 5}}}
	if _, err := New().Split(context.Background(), path, outDir, "doc", spec); err != nil {
		t.Fatalf("partir: %v", err)
	}

	file := filepath.Join(outDir, "doc-parte-01.pdf")
	count, err := New().PageCount(context.Background(), file)
	if err != nil {
		t.Fatalf("contar %s: %v", file, err)
	}
	if count != 2 {
		t.Fatalf("%s tiene %d páginas, se esperaban 2", file, count)
	}
}

func pad(n int) string {
	if n < 10 {
		return "0" + string(rune('0'+n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}
