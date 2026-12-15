import { FolderOpen, Upload } from "lucide-react";
import type { DragEvent } from "react";

import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

export function Dropzone({
  onPick,
  title,
  hint,
  accept,
  className,
}: {
  onPick: () => void;
  title: string;
  hint: string;
  accept: string;
  className?: string;
}) {
  const handleDrop = (event: DragEvent<HTMLDivElement>) => {
    event.preventDefault();
    // En el escritorio la ruta la resuelve Wails; este manejador solo evita
    // que el navegador abra el archivo soltado.
  };

  return (
    <div
      onDrop={handleDrop}
      onDragOver={(event) => event.preventDefault()}
      className={cn(
        "group flex flex-col items-center justify-center gap-3 rounded-2xl border border-dashed border-border",
        "bg-muted/30 px-6 py-10 text-center transition-colors hover:border-accent/60 hover:bg-accent-soft/40",
        className,
      )}
    >
      <div className="grid h-11 w-11 place-items-center rounded-xl bg-accent-soft text-accent transition-transform group-hover:scale-105">
        <Upload className="h-5 w-5" />
      </div>
      <div className="space-y-1">
        <p className="text-sm font-medium">{title}</p>
        <p className="text-xs text-muted-foreground">{hint}</p>
      </div>
      <Button variant="secondary" size="sm" onClick={onPick}>
        <FolderOpen className="h-4 w-4" />
        Elegir archivos
      </Button>
      <p className="text-[11px] text-muted-foreground">
        También puedes arrastrar los archivos hasta esta ventana.
      </p>
      <span className="sr-only">{accept}</span>
    </div>
  );
}
