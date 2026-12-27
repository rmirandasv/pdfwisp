package usecase

import (
	"archive/zip"
	"os"
	"path/filepath"

	"github.com/rmirandasv/pdfwisp/internal/domain"
)

// sink recibe los archivos generados por una operación.
type sink interface {
	Write(name string, data []byte) error
	Close() error
}

// newSink crea el destino de salida: una carpeta o un archivo ZIP.
func newSink(dir, zipPath string) (sink, error) {
	if zipPath != "" {
		return newZipSink(zipPath)
	}
	if dir == "" {
		return nil, domain.ErrNoOutput
	}
	return &dirSink{dir: dir}, nil
}

// dirSink escribe cada archivo de forma atómica dentro de una carpeta.
type dirSink struct {
	dir string
}

func (s *dirSink) Write(name string, data []byte) error {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	target := filepath.Join(s.dir, name)
	tmp, err := os.CreateTemp(s.dir, ".pdfwisp-tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, target); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}

func (s *dirSink) Close() error { return nil }

// zipSink escribe todos los archivos en un ZIP único.
type zipSink struct {
	path string
	file *os.File
	zw   *zip.Writer
}

func newZipSink(path string) (*zipSink, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(dir, ".pdfwisp-tmp-*")
	if err != nil {
		return nil, err
	}
	return &zipSink{path: path, file: tmp, zw: zip.NewWriter(tmp)}, nil
}

func (s *zipSink) Write(name string, data []byte) error {
	w, err := s.zw.Create(name)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func (s *zipSink) Close() error {
	if err := s.zw.Close(); err != nil {
		s.file.Close()
		os.Remove(s.file.Name())
		return err
	}
	if err := s.file.Sync(); err != nil {
		s.file.Close()
		os.Remove(s.file.Name())
		return err
	}
	if err := s.file.Close(); err != nil {
		os.Remove(s.file.Name())
		return err
	}
	if err := os.Rename(s.file.Name(), s.path); err != nil {
		os.Remove(s.file.Name())
		return err
	}
	return nil
}

// zipFiles empaqueta los archivos indicados en un ZIP (escritura atómica).
func zipFiles(files []string, zipPath string) error {
	s, err := newZipSink(zipPath)
	if err != nil {
		return err
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			s.Close()
			return err
		}
		if err := s.Write(filepath.Base(file), data); err != nil {
			s.Close()
			return err
		}
	}
	return s.Close()
}
