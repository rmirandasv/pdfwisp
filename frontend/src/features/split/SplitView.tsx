import { useEffect, useMemo, useState } from "react";
import { Scissors } from "lucide-react";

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
import { baseName, countSplitParts, formatBytes, splitModeLabel } from "@/lib/format";
import type { PDFInfo, SplitMode } from "@/lib/types";
import { useAppStore } from "@/state/store";
import { messageOf } from "@/features/images-to-pdf/ImagesToPdfView";

export function SplitView() {
  const files = useAppStore((state) => state.pdfFiles);
  const setFiles = useAppStore((state) => state.setPdfFiles);
  const notify = useAppStore((state) => state.notify);

  const [info, setInfo] = useState<PDFInfo | null>(null);
  const [mode, setMode] = useState<SplitMode>("every_n");
  const [everyN, setEveryN] = useState("2");
  const [ranges, setRanges] = useState("");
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

  const value = mode === "every_n" ? everyN : ranges;
  const parts = useMemo(
    () => countSplitParts(mode, value, info?.pageCount ?? 0),
    [mode, value, info],
  );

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
        const zip = await backend.pickOutputPDF(`${baseName(input) || "partes"}.zip`);
        if (zip) {
          setOutputZip(zip);
        }
      }
    } catch (error) {
      notify(messageOf(error), "danger");
    }
  };

  const handleSplit = async () => {
    if (!input) {
      notify("Selecciona un PDF", "danger");
      return;
    }
    if (mode !== "every_n" && !ranges.trim()) {
      notify("Indica las páginas o rangos", "danger");
      return;
    }
    if (!outputDir && !outputZip) {
      notify("Elige dónde guardar las partes", "danger");
      return;
    }

    setBusy(true);
    try {
      await backend.startSplit({
        inputPath: input,
        mode,
        everyN: Number.parseInt(everyN, 10) || 1,
        ranges,
        outputDir: destination === "folder" ? outputDir : "",
        outputZip: destination === "zip" ? outputZip : "",
      });
      notify("Partición iniciada", "success");
    } catch (error) {
      notify(messageOf(error), "danger");
    } finally {
      setBusy(false);
    }
  };

  const destinationLabel =
    destination === "folder"
      ? outputDir || "Sin carpeta elegida"
      : outputZip || "Sin ZIP elegido";

  return (
    <div className="grid gap-6 @panel:grid-cols-[1.1fr_0.9fr]">
      <Card>
        <CardHeader>
          <CardTitle>Documento</CardTitle>
          <CardDescription>
            Selecciona el PDF que quieres dividir.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <Dropzone
            onPick={handlePick}
            title="Elige un PDF"
            hint="Un solo documento por partición"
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
          <CardDescription>Elige cómo quieres dividir el documento.</CardDescription>
        </CardHeader>
        <CardContent className="space-y-5">
          <Field label="Modo">
            <Select
              value={mode}
              onChange={(event) => setMode(event.target.value as SplitMode)}
            >
              <option value="every_n">Cada N páginas</option>
              <option value="ranges">Por rangos (una parte por rango)</option>
              <option value="numbers">Extraer páginas concretas</option>
            </Select>
          </Field>

          {mode === "every_n" ? (
            <Field label="Páginas por archivo" hint={parts ? `${parts} archivos` : undefined}>
              <Input
                type="number"
                min={1}
                value={everyN}
                onChange={(event) => setEveryN(event.target.value)}
              />
            </Field>
          ) : (
            <Field
              label={mode === "ranges" ? "Rangos" : "Páginas"}
              hint="1-3,5,8-10"
            >
              <Input
                value={ranges}
                onChange={(event) => setRanges(event.target.value)}
                placeholder="1-3,5,8-10"
              />
            </Field>
          )}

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

          <div className="rounded-xl border border-border bg-muted/30 p-4 text-xs text-muted-foreground">
            Modo: {splitModeLabel(mode)}
            {parts > 0 ? ` · ${parts} parte${parts === 1 ? "" : "s"}` : ""}
          </div>

          <Button
            className="w-full"
            size="lg"
            onClick={handleSplit}
            disabled={busy || !input}
          >
            <Scissors className="h-4 w-4" />
            Partir PDF
          </Button>
        </CardContent>
      </Card>
    </div>
  );
}
