import { useState } from "react";
import { Combine } from "lucide-react";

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
import { Field, Input, Toggle } from "@/components/ui/field";
import { backend } from "@/lib/api";
import { useAppStore } from "@/state/store";
import { messageOf } from "@/features/images-to-pdf/ImagesToPdfView";

export function MergeView() {
  const files = useAppStore((state) => state.mergeFiles);
  const addFiles = useAppStore((state) => state.addMergeFiles);
  const removeFile = useAppStore((state) => state.removeMergeFile);
  const moveFile = useAppStore((state) => state.moveMergeFile);
  const clearFiles = useAppStore((state) => state.clearMergeFiles);
  const notify = useAppStore((state) => state.notify);

  const [dividerPage, setDividerPage] = useState(false);
  const [outputPath, setOutputPath] = useState("");
  const [busy, setBusy] = useState(false);

  const handlePick = async () => {
    try {
      const picked = await backend.pickPDFs();
      if (picked.length > 0) {
        addFiles(picked);
      }
    } catch (error) {
      notify(messageOf(error), "danger");
    }
  };

  const handleChooseOutput = async () => {
    try {
      const picked = await backend.pickOutputPDF("combinado.pdf");
      if (picked) {
        setOutputPath(picked);
      }
    } catch (error) {
      notify(messageOf(error), "danger");
    }
  };

  const handleMerge = async () => {
    if (files.length < 2) {
      notify("Selecciona al menos dos PDF", "danger");
      return;
    }
    if (!outputPath) {
      notify("Elige dónde guardar el PDF combinado", "danger");
      return;
    }

    setBusy(true);
    try {
      await backend.startMerge({ files, dividerPage, outputPath });
      notify("Combinación iniciada", "success");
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
          <CardTitle>Documentos</CardTitle>
          <CardDescription>
            El orden de la lista es el orden de las páginas en el PDF final.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <Dropzone
            onPick={handlePick}
            title="Añade archivos PDF"
            hint="Puedes seleccionar varios a la vez"
            accept="pdf"
          />
          <FileList
            files={files}
            onRemove={removeFile}
            onMove={moveFile}
            emptyLabel="Añade dos o más PDF para combinarlos"
          />
          {files.length > 0 ? (
            <Button variant="ghost" size="sm" onClick={clearFiles}>
              Quitar todos
            </Button>
          ) : null}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Opciones</CardTitle>
          <CardDescription>Configura el documento combinado.</CardDescription>
        </CardHeader>
        <CardContent className="space-y-5">
          <Toggle
            id="divider-page"
            checked={dividerPage}
            onCheckedChange={setDividerPage}
            label="Insertar página separadora"
            description="Añade una hoja en blanco entre documentos para facilitar la lectura."
          />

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

          <div className="rounded-xl border border-border bg-muted/30 p-4 text-xs text-muted-foreground">
            {files.length} documento{files.length === 1 ? "" : "s"} preparado
            {files.length === 1 ? "" : "s"} para combinar.
          </div>

          <Button
            className="w-full"
            size="lg"
            onClick={handleMerge}
            disabled={busy || files.length < 2}
          >
            <Combine className="h-4 w-4" />
            Combinar PDF
          </Button>
        </CardContent>
      </Card>
    </div>
  );
}
