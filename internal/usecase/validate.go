package usecase

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/rmirandasv/pdfwisp/internal/domain"
)

// pdfMagic es la firma de un documento PDF.
var pdfMagic = []byte("%PDF-")

// supportedImageExt son las extensiones de imagen aceptadas en el MVP.
var supportedImageExt = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".bmp": true, ".tif": true, ".tiff": true,
}

// validatePDF comprueba que el archivo existe, tiene un tamaño razonable y
// es realmente un PDF (por firma, no por extensión).
func validatePDF(path string) error {
	if path == "" {
		return fmt.Errorf("%w: no se indicó el archivo PDF", domain.ErrInvalidRequest)
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("%w: %s no se pudo abrir", domain.ErrInvalidRequest, filepath.Base(path))
	}
	if info.IsDir() {
		return fmt.Errorf("%w: %s es una carpeta", domain.ErrInvalidRequest, filepath.Base(path))
	}
	if info.Size() > domain.MaxFileSizeBytes {
		return fmt.Errorf("%w: %s (%s)", domain.ErrFileTooLarge, filepath.Base(path), humanSize(info.Size()))
	}
	if info.Size() == 0 {
		return fmt.Errorf("%w: %s está vacío", domain.ErrInvalidPDF, filepath.Base(path))
	}

	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("%w: %s no se pudo abrir", domain.ErrInvalidRequest, filepath.Base(path))
	}
	defer f.Close()

	head := make([]byte, len(pdfMagic))
	if _, err := f.Read(head); err != nil {
		return fmt.Errorf("%w: %s no se pudo leer", domain.ErrInvalidPDF, filepath.Base(path))
	}
	if string(head) != string(pdfMagic) {
		return fmt.Errorf("%w: %s no parece un PDF", domain.ErrInvalidPDF, filepath.Base(path))
	}
	return nil
}

// validateImage comprueba que el archivo existe, tiene un tamaño razonable y
// su extensión es una de las soportadas.
func validateImage(path string) error {
	if path == "" {
		return fmt.Errorf("%w: no se indicó el archivo de imagen", domain.ErrInvalidRequest)
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("%w: %s no se pudo abrir", domain.ErrInvalidRequest, filepath.Base(path))
	}
	if info.IsDir() {
		return fmt.Errorf("%w: %s es una carpeta", domain.ErrInvalidRequest, filepath.Base(path))
	}
	if info.Size() > domain.MaxFileSizeBytes {
		return fmt.Errorf("%w: %s (%s)", domain.ErrFileTooLarge, filepath.Base(path), humanSize(info.Size()))
	}
	if info.Size() == 0 {
		return fmt.Errorf("%w: %s está vacío", domain.ErrUnsupportedImag, filepath.Base(path))
	}
	ext := strings.ToLower(filepath.Ext(path))
	if !supportedImageExt[ext] {
		return fmt.Errorf("%w: %s (formatos admitidos: JPG, PNG, GIF, BMP, TIFF)", domain.ErrUnsupportedImag, filepath.Base(path))
	}
	return nil
}

// trimExt quita la extensión de un nombre de archivo.
func trimExt(name string) string {
	return strings.TrimSuffix(name, filepath.Ext(name))
}

// humanSize formatea un tamaño en bytes.
func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
