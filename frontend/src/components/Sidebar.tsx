import {
  Combine,
  FileImage,
  FileText,
  Scissors,
} from "lucide-react";

import { cn } from "@/lib/utils";
import type { ToolId } from "@/lib/types";
import { useAppStore } from "@/state/store";

interface Tool {
  id: ToolId;
  name: string;
  description: string;
  icon: typeof FileImage;
}

const tools: Tool[] = [
  {
    id: "images-to-pdf",
    name: "Imágenes a PDF",
    description: "Convierte JPG, PNG y más en un PDF",
    icon: FileImage,
  },
  {
    id: "pdf-to-images",
    name: "PDF a imágenes",
    description: "Renderiza cada página como PNG o JPG",
    icon: FileText,
  },
  {
    id: "merge",
    name: "Combinar PDF",
    description: "Une varios PDF en uno solo",
    icon: Combine,
  },
  {
    id: "split",
    name: "Partir PDF",
    description: "Divide un PDF en varios archivos",
    icon: Scissors,
  },
];

export function Sidebar() {
  const tool = useAppStore((state) => state.tool);
  const setTool = useAppStore((state) => state.setTool);

  return (
    <aside className="flex w-64 shrink-0 flex-col gap-1 border-r border-border bg-card/60 p-4">
      <div className="mb-6 flex items-center gap-3 px-2">
        <div className="grid h-9 w-9 place-items-center rounded-xl bg-accent text-accent-foreground shadow-sm">
          <FileText className="h-5 w-5" />
        </div>
        <div className="leading-tight">
          <p className="text-sm font-semibold tracking-tight">SpaPDF</p>
          <p className="text-[11px] text-muted-foreground">
            Conversor local de PDF
          </p>
        </div>
      </div>

      <nav className="flex flex-col gap-1" aria-label="Herramientas">
        {tools.map((item) => {
          const Icon = item.icon;
          const active = item.id === tool;
          return (
            <button
              key={item.id}
              type="button"
              onClick={() => setTool(item.id)}
              aria-current={active ? "page" : undefined}
              className={cn(
                "group flex items-start gap-3 rounded-xl px-3 py-2.5 text-left transition-all duration-150",
                active
                  ? "bg-accent-soft text-foreground"
                  : "text-muted-foreground hover:bg-muted hover:text-foreground",
              )}
            >
              <span
                className={cn(
                  "mt-0.5 grid h-8 w-8 shrink-0 place-items-center rounded-lg transition-colors",
                  active
                    ? "bg-accent text-accent-foreground"
                    : "bg-muted text-muted-foreground group-hover:text-foreground",
                )}
              >
                <Icon className="h-4 w-4" />
              </span>
              <span className="min-w-0">
                <span className="block text-sm font-medium">{item.name}</span>
                <span className="block text-[11px] leading-snug text-muted-foreground">
                  {item.description}
                </span>
              </span>
            </button>
          );
        })}
      </nav>

      <p className="mt-auto px-2 text-[11px] leading-relaxed text-muted-foreground">
        Todo el procesamiento ocurre en tu equipo. SpaPDF no envía archivos a
        ningún servidor.
      </p>
    </aside>
  );
}
