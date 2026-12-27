// Command make-icon genera el icono de la aplicación en los formatos que
// necesita cada sistema: PNG, ICO (Windows) e ICNS (macOS).
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

func main() {
	if err := os.MkdirAll("build", 0o755); err != nil {
		fatal(err)
	}

	// PNG de referencia (1024x1024).
	if err := writePNG("build/appicon.png", drawIcon(1024)); err != nil {
		fatal(err)
	}

	// ICO de Windows: PNG embebido en cada entrada.
	icoSizes := []int{16, 32, 48, 64, 128, 256}
	if err := writeICO("build/windows/icon.ico", icoSizes); err != nil {
		fatal(err)
	}

	// ICNS de macOS.
	icnsSizes := []int{32, 64, 128, 256, 512, 1024}
	if err := writeICNS("build/darwin/icons.icns", icnsSizes); err != nil {
		fatal(err)
	}

	if err := writeSVG("build/appicon.icon/Assets/pdfwisp_icon.svg"); err != nil {
		fatal(err)
	}

	fmt.Println("iconos generados: build/appicon.png, build/windows/icon.ico, build/darwin/icons.icns")
}

// drawIcon dibuja el icono de PDF Wisp en el tamaño indicado.
func drawIcon(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	s := float64(size) / 1024.0

	// Fondo redondeado con degradado diagonal.
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if !insideRoundedRect(float64(x), float64(y), 0, 0, float64(size), float64(size), 220*s) {
				continue
			}
			t := (float64(x) + float64(y)) / (2 * float64(size))
			img.Set(x, y, color.NRGBA{
				R: uint8(99 + t*(139-99)),
				G: uint8(102 + t*(92-102)),
				B: uint8(241 + t*(246-241)),
				A: 255,
			})
		}
	}

	// Hoja de papel con la esquina superior derecha recortada.
	docLeft, docTop, docRight, docBottom := 318*s, 236*s, 706*s, 788*s
	fold := 132 * s

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			fx, fy := float64(x), float64(y)
			if !insideRoundedRect(fx, fy, docLeft, docTop, docRight, docBottom, 44*s) {
				continue
			}
			if fx > docRight-fold && fy < docTop+fold && fy-docTop > fx-(docRight-fold) {
				continue
			}
			img.Set(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		}
	}

	// Pliegue de la esquina.
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			fx, fy := float64(x), float64(y)
			if fx > docRight || fy > docTop+fold || fx < docRight-fold {
				continue
			}
			if fy-docTop < fx-(docRight-fold) {
				continue
			}
			img.Set(x, y, color.NRGBA{R: 216, G: 213, B: 255, A: 255})
		}
	}

	// Líneas de texto.
	line := color.NRGBA{R: 99, G: 102, B: 241, A: 105}
	for i, y := range []float64{470, 556, 642} {
		width := 250.0
		if i == 2 {
			width = 160
		}
		fillRoundedRect(img, 386*s, y*s, (386+width)*s, (y+34)*s, 17*s, line)
	}

	return img
}

func fillRoundedRect(img *image.NRGBA, x0, y0, x1, y1, radius float64, c color.NRGBA) {
	for y := int(y0) - 1; y <= int(y1)+1; y++ {
		for x := int(x0) - 1; x <= int(x1)+1; x++ {
			if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
				continue
			}
			if insideRoundedRect(float64(x), float64(y), x0, y0, x1, y1, radius) {
				img.Set(x, y, c)
			}
		}
	}
}

// insideRoundedRect indica si el punto está dentro del rectángulo redondeado.
func insideRoundedRect(x, y, x0, y0, x1, y1, radius float64) bool {
	if x < x0 || x > x1 || y < y0 || y > y1 {
		return false
	}
	cx := math.Min(math.Max(x, x0+radius), x1-radius)
	cy := math.Min(math.Max(y, y0+radius), y1-radius)
	dx, dy := x-cx, y-cy
	return dx*dx+dy*dy <= radius*radius
}

func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := encodePNG(img)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// writeICO genera un icono de Windows con entradas PNG.
func writeICO(path string, sizes []int) error {
	type entry struct {
		size int
		data []byte
	}

	var entries []entry
	for _, size := range sizes {
		data, err := encodePNG(drawIcon(size))
		if err != nil {
			return err
		}
		entries = append(entries, entry{size: size, data: data})
	}

	var buf bytes.Buffer
	// ICONDIR
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(len(entries)))

	offset := 6 + 16*len(entries)
	for _, e := range entries {
		dimension := byte(e.size)
		if e.size >= 256 {
			dimension = 0
		}
		buf.WriteByte(dimension)
		buf.WriteByte(dimension)
		buf.WriteByte(0)
		buf.WriteByte(0)
		_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(32))
		_ = binary.Write(&buf, binary.LittleEndian, uint32(len(e.data)))
		_ = binary.Write(&buf, binary.LittleEndian, uint32(offset))
		offset += len(e.data)
	}
	for _, e := range entries {
		buf.Write(e.data)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// writeICNS genera un icono de macOS con entradas PNG.
func writeICNS(path string, sizes []int) error {
	types := map[int]string{
		32:   "ic11",
		64:   "ic12",
		128:  "ic07",
		256:  "ic08",
		512:  "ic09",
		1024: "ic10",
	}

	var body bytes.Buffer
	for _, size := range sizes {
		kind, ok := types[size]
		if !ok {
			continue
		}
		data, err := encodePNG(drawIcon(size))
		if err != nil {
			return err
		}
		body.WriteString(kind)
		_ = binary.Write(&body, binary.BigEndian, uint32(len(data)+8))
		body.Write(data)
	}

	var buf bytes.Buffer
	buf.WriteString("icns")
	_ = binary.Write(&buf, binary.BigEndian, uint32(body.Len()+8))
	buf.Write(body.Bytes())

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func writeSVG(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	svg := `<?xml version="1.0" encoding="UTF-8"?>
<svg width="1024" height="1024" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg">
  <defs>
    <linearGradient id="bg" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0" stop-color="#6366F1"/>
      <stop offset="1" stop-color="#8B5CF6"/>
    </linearGradient>
  </defs>
  <rect x="0" y="0" width="1024" height="1024" rx="220" fill="url(#bg)"/>
  <path d="M362 236 h282 l62 62 v446 a44 44 0 0 1 -44 44 h-300 a44 44 0 0 1 -44 -44 v-464 a44 44 0 0 1 44 -44 z" fill="#ffffff"/>
  <path d="M644 236 h0 l62 62 h-62 z" fill="#D8D5FF"/>
  <g fill="#6366F1" opacity="0.42">
    <rect x="386" y="470" width="250" height="34" rx="17"/>
    <rect x="386" y="556" width="250" height="34" rx="17"/>
    <rect x="386" y="642" width="160" height="34" rx="17"/>
  </g>
</svg>
`
	return os.WriteFile(path, []byte(svg), 0o644)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
