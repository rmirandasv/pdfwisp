package usecase

import (
	"context"
	"fmt"
	"io"

	"github.com/rmirandasv/pdfwisp/internal/domain"
)

// ImageToPDF convierte un conjunto de imágenes en un único PDF.
type ImageToPDF struct {
	Converter domain.ImageToPDFer
}

// Run valida la solicitud y escribe el PDF de forma atómica.
func (u *ImageToPDF) Run(ctx context.Context, req domain.ImagesToPDFRequest, report func(domain.Progress)) error {
	if len(req.Files) == 0 {
		return fmt.Errorf("%w: no se seleccionaron imágenes", domain.ErrInvalidRequest)
	}
	if len(req.Files) > domain.MaxImages {
		return fmt.Errorf("%w: como máximo %d imágenes por conversión", domain.ErrInvalidRequest, domain.MaxImages)
	}
	if req.OutputPath == "" {
		return domain.ErrNoOutput
	}
	for _, file := range req.Files {
		if err := validateImage(file); err != nil {
			return err
		}
	}

	return writeAtomic(req.OutputPath, func(out io.Writer) error {
		return u.Converter.Convert(ctx, req, out, report)
	})
}
