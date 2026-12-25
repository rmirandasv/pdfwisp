import { useMemo, useState } from "react";
import { Sparkles } from "lucide-react";

import { Dropzone } from "@/components/Dropzone";
import { FileList } from "@/components/FileList";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Field, Input, Select } from "@/components/ui/field";
import { backend } from "@/lib/api";
import type { FitMode, Orientation, PageSizeKind } from "@/lib/types";
import { useAppStore } from "@/state/store";

export function ImagesToPdfView() {
  const files = useAppStore((state) => state.imageFiles);
  const addFiles = useAppStore((state) => state.addImageFiles);
  const removeFile = useAppStore((state) => state.removeImageFile);
  const moveFile = useAppStore((state) => state.moveImageFile);
  const clearFiles = useAppStore((state) => state.clearImageFiles);
  const notify = useAppStore((state) => state.notify);

  const [pageSize, setPageSize] = useState<PageSizeKind>("a4");
  const [orientation, setOrientation] = useState<Orientation>("auto");
  const [fit, setFit] = useState<FitMode>("contain");
  const [margin, setMargin] = useState("0");
  const [quality, setQuality] = useState("0");
  const [outputPath, setOutputPath] = useState("");
  const [busy, setBusy] = useState(false);

  const marginValue = useMemo(() => {
    const parsed = Number.parseFloat(margin);
    return Number.isFinite(parsed) && parsed >= 0 ? Math.min(parsed, 50) : 0;
  }, [margin]);

  const handlePick = async () => {
    try {
      const picked = await backend.pickImages();
      if (picked.length > 0) {
        addFiles(picked);
      }
    } catch (error) {
      notify(messageOf(error), "danger");
    }
  };

  const handleChooseOutput = async () => {
    try {
      const picked = await backend.pickOutputPDF("imagenes.pdf");
      if (picked) {
        setOutputPath(picked);
      }
    } catch (error) {
      notify(messageOf(error), "danger");
    }
  };

  const handleConvert = async () => {
    if (files.length === 0) {
      notify("Selecciona al menos una imagen", "danger");
      return;
    }
    if (!outputPath) {
      notify("Elige dónde guardar el PDF", "danger");
      return;
    }

    setBusy(true);
    try {
      await backend.startImagesToPDF({
        files,
        pageSize,
        orientation,
        fit,
        marginMm: marginValue,
        jpegQuality: Number.parseInt(quality, 10) || 0,
        outputPath,
      });
      notify("Conversión iniciada", "success");
    } catch (error) {
      notify(messageOf(error), "danger");
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="grid gap-6 @panel:grid-cols-[1.1fr_0.9fr]">
      <Card>
        <CardHeader>
          <CardTitle>Archivos</CardTitle>
          <CardDescription>
            Arrastra las imágenes o selecciónalas. Puedes reordenarlas antes de
            convertir.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <Dropzone
            onPick={handlePick}
            title="Añade imágenes"
            hint="JPG, PNG, GIF, BMP o TIFF"
            accept="imágenes"
          />
          <FileList
            files={files}
            onRemove={removeFile}
            onMove={moveFile}
            emptyLabel="Todavía no has añadido ninguna imagen"
          />
          {files.length > 0 ? (
            <Button variant="ghost" size="sm" onClick={clearFiles}>
              Quitar todas
            </Button>
          ) : null}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Opciones</CardTitle>
          <CardDescription>Define el aspecto del PDF resultante.</CardDescription>
        </CardHeader>
        <CardContent className="space-y-5">
          <Field label="Tamaño de página">
            <Select
              value={pageSize}
              onChange={(event) =>
                setPageSize(event.target.value as PageSizeKind)
              }
            >
              <option value="a4">A4 (210 × 297 mm)</option>
              <option value="letter">Carta (216 × 279 mm)</option>
              <option value="legal">Legal (216 × 356 mm)</option>
              <option value="fit">Ajustar a la imagen</option>
            </Select>
          </Field>

          <Field label="Orientación">
            <Select
              value={orientation}
              onChange={(event) =>
                setOrientation(event.target.value as Orientation)
              }
            >
              <option value="auto">Automática</option>
              <option value="portrait">Vertical</option>
              <option value="landscape">Horizontal</option>
            </Select>
          </Field>

          <Field label="Ajuste de la imagen">
            <Select
              value={fit}
              onChange={(event) => setFit(event.target.value as FitMode)}
            >
              <option value="contain">Encajar completa (con fondo blanco)</option>
              <option value="cover">Rellenar la página (recortando)</option>
              <option value="stretch">Estirar a la página</option>
            </Select>
          </Field>

          <div className="grid grid-cols-2 gap-4">
            <Field label="Márgenes (mm)">
              <Input
                type="number"
                min={0}
                max={50}
                value={margin}
                onChange={(event) => setMargin(event.target.value)}
              />
            </Field>
            <Field label="Calidad JPG" hint="0 = original">
              <Input
                type="number"
                min={0}
                max={100}
                value={quality}
                onChange={(event) => setQuality(event.target.value)}
              />
            </Field>
          </div>

          <Field label="Archivo de salida">
            <div className="flex gap-2">
              <Input
                readOnly
                value={outputPath}
                placeholder="Elige la ubicación del PDF"
                className="truncate"
              />
              <Button variant="secondary" onClick={handleChooseOutput}>
                Examinar
              </Button>
            </div>
          </Field>

          <Button
            className="w-full"
            size="lg"
            onClick={handleConvert}
            disabled={busy || files.length === 0}
          >
            <Sparkles className="h-4 w-4" />
            Generar PDF
          </Button>
        </CardContent>
      </Card>
    </div>
  );
}

export function messageOf(error: unknown): string {
  if (error instanceof Error) {
    return error.message;
  }
  if (typeof error === "string") {
    return error;
  }
  return "Se produjo un error inesperado";
}
