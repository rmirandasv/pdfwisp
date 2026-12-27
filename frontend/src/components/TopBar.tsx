import { Info, Menu, Moon, Sun } from "lucide-react";
import { useState } from "react";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from "@/components/ui/dialog";
import { Badge } from "@/components/ui/badge";
import { useAppStore } from "@/state/store";
import type { ToolId } from "@/lib/types";

const titles: Record<ToolId, { title: string; subtitle: string }> = {
  "images-to-pdf": {
    title: "Imágenes a PDF",
    subtitle: "Selecciona tus imágenes y genera un PDF en un solo paso.",
  },
  "pdf-to-images": {
    title: "PDF a imágenes",
    subtitle: "Convierte cada página del documento en PNG o JPG.",
  },
  merge: {
    title: "Combinar PDF",
    subtitle: "Une varios documentos en un único PDF, en el orden que elijas.",
  },
  split: {
    title: "Partir PDF",
    subtitle: "Divide un documento en varios archivos por bloques o rangos.",
  },
};

interface TopBarProps {
  /** En modo compacto se muestra el botón que abre el cajón de herramientas. */
  compact?: boolean;
}

export function TopBar({ compact = false }: TopBarProps) {
  const tool = useAppStore((state) => state.tool);
  const theme = useAppStore((state) => state.theme);
  const toggleTheme = useAppStore((state) => state.toggleTheme);
  const backend = useAppStore((state) => state.backend);
  const sidebarOpen = useAppStore((state) => state.sidebarOpen);
  const toggleSidebar = useAppStore((state) => state.toggleSidebar);
  const [aboutOpen, setAboutOpen] = useState(false);

  const meta = titles[tool];

  return (
    <header className="flex items-start justify-between gap-4 border-b border-border px-4 py-4 sm:px-6 lg:px-8 lg:py-6">
      <div className="flex min-w-0 items-start gap-2">
        {compact ? (
          <Button
            variant="ghost"
            size="icon"
            className="-ml-2 shrink-0"
            onClick={toggleSidebar}
            aria-label="Mostrar herramientas"
            aria-expanded={sidebarOpen}
            aria-controls="app-sidebar"
          >
            <Menu className="h-5 w-5" />
          </Button>
        ) : null}
        <div className="min-w-0">
          <div className="flex items-center gap-3">
            <h1 className="text-xl font-semibold tracking-tight">{meta.title}</h1>
            {backend ? (
              <Badge tone="success" className="hidden sm:inline-flex">
                {backend.name}
              </Badge>
            ) : null}
          </div>
          <p className="mt-1 text-sm text-muted-foreground">{meta.subtitle}</p>
        </div>
      </div>

      <div className="flex items-center gap-2">
        <Button
          variant="ghost"
          size="icon"
          onClick={toggleTheme}
          aria-label={theme === "dark" ? "Usar tema claro" : "Usar tema oscuro"}
          title={theme === "dark" ? "Tema claro" : "Tema oscuro"}
        >
          {theme === "dark" ? (
            <Sun className="h-4 w-4" />
          ) : (
            <Moon className="h-4 w-4" />
          )}
        </Button>
        <Button
          variant="ghost"
          size="icon"
          onClick={() => setAboutOpen(true)}
          aria-label="Acerca de PDF Wisp"
          title="Acerca de"
        >
          <Info className="h-4 w-4" />
        </Button>
      </div>

      <Dialog open={aboutOpen} onOpenChange={setAboutOpen}>
        <DialogContent>
          <DialogTitle>PDF Wisp</DialogTitle>
          <DialogDescription>
            Conversor y editor de PDF de escritorio. Versión{" "}
            {backend?.version ?? "0.1.0"}.
          </DialogDescription>
          <DialogBody>
            <dl className="grid grid-cols-3 gap-3 text-sm">
              <div className="col-span-1 text-muted-foreground">Motor PDF</div>
              <dd className="col-span-2 font-medium">
                {backend?.name ?? "PDFium"}
              </dd>

              <div className="col-span-1 text-muted-foreground">Licencia</div>
              <dd className="col-span-2 font-medium">
                Compra única, uso perpetuo
              </dd>

              <div className="col-span-1 text-muted-foreground">Privacidad</div>
              <dd className="col-span-2 font-medium">
                100% local, sin telemetría
              </dd>
            </dl>
            <p className="text-xs leading-relaxed text-muted-foreground">
              PDF Wisp usa PDFium (BSD-3-Clause), pdfcpu (Apache-2.0) y gopdf
              (MIT). Los avisos completos de licencias de terceros están
              incluidos en el instalador.
            </p>
          </DialogBody>
        </DialogContent>
      </Dialog>
    </header>
  );
}
