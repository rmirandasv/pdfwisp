// Package gopdf convierte imágenes en documentos PDF.
package gopdf

import (
	"context"
	"fmt"
	"image"
	_ "image/jpeg" // registra el decodificador JPEG
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/signintech/gopdf"
	"github.com/rmirandasv/pdfwisp/internal/domain"
	"github.com/rmirandasv/pdfwisp/internal/imagemeta"
	_ "golang.org/x/image/bmp"  // registra el decodificador BMP
	_ "golang.org/x/image/tiff" // registra el decodificador TIFF
)

const (
	pointsPerInch = 72.0
	// defaultDPI es la resolución con la que se interpreta el tamaño en
	// píxeles de una imagen al construir la página.
	defaultDPI = 96.0
	mmToPoints  = 72.0 / 25.4
	// maxPixels limita la memoria usada al decodificar una imagen.
	maxPixels = 60_000_000
)

// Adapter implementa el puerto ImageToPDFer usando gopdf (MIT).
type Adapter struct{}

// New devuelve un adaptador listo para usar.
func New() *Adapter { return &Adapter{} }

// preparedImage describe una imagen ya preparada para incrustarse.
type preparedImage struct {
	path   string // archivo a incrustar (original o temporal)
	width  int    // píxeles
	height int    // píxeles
}

// Convert genera un PDF con una página por imagen.
func (a *Adapter) Convert(ctx context.Context, req domain.ImagesToPDFRequest, out io.Writer, report func(domain.Progress)) error {
	pdf := gopdf.GoPdf{}
	pdf.Start(gopdf.Config{
		Unit:     gopdf.UnitPT,
		PageSize: gopdf.Rect{W: 595, H: 842}, // A4 por defecto
		Image: gopdf.ImageConfig{
			MaxPngDecompressedSize: 512 << 20,
		},
	})

	tmpDir, err := os.MkdirTemp("", "pdfwisp-img-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	for i, file := range req.Files {
		if err := ctx.Err(); err != nil {
			return domain.ErrCancelled
		}

		img, err := inspectImage(file)
		if err != nil {
			return err
		}

		pageW, pageH, err := pageSize(req.PageSize, img.width, img.height, req.Orientation)
		if err != nil {
			return err
		}

		margin := req.MarginMM * mmToPoints
		contentW := pageW - 2*margin
		contentH := pageH - 2*margin
		if contentW <= 0 || contentH <= 0 {
			return fmt.Errorf("%w: los márgenes (%g mm) no caben en la página", domain.ErrInvalidRequest, req.MarginMM)
		}

		prepared, err := prepareImage(file, img, tmpDir, i, req, contentW/contentH)
		if err != nil {
			return err
		}

		placement, err := placeImage(req.Fit, prepared, margin, contentW, contentH)
		if err != nil {
			return err
		}

		pageRect := gopdf.Rect{W: pageW, H: pageH}
		pdf.AddPageWithOption(gopdf.PageOption{PageSize: &pageRect})
		if err := pdf.Image(prepared.path, placement.x, placement.y, &gopdf.Rect{W: placement.w, H: placement.h}); err != nil {
			return fmt.Errorf("%w: %s no se pudo incrustar: %v", domain.ErrUnsupportedImag, filepath.Base(file), err)
		}

		if report != nil {
			report(domain.Progress{
				Current: i + 1,
				Total:   len(req.Files),
				Percent: float64(i+1) / float64(len(req.Files)) * 100,
				Label:   filepath.Base(file),
			})
		}
	}

	if _, err := pdf.WriteTo(out); err != nil {
		return err
	}
	return nil
}

// sourceImage son los datos mínimos de una imagen leída del disco.
type sourceImage struct {
	width       int
	height      int
	format      string
	orientation int
}

func inspectImage(path string) (sourceImage, error) {
	f, err := os.Open(path)
	if err != nil {
		return sourceImage{}, fmt.Errorf("%w: %s no se pudo abrir", domain.ErrInvalidRequest, filepath.Base(path))
	}
	defer f.Close()

	cfg, format, err := image.DecodeConfig(f)
	if err != nil {
		return sourceImage{}, fmt.Errorf("%w: %s no es una imagen válida", domain.ErrUnsupportedImag, filepath.Base(path))
	}
	if int64(cfg.Width)*int64(cfg.Height) > maxPixels {
		return sourceImage{}, fmt.Errorf("%w: %s es demasiado grande (%dx%d)", domain.ErrRenderLimit, filepath.Base(path), cfg.Width, cfg.Height)
	}

	orientation := 1
	if format == "jpeg" {
		if o, err := imagemeta.Orientation(path); err == nil {
			orientation = o
		}
	}

	return sourceImage{width: cfg.Width, height: cfg.Height, format: format, orientation: orientation}, nil
}

// prepareImage decide si la imagen puede incrustarse tal cual o si hay que
// rotarla, recortarla o convertirla a PNG.
func prepareImage(path string, src sourceImage, tmpDir string, index int, req domain.ImagesToPDFRequest, targetAspect float64) (preparedImage, error) {
	needsCrop := req.Fit == domain.FitCover && !aspectMatches(src.width, src.height, targetAspect)
	needsRotate := src.orientation != 1
	needsConvert := src.format != "jpeg" && src.format != "png"

	if !needsCrop && !needsRotate && !needsConvert {
		return preparedImage{path: path, width: src.width, height: src.height}, nil
	}

	img, err := decodeImage(path)
	if err != nil {
		return preparedImage{}, err
	}

	if needsRotate {
		img = rotateImage(img, src.orientation)
	}
	if needsCrop {
		img = cropToAspect(img, targetAspect)
	}

	out := filepath.Join(tmpDir, fmt.Sprintf("img-%03d.png", index))
	if err := writeImage(out, img, req.JPEGQuality); err != nil {
		return preparedImage{}, err
	}

	bounds := img.Bounds()
	return preparedImage{path: out, width: bounds.Dx(), height: bounds.Dy()}, nil
}

func decodeImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %s no se pudo abrir", domain.ErrInvalidRequest, filepath.Base(path))
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%w: %s no se pudo decodificar", domain.ErrUnsupportedImag, filepath.Base(path))
	}
	return img, nil
}

func writeImage(path string, img image.Image, jpegQuality int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	if err := png.Encode(f, img); err != nil {
		return err
	}
	return nil
}

// rotateImage aplica la rotación indicada por la etiqueta EXIF.
func rotateImage(img image.Image, orientation int) image.Image {
	switch orientation {
	case 2:
		return flipHorizontal(img)
	case 3:
		return rotate180(img)
	case 4:
		return flipVertical(img)
	case 5:
		return flipHorizontal(rotate90(img))
	case 6:
		return rotate90(img)
	case 7:
		return flipHorizontal(rotate270(img))
	case 8:
		return rotate270(img)
	default:
		return img
	}
}

func newImage(w, h int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	return dst
}

func rotate90(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := newImage(h, w)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(h-1-y, x, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func rotate270(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := newImage(h, w)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(y, w-1-x, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func rotate180(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := newImage(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(w-1-x, h-1-y, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func flipHorizontal(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := newImage(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(w-1-x, y, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func flipVertical(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := newImage(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, h-1-y, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

// cropToAspect recorta la imagen por el centro para ajustarla a la relación
// de aspecto solicitada.
func cropToAspect(img image.Image, aspect float64) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 0 || h == 0 {
		return img
	}

	srcAspect := float64(w) / float64(h)
	var rect image.Rectangle
	if srcAspect > aspect {
		cropW := int(math.Round(float64(h) * aspect))
		if cropW < 1 {
			cropW = 1
		}
		x := (w - cropW) / 2
		rect = image.Rect(b.Min.X+x, b.Min.Y, b.Min.X+x+cropW, b.Min.Y+h)
	} else {
		cropH := int(math.Round(float64(w) / aspect))
		if cropH < 1 {
			cropH = 1
		}
		y := (h - cropH) / 2
		rect = image.Rect(b.Min.X, b.Min.Y+y, b.Min.X+w, b.Min.Y+y+cropH)
	}

	dst := newImage(rect.Dx(), rect.Dy())
	for y := 0; y < rect.Dy(); y++ {
		for x := 0; x < rect.Dx(); x++ {
			dst.Set(x, y, img.At(rect.Min.X+x, rect.Min.Y+y))
		}
	}
	return dst
}

func aspectMatches(w, h int, aspect float64) bool {
	if w == 0 || h == 0 {
		return true
	}
	return math.Abs(float64(w)/float64(h)-aspect) < 0.001
}

// placement es la posición y tamaño de la imagen en la página, en puntos.
type placement struct {
	x, y, w, h float64
}

// placeImage calcula dónde colocar la imagen según el modo de ajuste.
// El origen de coordenadas de gopdf es la esquina superior izquierda.
func placeImage(fit domain.FitMode, img preparedImage, margin, contentW, contentH float64) (placement, error) {
	imgW := float64(img.width) * pointsPerInch / defaultDPI
	imgH := float64(img.height) * pointsPerInch / defaultDPI
	if imgW <= 0 || imgH <= 0 {
		return placement{}, fmt.Errorf("%w: la imagen no tiene dimensiones válidas", domain.ErrUnsupportedImag)
	}

	switch fit {
	case domain.FitStretch:
		return placement{x: margin, y: margin, w: contentW, h: contentH}, nil
	case domain.FitCover:
		// La imagen ya viene recortada con la relación de la página.
		return placement{x: margin, y: margin, w: contentW, h: contentH}, nil
	case domain.FitContain, "":
		scale := math.Min(contentW/imgW, contentH/imgH)
		w := imgW * scale
		h := imgH * scale
		return placement{
			x: margin + (contentW-w)/2,
			y: margin + (contentH-h)/2,
			w: w,
			h: h,
		}, nil
	default:
		return placement{}, fmt.Errorf("%w: modo de ajuste desconocido %q", domain.ErrInvalidRequest, fit)
	}
}

// pageSize calcula el tamaño de página en puntos.
func pageSize(kind domain.PageSizeKind, imgW, imgH int, orientation domain.Orientation) (float64, float64, error) {
	var w, h float64
	switch kind {
	case domain.PageSizeA4, "":
		w, h = 595, 842
	case domain.PageSizeLetter:
		w, h = 612, 792
	case domain.PageSizeLegal:
		w, h = 612, 1008
	case domain.PageSizeFit:
		w = float64(imgW) * pointsPerInch / defaultDPI
		h = float64(imgH) * pointsPerInch / defaultDPI
	default:
		return 0, 0, fmt.Errorf("%w: tamaño de página desconocido %q", domain.ErrInvalidRequest, kind)
	}

	switch orientation {
	case domain.OrientationLandscape:
		w, h = h, w
	case domain.OrientationPortrait:
	case domain.OrientationAuto, "":
		if w > h {
			w, h = h, w
		}
	default:
		return 0, 0, fmt.Errorf("%w: orientación desconocida %q", domain.ErrInvalidRequest, orientation)
	}

	return w, h, nil
}

// BaseName devuelve el nombre del archivo sin extensión ni ruta.
func BaseName(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}
