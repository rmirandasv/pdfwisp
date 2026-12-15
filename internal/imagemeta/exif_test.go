package imagemeta

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// buildJPEGWithOrientation crea un JPEG mínimo con un bloque APP1 EXIF.
func buildJPEGWithOrientation(t *testing.T, orientation uint16, bigEndian bool) []byte {
	t.Helper()

	var tiff bytes.Buffer
	if bigEndian {
		tiff.WriteString("MM")
		_ = binary.Write(&tiff, binary.BigEndian, uint16(42))
		_ = binary.Write(&tiff, binary.BigEndian, uint32(8))
		_ = binary.Write(&tiff, binary.BigEndian, uint16(1))
		_ = binary.Write(&tiff, binary.BigEndian, uint16(0x0112))
		_ = binary.Write(&tiff, binary.BigEndian, uint16(3))
		_ = binary.Write(&tiff, binary.BigEndian, uint32(1))
		_ = binary.Write(&tiff, binary.BigEndian, uint16(orientation))
		_ = binary.Write(&tiff, binary.BigEndian, uint16(0))
	} else {
		tiff.WriteString("II")
		_ = binary.Write(&tiff, binary.LittleEndian, uint16(42))
		_ = binary.Write(&tiff, binary.LittleEndian, uint32(8))
		_ = binary.Write(&tiff, binary.LittleEndian, uint16(1))
		_ = binary.Write(&tiff, binary.LittleEndian, uint16(0x0112))
		_ = binary.Write(&tiff, binary.LittleEndian, uint16(3))
		_ = binary.Write(&tiff, binary.LittleEndian, uint32(1))
		_ = binary.Write(&tiff, binary.LittleEndian, uint16(orientation))
		_ = binary.Write(&tiff, binary.LittleEndian, uint16(0))
	}

	payload := append([]byte("Exif\x00\x00"), tiff.Bytes()...)

	var out bytes.Buffer
	out.Write([]byte{0xFF, 0xD8})                          // SOI
	out.Write([]byte{0xFF, 0xE1})                          // APP1
	_ = binary.Write(&out, binary.BigEndian, uint16(len(payload)+2))
	out.Write(payload)
	out.Write([]byte{0xFF, 0xDA}) // SOS: fin de los metadatos
	return out.Bytes()
}

func TestOrientationFromTIFF(t *testing.T) {
	for _, tc := range []struct {
		name     string
		orient   uint16
		bigEnd   bool
		expected int
	}{
		{"normal", 1, false, 1},
		{"rotado 90", 6, false, 6},
		{"big endian", 8, true, 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := buildJPEGWithOrientation(t, tc.orient, tc.bigEnd)
			got, err := orientationFromJPEG(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("orientación: %v", err)
			}
			if got != tc.expected {
				t.Fatalf("orientación = %d, se esperaba %d", got, tc.expected)
			}
		})
	}
}

func TestOrientationFromJPEGWithoutEXIF(t *testing.T) {
	data := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x04, 'J', 'F', 'I', 'F', 0xFF, 0xDA}
	got, err := orientationFromJPEG(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("orientación: %v", err)
	}
	if got != 1 {
		t.Fatalf("orientación = %d, se esperaba 1", got)
	}
}

func TestOrientationFromNonJPEG(t *testing.T) {
	if _, err := orientationFromJPEG(bytes.NewReader([]byte("PNG"))); err == nil {
		t.Fatal("se esperaba un error para un archivo que no es JPEG")
	}
}
