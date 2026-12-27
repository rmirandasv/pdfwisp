package usecase

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/rmirandasv/pdfwisp/internal/domain"
)

// Merge combina varios PDF en uno solo.
type Merge struct {
	Merger domain.PDFMerger
}

// Run valida los archivos de entrada y genera el PDF combinado.
func (u *Merge) Run(ctx context.Context, req domain.MergeRequest, report func(domain.Progress)) error {
	if len(req.Files) < 2 {
		return fmt.Errorf("%w: se necesitan al menos dos PDF para combinar", domain.ErrInvalidRequest)
	}
	if len(req.Files) > domain.MaxMergeFiles {
		return fmt.Errorf("%w: como máximo %d archivos por combinación", domain.ErrInvalidRequest, domain.MaxMergeFiles)
	}
	if req.OutputPath == "" {
		return domain.ErrNoOutput
	}
	for _, file := range req.Files {
		if err := validatePDF(file); err != nil {
			return err
		}
	}

	dir := filepath.Dir(req.OutputPath)
	tmp, err := os.CreateTemp(dir, ".pdfwisp-tmp-*.pdf")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	tmp.Close()
	defer os.Remove(tmpPath)

	if report != nil {
		report(domain.Progress{Current: 0, Total: len(req.Files), Label: "Combinando"})
	}

	if err := u.Merger.Merge(ctx, req.Files, tmpPath, req.DividerPage); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, req.OutputPath); err != nil {
		return fmt.Errorf("no se pudo guardar %s: %w", req.OutputPath, err)
	}

	if report != nil {
		report(domain.Progress{
			Current: len(req.Files),
			Total:   len(req.Files),
			Percent: 100,
			Label:   filepath.Base(req.OutputPath),
		})
	}
	return nil
}
