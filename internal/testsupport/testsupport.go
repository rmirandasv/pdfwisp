// Package testsupport crea archivos de prueba para las pruebas de integración.
package testsupport

import (
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"

	"github.com/signintech/gopdf"
)

// SolidImage escribe una imagen de un solo color.
func SolidImage(path string, width, height int, c color.RGBA) error {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, c)
		}
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	switch filepath.Ext(path) {
	case ".jpg", ".jpeg":
		return jpeg.Encode(f, img, &jpeg.Options{Quality: 95})
	default:
		return png.Encode(f, img)
	}
}

// SplitImage escribe una imagen con la mitad izquierda roja y la derecha azul.
func SplitImage(path string, width, height int) error {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if x < width/2 {
				img.Set(x, y, red)
			} else {
				img.Set(x, y, blue)
			}
		}
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	switch filepath.Ext(path) {
	case ".jpg", ".jpeg":
		return jpeg.Encode(f, img, &jpeg.Options{Quality: 95})
	default:
		return png.Encode(f, img)
	}
}

// PDFPage describe una página de prueba.
type PDFPage struct {
	Width  float64
	Height float64
	Fill   [3]uint8
	// Rectángulo de prueba, en puntos desde la esquina superior izquierda.
	RectX, RectY, RectW, RectH float64
}

// WritePDF crea un PDF con las páginas indicadas.
func WritePDF(path string, pages []PDFPage) error {
	pdf := gopdf.GoPdf{}
	pdf.Start(gopdf.Config{
		Unit:     gopdf.UnitPT,
		PageSize: gopdf.Rect{W: 595, H: 842},
	})

	for _, p := range pages {
		size := gopdf.Rect{W: p.Width, H: p.Height}
		pdf.AddPageWithOption(gopdf.PageOption{PageSize: &size})
		pdf.SetFillColor(p.Fill[0], p.Fill[1], p.Fill[2])
		pdf.RectFromUpperLeftWithStyle(p.RectX, p.RectY, p.RectW, p.RectH, "F")
	}

	return pdf.WritePdf(path)
}

// A4Page devuelve una página A4 con un rectángulo de prueba.
func A4Page(fill [3]uint8) PDFPage {
	return PDFPage{
		Width:  595,
		Height: 842,
		Fill:   fill,
		RectX:  0,
		RectY:  0,
		RectW:  595,
		RectH:  842,
	}
}
