package pdfcpu

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/rmirandasv/pdfwisp/internal/domain"
)

// Adapter implementa los puertos de pdfcpu (Apache-2.0).
type Adapter struct{}

// New devuelve un adaptador listo para usar.
func New() *Adapter { return &Adapter{} }

func configuration() *model.Configuration { return model.NewDefaultConfiguration() }

// Translate convierte los errores de pdfcpu en errores de dominio con un
// mensaje comprensible para el usuario final.
func Translate(err error) error {
	if err == nil {
		return nil
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "encrypted"), strings.Contains(msg, "password"):
		return fmt.Errorf("%w (%s)", domain.ErrEncryptedPDF, err)
	case strings.Contains(msg, "outside 1.."), strings.Contains(msg, "invalid page"):
		return fmt.Errorf("%w: %s", domain.ErrInvalidRequest, err)
	}
	return err
}

// PageCount devuelve el número de páginas del documento.
func (a *Adapter) PageCount(ctx context.Context, path string) (int, error) {
	count, err := api.PageCountFile(ctx, path)
	if err != nil {
		return 0, Translate(err)
	}
	return count, nil
}

// PageDims devuelve las dimensiones de cada página, en puntos.
func (a *Adapter) PageDims(ctx context.Context, path string) ([]domain.PageDim, error) {
	dims, err := api.PageDimsFile(ctx, path)
	if err != nil {
		return nil, Translate(err)
	}
	out := make([]domain.PageDim, 0, len(dims))
	for _, d := range dims {
		out = append(out, domain.PageDim{Width: d.Width, Height: d.Height})
	}
	return out, nil
}

// Merge combina los PDF indicados en outPath.
func (a *Adapter) Merge(ctx context.Context, files []string, outPath string, dividerPage bool) error {
	if err := api.MergeCreateFile(ctx, files, outPath, dividerPage, configuration()); err != nil {
		return Translate(err)
	}
	return nil
}

// Split parte el documento en varios archivos dentro de outDir.
// Cada parte se escribe de forma atómica y se nombra
// "<base>-parte-01.pdf", "<base>-parte-02.pdf"...
func (a *Adapter) Split(ctx context.Context, inPath, outDir, baseName string, spec domain.SplitSpec) ([]string, error) {
	f, err := os.Open(inPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// ReadValidateAndOptimize deja el contexto validado y con el número de
	// de páginas disponible, a diferencia de ReadContext.
	ctxPDF, err := api.ReadValidateAndOptimize(ctx, f, configuration(), nil)
	if err != nil {
		return nil, Translate(err)
	}

	pageCount := ctxPDF.PageCount
	if pageCount > domain.MaxPages {
		return nil, fmt.Errorf("%w: %d páginas", domain.ErrTooManyPages, pageCount)
	}

	var parts []domain.PageRange
	switch spec.Mode {
	case domain.SplitEveryN:
		parts = domain.Spans(pageCount, spec.EveryN)
	case domain.SplitRanges:
		parts = spec.Ranges
	case domain.SplitNumbers:
		// Todas las páginas indicadas en un único archivo.
		parts = []domain.PageRange{{From: 1, To: pageCount}}
	default:
		return nil, fmt.Errorf("%w: modo de particionado desconocido %q", domain.ErrInvalidRequest, spec.Mode)
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}

	var written []string
	for i, part := range parts {
		if err := ctx.Err(); err != nil {
			return written, domain.ErrCancelled
		}

		var selection []int
		if spec.Mode == domain.SplitNumbers {
			for _, r := range spec.Ranges {
				selection = append(selection, r.Pages(pageCount)...)
			}
		} else {
			selection = api.PagesForPageRange(part.From, part.To)
		}

		newCtx, err := pdfcpu.ExtractPages(ctx, ctxPDF, selection, false)
		if err != nil {
			return written, Translate(err)
		}

		var buf bytes.Buffer
		if err := api.WriteContext(ctx, newCtx, &buf); err != nil {
			return written, Translate(err)
		}

		name := fmt.Sprintf("%s-parte-%02d.pdf", baseName, i+1)
		target := filepath.Join(outDir, name)
		if err := os.WriteFile(target, buf.Bytes(), 0o644); err != nil {
			return written, err
		}
		written = append(written, target)
	}
	return written, nil
}
