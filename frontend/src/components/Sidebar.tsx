import {
  Combine,
  FileImage,
  FileText,
  Scissors,
  X,
} from "lucide-react";

import { Button } from "@/components/ui/button";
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

interface SidebarProps {
  /**
   * En modo compacto el sidebar deja de ser una columna fija y se dibuja
   * como cajón superpuesto, igual que en una app móvil.
   */
  compact?: boolean;
}

export function Sidebar({ compact = false }: SidebarProps) {
  const tool = useAppStore((state) => state.tool);
  const setTool = useAppStore((state) => state.setTool);
  const open = useAppStore((state) => state.sidebarOpen);
  const setSidebarOpen = useAppStore((state) => state.setSidebarOpen);

  const handleSelect = (id: ToolId) => {
    setTool(id);
    if (compact) {
      setSidebarOpen(false);
    }
  };

  return (
    <aside
      id="app-sidebar"
      inert={compact && !open ? true : undefined}
      className={cn(
        "flex w-64 shrink-0 flex-col gap-1 border-r border-border p-4",
        compact
          ? cn(
              "fixed inset-y-0 left-0 z-40 bg-card shadow-card transition-transform duration-200 ease-out",
            !open && "-translate-x-full",
          )
          : "bg-card/60",
      )}
    >
      <div className="mb-6 flex items-center gap-3 px-2">
        <div className="grid h-9 w-9 shrink-0 place-items-center rounded-xl bg-accent text-accent-foreground shadow-sm">
          <FileText className="h-5 w-5" />
        </div>
        <div className="min-w-0 leading-tight">
          <p className="truncate text-sm font-semibold tracking-tight">PDF Wisp</p>
          <p className="truncate text-[11px] text-muted-foreground">
            Conversor local de PDF
          </p>
        </div>
        {compact ? (
          <Button
            variant="ghost"
            size="icon"
            className="ml-auto h-8 w-8 shrink-0"
            aria-label="Cerrar herramientas"
            onClick={() => setSidebarOpen(false)}
          >
            <X className="h-4 w-4" />
          </Button>
        ) : null}
      </div>

      <nav className="flex flex-col gap-1" aria-label="Herramientas">
        {tools.map((item) => {
          const Icon = item.icon;
          const active = item.id === tool;
          return (
            <button
              key={item.id}
              type="button"
              onClick={() => handleSelect(item.id)}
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
        Todo el procesamiento ocurre en tu equipo. PDF Wisp no envía archivos a
        ningún servidor.
      </p>
    </aside>
  );
}
