package domain

import (
	"context"
	"errors"
	"image"
	"io"
)

// Límites de seguridad aplicados antes de reservar memoria.
const (
	MaxFileSizeBytes = 500 << 20 // 500 MB por archivo
	MaxPages         = 5000      // páginas por PDF
	MaxRenderSide    = 8000      // lado máximo del bitmap renderizado en píxeles
	MaxMergeFiles    = 200       // archivos por operación de combinación
	MaxImages        = 500       // imágenes por conversión
)

// Errores de dominio. La capa de UI los traduce a mensajes accionables.
var (
	ErrInvalidRequest  = errors.New("solicitud inválida")
	ErrInvalidPDF      = errors.New("el archivo no es un PDF válido")
	ErrEncryptedPDF    = errors.New("el PDF está protegido con contraseña")
	ErrTooManyPages    = errors.New("el PDF supera el límite de páginas")
	ErrUnsupportedImag = errors.New("formato de imagen no soportado")
	ErrRenderLimit     = errors.New("la página excede el límite de resolución")
	ErrCancelled       = errors.New("operación cancelada")
	ErrFileTooLarge    = errors.New("el archivo supera el tamaño máximo permitido")
	ErrNoOutput        = errors.New("no se indicó el destino de salida")
	ErrOutputExists    = errors.New("el archivo de salida ya existe")
)

// PageSizeKind define el tamaño de página del PDF generado.
type PageSizeKind string

const (
	PageSizeA4     PageSizeKind = "a4"
	PageSizeLetter PageSizeKind = "letter"
	PageSizeLegal  PageSizeKind = "legal"
	PageSizeFit    PageSizeKind = "fit" // la página se ajusta al tamaño de la imagen
)

// Orientation define la orientación de la página generada.
type Orientation string

const (
	OrientationAuto      Orientation = "auto"
	OrientationPortrait  Orientation = "portrait"
	OrientationLandscape Orientation = "landscape"
)

// FitMode define cómo se coloca la imagen dentro de la página.
type FitMode string

const (
	FitContain FitMode = "contain" // encaja completa dejando fondo blanco
	FitCover   FitMode = "cover"   // rellena la página recortando el sobrante
	FitStretch FitMode = "stretch" // deforma hasta llenar la página
)

// ImageFormat es el formato de salida de las imágenes renderizadas.
type ImageFormat string

const (
	ImageFormatPNG ImageFormat = "png"
	ImageFormatJPG ImageFormat = "jpg"
)

// SplitMode define la estrategia de particionado.
type SplitMode string

const (
	SplitEveryN  SplitMode = "every_n" // bloques de N páginas
	SplitRanges  SplitMode = "ranges"  // un archivo por rango
	SplitNumbers SplitMode = "numbers" // extrae páginas concretas en un único archivo
)

// ImagesToPDFRequest describe la conversión de imágenes a PDF.
type ImagesToPDFRequest struct {
	Files       []string      `json:"files"`
	PageSize    PageSizeKind  `json:"pageSize"`
	Orientation Orientation   `json:"orientation"`
	MarginMM    float64       `json:"marginMm"`
	Fit         FitMode       `json:"fit"`
	JPEGQuality int           `json:"jpegQuality"` // 0 = conservar el original sin recomprimir
	OutputPath  string        `json:"outputPath"`
}

// PDFToImagesRequest describe el render de un PDF a imágenes.
type PDFToImagesRequest struct {
	InputPath   string      `json:"inputPath"`
	Pages       string      `json:"pages"` // "all" o "1-3,5,8-10"
	Format      ImageFormat `json:"format"`
	DPI         int         `json:"dpi"`
	OutputDir   string      `json:"outputDir"`
	OutputZip   string      `json:"outputZip"`
	Transparent bool        `json:"transparent"`
}

// MergeRequest describe la combinación de varios PDF.
type MergeRequest struct {
	Files       []string `json:"files"`
	DividerPage bool     `json:"dividerPage"`
	OutputPath  string   `json:"outputPath"`
}

// SplitRequest describe el particionado de un PDF.
type SplitRequest struct {
	InputPath string    `json:"inputPath"`
	Mode      SplitMode `json:"mode"`
	EveryN    int       `json:"everyN"`
	Ranges    string    `json:"ranges"` // "1-3,5-7"
	OutputDir string    `json:"outputDir"`
	OutputZip string    `json:"outputZip"`
}

// Progress describe el avance de un job.
type Progress struct {
	JobID   string  `json:"jobId"`
	Kind    string  `json:"kind"`
	Current int     `json:"current"`
	Total   int     `json:"total"`
	Percent float64 `json:"percent"`
	Label   string  `json:"label"`
}

// PageDim son las dimensiones de una página, en puntos.
type PageDim struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// PDFInspector da acceso a los metadatos de un PDF.
type PDFInspector interface {
	PageCount(ctx context.Context, path string) (int, error)
	PageDims(ctx context.Context, path string) ([]PageDim, error)
}

// SplitSpec es la especificación normalizada de un particionado.
type SplitSpec struct {
	Mode   SplitMode
	EveryN int
	Ranges []PageRange
}

// PageRange es un rango inclusivo de páginas (base 1).
type PageRange struct {
	From int
	To   int
}

// ImageToPDFer convierte imágenes en un único PDF.
type ImageToPDFer interface {
	Convert(ctx context.Context, req ImagesToPDFRequest, out io.Writer, report func(Progress)) error
}

// PDFRenderer renderiza páginas de un PDF a imágenes.
type PDFRenderer interface {
	// PageCount devuelve el número de páginas del documento.
	PageCount(ctx context.Context, path string) (int, error)
	// RenderPages renderiza las páginas indicadas (base 1) y entrega cada
	// imagen mediante emit. El documento se abre una sola vez.
	RenderPages(ctx context.Context, path string, pages []int, dpi int, emit func(page int, img image.Image) error) error
	// Close libera el pool de PDFium.
	Close() error
}

// PDFMerger combina varios PDF en uno.
type PDFMerger interface {
	Merge(ctx context.Context, files []string, outPath string, dividerPage bool) error
}

// PDFSplitter parte un PDF en varios archivos dentro de outDir.
type PDFSplitter interface {
	Split(ctx context.Context, inPath, outDir, baseName string, spec SplitSpec) ([]string, error)
}

// FilePicker abstrae los diálogos nativos de archivos.
type FilePicker interface {
	OpenFiles(title string, filters map[string][]string) ([]string, error)
	SaveFile(title, defaultName string, filters map[string][]string) (string, error)
	OpenFolder(title string) (string, error)
}

// EventEmitter publica eventos hacia el frontend.
type EventEmitter interface {
	Emit(name string, data any)
}
