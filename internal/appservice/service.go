// Package appservice expone al frontend las operaciones de PDF Wisp.
package appservice

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/rmirandasv/pdfwisp/internal/domain"
	"github.com/rmirandasv/pdfwisp/internal/jobs"
	"github.com/rmirandasv/pdfwisp/internal/platform"
	"github.com/rmirandasv/pdfwisp/internal/usecase"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Service es el servicio Wails que el frontend consume.
type Service struct {
	jobs      *jobs.Manager
	images    *usecase.ImageToPDF
	render    *usecase.PDFToImages
	merge     *usecase.Merge
	split     *usecase.Split
	inspector domain.PDFInspector
	backend   string
	version   string
}

// New crea el servicio con sus dependencias.
func New(
	jobs *jobs.Manager,
	images *usecase.ImageToPDF,
	render *usecase.PDFToImages,
	merge *usecase.Merge,
	split *usecase.Split,
	inspector domain.PDFInspector,
	backend string,
	version string,
) *Service {
	return &Service{
		jobs:      jobs,
		images:    images,
		render:    render,
		merge:     merge,
		split:     split,
		inspector: inspector,
		backend:   backend,
		version:   version,
	}
}

// PDFInfo resume el contenido de un PDF.
type PDFInfo struct {
	Path      string           `json:"path"`
	Name      string           `json:"name"`
	FileSize  int64            `json:"fileSize"`
	PageCount int              `json:"pageCount"`
	PageSizes []domain.PageDim `json:"pageSizes"`
}

// BackendInfo describe el motor de render activo.
type BackendInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// StartImageToPDF lanza la conversión de imágenes a PDF.
func (s *Service) StartImageToPDF(req domain.ImagesToPDFRequest) (string, error) {
	if err := s.validateOutput(req.OutputPath); err != nil {
		return "", err
	}
	return s.jobs.Start("images-to-pdf", func(ctx context.Context, report func(domain.Progress)) error {
		return s.images.Run(ctx, req, report)
	}), nil
}

// StartPDFToImage lanza el render de un PDF a imágenes.
func (s *Service) StartPDFToImage(req domain.PDFToImagesRequest) (string, error) {
	return s.jobs.Start("pdf-to-images", func(ctx context.Context, report func(domain.Progress)) error {
		return s.render.Run(ctx, req, report)
	}), nil
}

// StartMerge lanza la combinación de varios PDF.
func (s *Service) StartMerge(req domain.MergeRequest) (string, error) {
	if err := s.validateOutput(req.OutputPath); err != nil {
		return "", err
	}
	return s.jobs.Start("merge", func(ctx context.Context, report func(domain.Progress)) error {
		return s.merge.Run(ctx, req, report)
	}), nil
}

// StartSplit lanza el particionado de un PDF.
func (s *Service) StartSplit(req domain.SplitRequest) (string, error) {
	return s.jobs.Start("split", func(ctx context.Context, report func(domain.Progress)) error {
		return s.split.Run(ctx, req, report)
	}), nil
}

// CancelJob cancela un trabajo en curso.
func (s *Service) CancelJob(jobID string) error {
	return s.jobs.Cancel(jobID)
}

// ListJobs devuelve los trabajos registrados.
func (s *Service) ListJobs() []jobs.Job {
	return s.jobs.List()
}

// PickImages abre el diálogo para elegir imágenes.
func (s *Service) PickImages() ([]string, error) {
	picker, err := s.filePicker()
	if err != nil {
		return nil, err
	}
	return picker.OpenFiles("Selecciona las imágenes", map[string][]string{
		"Imágenes": {"*.jpg", "*.jpeg", "*.png", "*.gif", "*.bmp", "*.tif", "*.tiff"},
	})
}

// PickPDFs abre el diálogo para elegir archivos PDF.
func (s *Service) PickPDFs() ([]string, error) {
	picker, err := s.filePicker()
	if err != nil {
		return nil, err
	}
	return picker.OpenFiles("Selecciona los archivos PDF", map[string][]string{
		"Documentos PDF": {"*.pdf"},
	})
}

// PickOutputPDF abre el diálogo para elegir dónde guardar un PDF.
func (s *Service) PickOutputPDF(defaultName string) (string, error) {
	picker, err := s.filePicker()
	if err != nil {
		return "", err
	}
	return picker.SaveFile("Guardar PDF", defaultName, map[string][]string{
		"Documentos PDF": {"*.pdf"},
	})
}

// PickOutputFolder abre el diálogo para elegir una carpeta de destino.
func (s *Service) PickOutputFolder() (string, error) {
	picker, err := s.filePicker()
	if err != nil {
		return "", err
	}
	return picker.OpenFolder("Selecciona la carpeta de destino")
}

// InspectPDF devuelve información del PDF (páginas y tamaños).
func (s *Service) InspectPDF(path string) (PDFInfo, error) {
	if path == "" {
		return PDFInfo{}, fmt.Errorf("%w: no se indicó el archivo PDF", domain.ErrInvalidRequest)
	}
	info, err := os.Stat(path)
	if err != nil {
		return PDFInfo{}, fmt.Errorf("%w: %s no se pudo abrir", domain.ErrInvalidRequest, filepath.Base(path))
	}
	count, err := s.inspector.PageCount(context.Background(), path)
	if err != nil {
		return PDFInfo{}, err
	}
	sizes, err := s.inspector.PageDims(context.Background(), path)
	if err != nil {
		sizes = nil
	}
	return PDFInfo{
		Path:      path,
		Name:      filepath.Base(path),
		FileSize:  info.Size(),
		PageCount: count,
		PageSizes: sizes,
	}, nil
}

// BackendInfo devuelve el motor de render activo.
func (s *Service) BackendInfo() BackendInfo {
	return BackendInfo{Name: s.backend, Version: s.version}
}

// filePicker construye el selector de archivos con los diálogos nativos.
func (s *Service) filePicker() (domain.FilePicker, error) {
	app := application.Get()
	if app == nil {
		return nil, fmt.Errorf("%w: los diálogos nativos aún no están disponibles", domain.ErrInvalidRequest)
	}
	return platform.NewPicker(app), nil
}

// validateOutput evita sobrescribir un archivo existente sin avisar.
func (s *Service) validateOutput(path string) error {
	if path == "" {
		return domain.ErrNoOutput
	}
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%w: %s", domain.ErrOutputExists, filepath.Base(path))
	}
	return nil
}
