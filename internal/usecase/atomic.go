package usecase

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// writeAtomic escribe el resultado en un archivo temporal dentro del mismo
// directorio y lo renombra al final. Así el archivo definitivo nunca queda
// a medias si el proceso falla o se cancela.
func writeAtomic(path string, fn func(w io.Writer) error) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, ".pdfwisp-tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()

	cleanup := func() {
		tmp.Close()
		os.Remove(tmpName)
	}

	if err := fn(tmp); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("no se pudo guardar %s: %w", path, err)
	}
	return nil
}
