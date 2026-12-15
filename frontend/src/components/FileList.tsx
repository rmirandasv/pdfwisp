import { ArrowDown, ArrowUp, FileText, Trash2 } from "lucide-react";

import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

export function FileList({
  files,
  onRemove,
  onMove,
  emptyLabel = "Sin archivos",
}: {
  files: string[];
  onRemove?: (index: number) => void;
  onMove?: (from: number, to: number) => void;
  emptyLabel?: string;
}) {
  if (files.length === 0) {
    return (
      <p className="rounded-xl border border-border bg-muted/30 px-4 py-6 text-center text-xs text-muted-foreground">
        {emptyLabel}
      </p>
    );
  }

  return (
    <ul className="scrollbar-thin max-h-72 space-y-2 overflow-y-auto pr-1">
      {files.map((file, index) => {
        const name = file.split(/[\\/]/).pop() ?? file;
        return (
          <li
            key={`${file}-${index}`}
            className="group flex items-center gap-3 rounded-xl border border-border bg-card px-3 py-2.5 transition-colors hover:border-accent/40"
          >
            <div className="grid h-8 w-8 shrink-0 place-items-center rounded-lg bg-muted text-muted-foreground">
              <FileText className="h-4 w-4" />
            </div>
            <span className="min-w-0 flex-1 truncate text-sm" title={file}>
              {name}
            </span>
            {onMove ? (
              <span className="flex items-center gap-1 opacity-0 transition-opacity group-hover:opacity-100 focus-within:opacity-100">
                <Button
                  variant="ghost"
                  size="icon"
                  className="h-7 w-7"
                  disabled={index === 0}
                  aria-label={"Subir " + name}
                  onClick={() => onMove(index, index - 1)}
                >
                  <ArrowUp className="h-3.5 w-3.5" />
                </Button>
                <Button
                  variant="ghost"
                  size="icon"
                  className="h-7 w-7"
                  disabled={index === files.length - 1}
                  aria-label={"Bajar " + name}
                  onClick={() => onMove(index, index + 1)}
                >
                  <ArrowDown className="h-3.5 w-3.5" />
                </Button>
              </span>
            ) : null}
            {onRemove ? (
              <Button
                variant="ghost"
                size="icon"
                className={cn("h-7 w-7 text-muted-foreground hover:text-danger")}
                aria-label={"Quitar " + name}
                onClick={() => onRemove(index)}
              >
                <Trash2 className="h-3.5 w-3.5" />
              </Button>
            ) : null}
          </li>
        );
      })}
    </ul>
  );
}
