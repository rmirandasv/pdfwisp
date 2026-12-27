// Package cleanup elimina los archivos temporales que quedaron de una
// ejecución anterior que terminó de forma abrupta.
package cleanup

import (
	"os"
	"path/filepath"
	"time"
)

// maxAge es la antigüedad a partir de la cual un temporal se considera
// abandonado.
const maxAge = 24 * time.Hour

// SweepTemp borra los temporales de PDF Wisp con más de 24 horas.
func SweepTemp() error {
	root := os.TempDir()

	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}

	cutoff := time.Now().Add(-maxAge)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !hasPrefix(name, "pdfwisp-") {
			continue
		}
		info, err := entry.Info()
		if err != nil || info.ModTime().After(cutoff) {
			continue
		}
		os.RemoveAll(filepath.Join(root, name))
	}
	return nil
}

func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}
