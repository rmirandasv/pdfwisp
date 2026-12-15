// Package imagemeta extrae metadatos mínimos de archivos de imagen.
package imagemeta

import (
	"encoding/binary"
	"errors"
	"io"
	"os"
)

// ErrNotJPEG indica que el archivo no es un JPEG.
var ErrNotJPEG = errors.New("el archivo no es un JPEG")

// Orientation devuelve la orientación EXIF (1..8) de un JPEG.
// Devuelve 1 cuando el archivo no tiene etiqueta de orientación.
func Orientation(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 1, err
	}
	defer f.Close()

	return orientationFromJPEG(f)
}

func orientationFromJPEG(r io.Reader) (int, error) {
	header := make([]byte, 2)
	if _, err := io.ReadFull(r, header); err != nil {
		return 1, ErrNotJPEG
	}
	if header[0] != 0xFF || header[1] != 0xD8 {
		return 1, ErrNotJPEG
	}

	for {
		var marker [2]byte
		if _, err := io.ReadFull(r, marker[:]); err != nil {
			return 1, nil
		}
		if marker[0] != 0xFF {
			return 1, nil
		}

		code := marker[1]
		switch {
		case code == 0xD8 || code == 0x01 || (code >= 0xD0 && code <= 0xD7):
			// Marcadores sin payload: siguen al principio.
			continue
		case code == 0xDA || code == 0xD9:
			// Comienzo de datos comprimidos: no hay más metadatos.
			return 1, nil
		}

		var lenBuf [2]byte
		if _, err := io.ReadFull(r, lenBuf[:]); err != nil {
			return 1, nil
		}
		length := int(binary.BigEndian.Uint16(lenBuf[:]))
		if length < 2 {
			return 1, nil
		}
		payload := make([]byte, length-2)
		if _, err := io.ReadFull(r, payload); err != nil {
			return 1, nil
		}

		if code == 0xE1 && len(payload) >= 6 && string(payload[:4]) == "Exif" && payload[4] == 0 && payload[5] == 0 {
			if o, ok := orientationFromTIFF(payload[6:]); ok {
				return o, nil
			}
			return 1, nil
		}
	}
}

// orientationFromTIFF busca la etiqueta 0x0112 (Orientation) en el IFD0.
func orientationFromTIFF(tiff []byte) (int, bool) {
	if len(tiff) < 8 {
		return 1, false
	}

	var order binary.ByteOrder
	switch {
	case tiff[0] == 'I' && tiff[1] == 'I':
		order = binary.LittleEndian
	case tiff[0] == 'M' && tiff[1] == 'M':
		order = binary.BigEndian
	default:
		return 1, false
	}

	if order.Uint16(tiff[2:4]) != 42 {
		return 1, false
	}

	ifdOffset := int(order.Uint32(tiff[4:8]))
	if ifdOffset <= 0 || ifdOffset+2 > len(tiff) {
		return 1, false
	}

	count := int(order.Uint16(tiff[ifdOffset : ifdOffset+2]))
	for i := 0; i < count; i++ {
		entry := ifdOffset + 2 + i*12
		if entry+12 > len(tiff) {
			return 1, false
		}
		tag := order.Uint16(tiff[entry : entry+2])
		if tag != 0x0112 {
			continue
		}
		typ := order.Uint16(tiff[entry+2 : entry+4])
		switch typ {
		case 3: // SHORT
			return int(order.Uint16(tiff[entry+8 : entry+10])), true
		case 4: // LONG
			return int(order.Uint32(tiff[entry+8 : entry+12])), true
		}
		return 1, false
	}
	return 1, false
}
