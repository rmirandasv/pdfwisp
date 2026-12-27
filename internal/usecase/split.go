package usecase

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/rmirandasv/pdfwisp/internal/domain"
)

// Split parte un PDF en varios archivos.
type Split struct {
	Splitter domain.PDFSplitter
}

// Run valida la solicitud, parte el documento y guarda las partes.
func (u *Split) Run(ctx context.Context, req domain.SplitRequest, report func(domain.Progress)) error {
	if err := validatePDF(req.InputPath); err != nil {
		return err
	}
	if req.OutputDir == "" && req.OutputZip == "" {
		return domain.ErrNoOutput
	}

	spec, err := u.buildSpec(req)
	if err != nil {
		return err
	}

	base := baseName(req.InputPath)

	if req.OutputZip != "" {
		tmpDir, err := os.MkdirTemp("", "pdfwisp-split-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmpDir)

		files, err := u.Splitter.Split(ctx, req.InputPath, tmpDir, base, spec)
		if err != nil {
			return err
		}
		if report != nil {
			report(domain.Progress{Current: len(files), Total: len(files), Percent: 100, Label: filepath.Base(req.OutputZip)})
		}
		return zipFiles(files, req.OutputZip)
	}

	if err := os.MkdirAll(req.OutputDir, 0o755); err != nil {
		return err
	}

	files, err := u.Splitter.Split(ctx, req.InputPath, req.OutputDir, base, spec)
	if err != nil {
		return err
	}
	if report != nil {
		report(domain.Progress{Current: len(files), Total: len(files), Percent: 100, Label: filepath.Base(req.OutputDir)})
	}
	return nil
}

// buildSpec normaliza la solicitud de particionado.
func (u *Split) buildSpec(req domain.SplitRequest) (domain.SplitSpec, error) {
	switch req.Mode {
	case domain.SplitEveryN:
		if req.EveryN < 1 {
			return domain.SplitSpec{}, fmt.Errorf("%w: el número de páginas por archivo debe ser mayor que cero", domain.ErrInvalidRequest)
		}
		return domain.SplitSpec{Mode: domain.SplitEveryN, EveryN: req.EveryN}, nil
	case domain.SplitRanges:
		ranges, err := domain.ParseRanges(req.Ranges)
		if err != nil {
			return domain.SplitSpec{}, err
		}
		return domain.SplitSpec{Mode: domain.SplitRanges, Ranges: ranges}, nil
	case domain.SplitNumbers:
		ranges, err := domain.ParseRanges(req.Ranges)
		if err != nil {
			return domain.SplitSpec{}, err
		}
		return domain.SplitSpec{Mode: domain.SplitNumbers, Ranges: ranges}, nil
	case "":
		return domain.SplitSpec{}, fmt.Errorf("%w: no se indicó el modo de particionado", domain.ErrInvalidRequest)
	default:
		return domain.SplitSpec{}, fmt.Errorf("%w: modo de particionado desconocido %q", domain.ErrInvalidRequest, req.Mode)
	}
}
