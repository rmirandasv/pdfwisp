import { useEffect, useMemo, useState } from "react";
import { ImageDown } from "lucide-react";

import { Dropzone } from "@/components/Dropzone";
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
import { baseName, countSelectedPages, formatBytes, validatePageSelection } from "@/lib/format";
import type { ImageFormat, PDFInfo } from "@/lib/types";
import { useAppStore } from "@/state/store";
import { messageOf } from "@/features/images-to-pdf/ImagesToPdfView";

export function PdfToImagesView() {
  const files = useAppStore((state) => state.pdfFiles);
  const setFiles = useAppStore((state) => state.setPdfFiles);
  const notify = useAppStore((state) => state.notify);

  const [info, setInfo] = useState<PDFInfo | null>(null);
  const [pages, setPages] = useState("all");
  const [format, setFormat] = useState<ImageFormat>("png");
  const [dpi, setDpi] = useState("150");
  const [destination, setDestination] = useState<"folder" | "zip">("folder");
  const [outputDir, setOutputDir] = useState("");
  const [outputZip, setOutputZip] = useState("");
  const [busy, setBusy] = useState(false);

  const input = files[0] ?? "";

  useEffect(() => {
    if (!input) {
      setInfo(null);
      return;
    }
    let cancelled = false;
    backend
      .inspectPDF(input)
      .then((value) => {
        if (!cancelled) {
          setInfo(value);
        }
      })
      .catch((error) => {
        if (!cancelled) {
          setInfo(null);
          notify(messageOf(error), "danger");
        }
      });
    return () => {
      cancelled = true;
    };
  }, [input, notify]);

  const pagesError = useMemo(() => {
    if (!info) {
      return null;
    }
    return validatePageSelection(pages, info.pageCount);
  }, [pages, info]);

  const selected = useMemo(() => {
    if (!info) {
      return 0;
    }
    return countSelectedPages(pages, info.pageCount);
  }, [pages, info]);

  const handlePick = async () => {
    try {
      const picked = await backend.pickPDFs();
      if (picked.length > 0) {
        setFiles([picked[0]]);
      }
    } catch (error) {
      notify(messageOf(error), "danger");
    }
  };

  const handleDestination = async () => {
    try {
      if (destination === "folder") {
        const folder = await backend.pickOutputFolder();
        if (folder) {
          setOutputDir(folder);
        }
      } else {
        const zip = await backend.pickOutputPDF(`${baseName(input) || "paginas"}.zip`);
        if (zip) {
          setOutputZip(zip);
        }
      }
    } catch (error) {
      notify(messageOf(error), "danger");
    }
  };

  const handleConvert = async () => {
    if (!input) {
      notify("Selecciona un PDF", "danger");
      return;
    }
    if (pagesError) {
      notify(pagesError, "danger");
      return;
    }
    if (!outputDir && !outputZip) {
      notify("Elige dónde guardar las imágenes", "danger");
      return;
    }

    setBusy(true);
    try {
      await backend.startPDFToImage({
        inputPath: input,
        pages,
        format,
        dpi: Number.parseInt(dpi, 10) || 150,
        outputDir: destination === "folder" ? outputDir : "",
        outputZip: destination === "zip" ? outputZip : "",
        transparent: false,
      });
      notify("Conversión iniciada", "success");
    } catch (error) {
      notify(messageOf(error), "danger");
    } finally {
      setBusy(false);
    }
  };

  const destinationLabel =
    destination === "folder" ? outputDir || "Sin carpeta elegida" : outputZip || "Sin ZIP elegido";

  return (
    <div className="grid gap-6 @panel:grid-cols-[1.1fr_0.9fr]">
      <Card>
        <CardHeader>
          <CardTitle>Documento</CardTitle>
          <CardDescription>
            Selecciona el PDF que quieres convertir en imágenes.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <Dropzone
            onPick={handlePick}
            title="Elige un PDF"
            hint="Un solo documento por conversión"
            accept="pdf"
          />
          {info ? (
            <div className="rounded-xl border border-border bg-muted/30 p-4 text-sm">
              <p className="font-medium">{info.name}</p>
              <p className="mt-1 text-xs text-muted-foreground">
                {info.pageCount} páginas · {formatBytes(info.fileSize)}
              </p>
            </div>
          ) : null}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Opciones</CardTitle>
          <CardDescription>Ajusta el render de cada página.</CardDescription>
        </CardHeader>
        <CardContent className="space-y-5">
          <Field
            label="Páginas"
            hint={info ? `${selected} de ${info.pageCount}` : undefined}
          >
            <Input
              value={pages}
              onChange={(event) => setPages(event.target.value)}
              placeholder="all o 1-3,5,8-10"
            />
          </Field>
          {pagesError ? (
            <p className="text-xs text-danger">{pagesError}</p>
          ) : null}

          <div className="grid grid-cols-2 gap-4">
            <Field label="Formato">
              <Select
                value={format}
                onChange={(event) =>
                  setFormat(event.target.value as ImageFormat)
                }
              >
                <option value="png">PNG (sin pérdida)</option>
                <option value="jpg">JPG (más ligero)</option>
              </Select>
            </Field>
            <Field label="Resolución">
              <Select value={dpi} onChange={(event) => setDpi(event.target.value)}>
                <option value="72">72 DPI (pantalla)</option>
                <option value="150">150 DPI (recomendado)</option>
                <option value="300">300 DPI (impresión)</option>
              </Select>
            </Field>
          </div>

          <Field label="Destino">
            <div className="grid grid-cols-2 gap-3">
              <Button
                variant={destination === "folder" ? "primary" : "secondary"}
                onClick={() => setDestination("folder")}
              >
                Carpeta
              </Button>
              <Button
                variant={destination === "zip" ? "primary" : "secondary"}
                onClick={() => setDestination("zip")}
              >
                Archivo ZIP
              </Button>
            </div>
            <div className="flex gap-2">
              <Input readOnly value={destinationLabel} className="truncate" />
              <Button variant="secondary" onClick={handleDestination}>
                Examinar
              </Button>
            </div>
          </Field>

          <Button
            className="w-full"
            size="lg"
            onClick={handleConvert}
            disabled={busy || !input}
          >
            <ImageDown className="h-4 w-4" />
            Convertir a imágenes
          </Button>
        </CardContent>
      </Card>
    </div>
  );
}
