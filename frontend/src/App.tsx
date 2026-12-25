import { useEffect } from "react";
import { CircleAlert, CircleCheck, Info, X } from "lucide-react";

import { JobBar } from "@/components/JobBar";
import { Sidebar } from "@/components/Sidebar";
import { TopBar } from "@/components/TopBar";
import { Button } from "@/components/ui/button";
import { ImagesToPdfView } from "@/features/images-to-pdf/ImagesToPdfView";
import { MergeView } from "@/features/merge/MergeView";
import { PdfToImagesView } from "@/features/pdf-to-images/PdfToImagesView";
import { SplitView } from "@/features/split/SplitView";
import { backend, onFilesDropped, onJobUpdated } from "@/lib/api";
import { useMediaQuery } from "@/lib/useMediaQuery";
import { useAppStore } from "@/state/store";

function Notice() {
  const notice = useAppStore((state) => state.notice);
  const dismiss = useAppStore((state) => state.dismissNotice);

  useEffect(() => {
    if (!notice) {
      return;
    }
    const timer = window.setTimeout(dismiss, 5000);
    return () => window.clearTimeout(timer);
  }, [notice, dismiss]);

  if (!notice) {
    return null;
  }

  const Icon =
    notice.tone === "success"
      ? CircleCheck
      : notice.tone === "danger"
        ? CircleAlert
        : Info;

  return (
    <div className="fixed bottom-6 right-6 z-50 flex max-w-sm items-start gap-3 rounded-xl border border-border bg-card px-4 py-3 shadow-card animate-in-up">
      <Icon
        className={
          notice.tone === "success"
            ? "mt-0.5 h-4 w-4 text-success"
            : notice.tone === "danger"
              ? "mt-0.5 h-4 w-4 text-danger"
              : "mt-0.5 h-4 w-4 text-accent"
        }
      />
      <p className="text-sm">{notice.message}</p>
      <Button
        variant="ghost"
        size="icon"
        className="h-6 w-6"
        aria-label="Cerrar aviso"
        onClick={dismiss}
      >
        <X className="h-3.5 w-3.5" />
      </Button>
    </div>
  );
}

export function App() {
  const tool = useAppStore((state) => state.tool);
  const theme = useAppStore((state) => state.theme);
  const upsertJob = useAppStore((state) => state.upsertJob);
  const setBackend = useAppStore((state) => state.setBackend);
  const notify = useAppStore((state) => state.notify);
  const addImageFiles = useAppStore((state) => state.addImageFiles);
  const addMergeFiles = useAppStore((state) => state.addMergeFiles);
  const setPdfFiles = useAppStore((state) => state.setPdfFiles);
  const sidebarOpen = useAppStore((state) => state.sidebarOpen);
  const setSidebarOpen = useAppStore((state) => state.setSidebarOpen);

  // Por debajo de 1024px el sidebar se dibuja como cajón superpuesto.
  const compact = useMediaQuery("(max-width: 1023px)");

  useEffect(() => {
    if (!compact) {
      setSidebarOpen(false);
    }
  }, [compact, setSidebarOpen]);

  useEffect(() => {
    if (!compact || !sidebarOpen) {
      return;
    }
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        setSidebarOpen(false);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [compact, sidebarOpen, setSidebarOpen]);

  useEffect(() => {
    document.documentElement.classList.toggle("dark", theme === "dark");
  }, [theme]);

  useEffect(() => {
    backend
      .backendInfo()
      .then(setBackend)
      .catch(() => {
        // Si el backend no está disponible la app sigue siendo usable.
      });

    backend
      .listJobs()
      .then((jobs) => jobs.forEach(upsertJob))
      .catch(() => undefined);
  }, [setBackend, upsertJob]);

  useEffect(() => {
    const offJob = onJobUpdated((job) => {
      upsertJob(job);
      if (job.state === "failed") {
        notify(job.error || "La operación falló", "danger");
      }
    });

    const offDrop = onFilesDropped((files) => {
      if (files.length === 0) {
        return;
      }
      const active = useAppStore.getState().tool;
      if (active === "images-to-pdf") {
        addImageFiles(files);
      } else if (active === "merge") {
        addMergeFiles(files);
      } else {
        setPdfFiles([files[0]]);
      }
    });

    return () => {
      offJob();
      offDrop();
    };
  }, [upsertJob, notify, addImageFiles, addMergeFiles, setPdfFiles]);

  return (
    <div className="flex h-full min-h-screen bg-background text-foreground">
      <Sidebar compact={compact} />
      {compact && sidebarOpen ? (
        <div
          className="fixed inset-0 z-30 bg-black/50"
          aria-hidden="true"
          onClick={() => setSidebarOpen(false)}
        />
      ) : null}
      <div className="flex min-w-0 flex-1 flex-col">
        <TopBar compact={compact} />
        <main className="@container scrollbar-thin flex-1 overflow-y-auto px-4 py-5 sm:px-6 lg:px-8 lg:py-7">
          {tool === "images-to-pdf" ? <ImagesToPdfView /> : null}
          {tool === "pdf-to-images" ? <PdfToImagesView /> : null}
          {tool === "merge" ? <MergeView /> : null}
          {tool === "split" ? <SplitView /> : null}
        </main>
        <JobBar />
      </div>
      <Notice />
    </div>
  );
}
