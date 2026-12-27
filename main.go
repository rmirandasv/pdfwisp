package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/rmirandasv/pdfwisp/internal/adapters/gopdf"
	"github.com/rmirandasv/pdfwisp/internal/adapters/pdfcpu"
	"github.com/rmirandasv/pdfwisp/internal/adapters/pdfium"
	"github.com/rmirandasv/pdfwisp/internal/appservice"
	"github.com/rmirandasv/pdfwisp/internal/cleanup"
	"github.com/rmirandasv/pdfwisp/internal/jobs"
	"github.com/rmirandasv/pdfwisp/internal/usecase"
)

// Wails embebe el frontend compilado dentro del binario.
//go:embed all:frontend/dist
var assets embed.FS

// version se sobrescribe en el build con -ldflags "-X main.version=1.0.0".
var version = "0.1.0"

func main() {
	if err := cleanup.SweepTemp(); err != nil {
		log.Printf("no se pudieron limpiar los temporales: %v", err)
	}

	renderer, err := pdfium.New()
	if err != nil {
		log.Fatalf("no se pudo inicializar el motor PDF: %v", err)
	}
	defer func() {
		if err := renderer.Close(); err != nil {
			log.Printf("no se pudo cerrar el motor PDF: %v", err)
		}
	}()

	engine := pdfcpu.New()
	manager := jobs.NewManager(nil)

	service := appservice.New(
		manager,
		&usecase.ImageToPDF{Converter: gopdf.New()},
		&usecase.PDFToImages{Renderer: renderer},
		&usecase.Merge{Merger: engine},
		&usecase.Split{Splitter: engine},
		engine,
		renderer.Backend(),
		version,
	)

	app := application.New(application.Options{
		Name:        "PDF Wisp",
		Description: "Convierte imágenes y PDF de forma local, rápida y sin nube.",
		Services: []application.Service{
			application.NewService(service),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	manager.SetNotifier(func(job jobs.Job) {
		app.Event.Emit("job:updated", job)
	})

	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "PDF Wisp",
		Width:            1200,
		Height:           780,
		MinWidth:         960,
		MinHeight:        640,
		URL:              "/",
		EnableFileDrop:   true,
		BackgroundColour: application.NewRGB(9, 10, 15),
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 52,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
	})

	win.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		files := event.Context().DroppedFiles()
		app.Event.Emit("files-dropped", files)
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
