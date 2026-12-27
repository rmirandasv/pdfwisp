package usecase

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"path/filepath"

	"github.com/rmirandasv/pdfwisp/internal/domain"
)

// PDFToImages renderiza las páginas de un PDF a imágenes.
type PDFToImages struct {
	Renderer domain.PDFRenderer
}

// Run valida la solicitud, renderiza las páginas y guarda el resultado.
func (u *PDFToImages) Run(ctx context.Context, req domain.PDFToImagesRequest, report func(domain.Progress)) error {
	if err := validatePDF(req.InputPath); err != nil {
		return err
	}
	if req.OutputDir == "" && req.OutputZip == "" {
		return domain.ErrNoOutput
	}

	dpi := req.DPI
	if dpi <= 0 {
		dpi = 150
	}
	if dpi < 36 || dpi > 600 {
		return fmt.Errorf("%w: el DPI debe estar entre 36 y 600", domain.ErrInvalidRequest)
	}

	format := req.Format
	if format == "" {
		format = domain.ImageFormatPNG
	}
	if format != domain.ImageFormatPNG && format != domain.ImageFormatJPG {
		return fmt.Errorf("%w: formato de imagen desconocido %q", domain.ErrInvalidRequest, format)
	}

	count, err := u.Renderer.PageCount(ctx, req.InputPath)
	if err != nil {
		return err
	}
	if count > domain.MaxPages {
		return fmt.Errorf("%w: %d páginas", domain.ErrTooManyPages, count)
	}

	pages, err := domain.ParseSelection(req.Pages, count)
	if err != nil {
		return err
	}

	out, err := newSink(req.OutputDir, req.OutputZip)
	if err != nil {
		return err
	}
	defer out.Close()

	base := baseName(req.InputPath)
	ext := string(format)

	err = u.Renderer.RenderPages(ctx, req.InputPath, pages, dpi, func(page int, img image.Image) error {
		data, err := encodeImage(img, format)
		if err != nil {
			return err
		}
		name := fmt.Sprintf("%s-%03d.%s", base, page, ext)
		if err := out.Write(name, data); err != nil {
			return err
		}
		if report != nil {
			report(domain.Progress{
				Current: page,
				Total:   len(pages),
				Percent: float64(page) / float64(len(pages)) * 100,
				Label:   name,
			})
		}
		return nil
	})
	if err != nil {
		return err
	}

	return out.Close()
}

func encodeImage(img image.Image, format domain.ImageFormat) ([]byte, error) {
	switch format {
	case domain.ImageFormatJPG:
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 92}); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	default:
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	}
}

// baseName devuelve el nombre del archivo sin ruta ni extensión.
func baseName(path string) string {
	base := filepath.Base(path)
	return trimExt(base)
}
