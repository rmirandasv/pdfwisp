// Package platform integra los servicios de Wails (diálogos y eventos).
package platform

import (
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Picker implementa domain.FilePicker con los diálogos nativos de Wails.
type Picker struct {
	app *application.App
}

// NewPicker crea un selector de archivos.
func NewPicker(app *application.App) *Picker {
	return &Picker{app: app}
}

// OpenFiles muestra el diálogo de apertura múltiple.
func (p *Picker) OpenFiles(title string, filters map[string][]string) ([]string, error) {
	dialog := p.app.Dialog.OpenFile().SetTitle(title)
	for label, patterns := range filters {
		dialog.AddFilter(label, strings.Join(patterns, "; "))
	}
	return dialog.PromptForMultipleSelection()
}

// SaveFile muestra el diálogo de guardado.
func (p *Picker) SaveFile(title, defaultName string, filters map[string][]string) (string, error) {
	// El diálogo de guardado no tiene título propio: el texto se muestra
	// como mensaje sobre los campos.
	dialog := p.app.Dialog.SaveFile().SetMessage(title)
	if defaultName != "" {
		dialog.SetFilename(defaultName)
	}
	for label, patterns := range filters {
		dialog.AddFilter(label, strings.Join(patterns, "; "))
	}
	return dialog.PromptForSingleSelection()
}

// OpenFolder muestra el diálogo de selección de carpeta.
func (p *Picker) OpenFolder(title string) (string, error) {
	dialog := p.app.Dialog.OpenFile().
		SetTitle(title).
		CanChooseFiles(false).
		CanChooseDirectories(true)
	return dialog.PromptForSingleSelection()
}

// Emitter implementa domain.EventEmitter con los eventos de Wails.
type Emitter struct {
	app *application.App
}

// NewEmitter crea un emisor de eventos.
func NewEmitter(app *application.App) *Emitter {
	return &Emitter{app: app}
}

// Emit publica un evento hacia el frontend.
func (e *Emitter) Emit(name string, data any) {
	e.app.Event.Emit(name, data)
}
