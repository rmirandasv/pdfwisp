# PDF Wisp

Aplicación de escritorio para convertir y manipular PDF e imágenes **sin salir de tu equipo**: no sube archivos a ningún servidor, no incluye telemetría y no requiere cuenta.

## Capturas

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/imagenes-a-pdf.png" alt="Conversión de imágenes a PDF" /></td>
    <td width="50%"><img src="docs/screenshots/combinar-pdf.png" alt="Combinación de varios PDF" /></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screenshots/pdf-a-imagenes.png" alt="Conversión de un PDF a imágenes" /></td>
    <td width="50%"><img src="docs/screenshots/partir-pdf.png" alt="División de un PDF" /></td>
  </tr>
</table>

PDF Wisp resuelve cuatro operaciones:

| Herramienta | Qué hace |
|---|---|
| **Imágenes a PDF** | Convierte JPG, PNG, GIF, BMP y TIFF en un PDF (A4, Carta, Legal o ajustado a la imagen), con control de orientación, márgenes, ajuste y calidad. |
| **PDF a imágenes** | Renderiza las páginas que elijas a PNG o JPG (72 / 150 / 300 DPI), en una carpeta o en un ZIP. |
| **Combinar PDF** | Une varios PDF en uno solo respetando el orden que definas, con página separadora opcional. |
| **Partir PDF** | Divide un PDF cada N páginas, por rangos (1-3, 5-7) o extrayendo páginas concretas. |

## Stack y licencias

Todo el stack es **permissivo**: ninguna dependencia impone copyleft, así que el binario se puede distribuir bajo cualquier licencia, incluidos proyectos cerrados.

| Componente | Módulo | Versión | Licencia | Uso |
|---|---|---|---|---|
| Shell de escritorio | [wailsapp/wails/v3](https://github.com/wailsapp/wails) | v3.1.0 | MIT | Ventana, diálogos, eventos, empaquetado |
| Motor PDF (render) | [klippa-app/go-pdfium](https://github.com/klippa-app/go-pdfium) + PDFium | v1.21.6 | MIT + BSD-3-Clause | Rasterizar páginas |
| Manipulación de PDF | [pdfcpu/pdfcpu](https://github.com/pdfcpu/pdfcpu) | v0.16.4 | Apache-2.0 | Combinar, partir, inspeccionar |
| Generación de PDF | [signintech/gopdf](https://github.com/signintech/gopdf) | v0.39.1 | MIT | Crear PDFs desde imágenes |
| Interfaz | React + TypeScript + Vite + Tailwind CSS v4 | — | MIT | Frontend |

`make licenses` audita el árbol de dependencias completo y regenera `build/licenses/THIRD_PARTY_NOTICES.txt`. El comando **falla** si aparece una licencia copyleft o desconocida.

> **Por qué PDFium:** las alternativas libres para rasterizar PDF son MuPDF, Ghostscript y Poppler, todas con licencias AGPL o GPL incompatibles con una licencia permissive. PDFium es BSD-3-Clause.

## Arquitectura

```text
frontend/            React + TS + Tailwind (UI pura, sin lógica de negocio)
   └── bindings/     generado con "wails3 generate bindings"
internal/
   domain/           tipos, puertos y errores (sin dependencias externas)
   usecase/          orquestación: validación, atomicidad, progreso
   adapters/
      gopdf/         imagen → PDF
      pdfcpu/        combinar, partir, inspeccionar
      pdfium/        renderizar (nativo CGO o WebAssembly)
   appservice/       servicio Wails expuesto al frontend
   platform/         diálogos nativos
   jobs/             gestor de trabajos: progreso, cancelación, limpieza
main.go              composition root
```

Reglas que sostienen el código:

- El **dominio no depende de ninguna librería PDF**: los adaptadores implementan las interfaces declaradas en `internal/domain`, así que el motor se puede cambiar sin tocar la interfaz.
- Toda salida se escribe de forma **atómica** (archivo temporal + `rename`): un fallo o una cancelación nunca deja un PDF corrupto con el nombre final.
- Cada operación larga es un **trabajo** con progreso, cancelación y limpieza de temporales.
- La aplicación **no hace ninguna llamada de red**.

### Backends de render

| Backend | Cuándo | Notas |
|---|---|---|
| **WebAssembly** (por defecto) | Siempre que compila | PDFium embebido en el binario, sin CGO ni dependencias externas. Se usa en CI y en el build por defecto. |
| **Nativo (CGO)** | Releases con `-tags pdfium_native` | Usa `libpdfium` del sistema: más rápido y sin límite de memoria del render a 32 bits. |

## Desarrollo

Requisitos: **Go 1.27+**, **Node 22+**, y el CLI de Wails:

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

En Linux (con Wails v3.1) hace falta **GTK4 y WebKitGTK 6.0**:

```bash
sudo pacman -S webkitgtk-6.0 gtk4   # Arch
sudo apt install libwebkit2gtk-6.0-dev libgtk-3-dev  # Debian/Ubuntu 24.04+
```

Comandos habituales:

```bash
make deps       # instala las dependencias del frontend
make dev        # arranca la app con recarga en caliente
make test       # pruebas de Go + pruebas del frontend
make typecheck  # comprobación de tipos del frontend
make licenses   # auditoría de licencias + avisos de terceros
make build      # compila la aplicación
```

## Compilar para cada plataforma

| Sistema | Requisitos | Empaquetado |
|---|---|---|
| **Windows** (x64/arm64) | mingw-w64 (CGO) | Instalador **NSIS** (`wails3 package`) con WebView2 |
| **macOS** (universal) | Xcode CLT | **.app** + **DMG**; firma y notarización obligatorias para distribuir |
| **Linux** (x64) | GTK4 + WebKitGTK 6.0 | **AppImage**, `deb`, `rpm` y paquete AUR |

Para el backend nativo de PDFium hay que tener `libpdfium` y su `pdfium.pc` en el sistema (los binarios oficiales están en [bblanchon/pdfium-binaries](https://github.com/bblanchon/pdfium-binaries)):

```bash
make build-native   # = wails3 build -tags pdfium_native
```

El workflow `.github/workflows/build.yml` compila, prueba y empaqueta en los tres sistemas en cada `push` a `main`.

## Estructuras de testing

- `internal/domain`: parseo de rangos de páginas y reglas de selección.
- `internal/adapters/pdfcpu`: combinación, particionado y errores de PDF cifrado.
- `internal/adapters/gopdf`: conversión de imágenes y tamaños de página.
- `internal/adapters/pdfium`: render real de páginas (se ejecuta con el backend WebAssembly).
- `internal/usecase`: flujo completo imágenes → PDF → imagen renderizada, con verificación de píxeles.
- `frontend/src/lib/format.test.ts`: validaciones y conteos de páginas del frontend.

## Licencia

PDF Wisp se distribuye bajo la licencia **MIT**. Consulta [LICENSE](LICENSE) para el texto completo.

Los avisos de las dependencias permisivas están en `build/licenses/THIRD_PARTY_NOTICES.txt` y en la pantalla "Acerca de" de la aplicación.
