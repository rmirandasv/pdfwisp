import { CircleAlert, CircleCheck, LoaderCircle, X } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Progress } from "@/components/ui/progress";
import { backend } from "@/lib/api";
import { useAppStore } from "@/state/store";

export function JobBar() {
  const jobs = useAppStore((state) => state.jobs);
  const notify = useAppStore((state) => state.notify);

  const active = jobs.filter(
    (job) => job.state === "running" || job.state === "queued",
  );
  const last = jobs[jobs.length - 1];

  if (active.length === 0 && (!last || last.state === "running")) {
    return null;
  }

  const job = active[0] ?? last;
  if (!job) {
    return null;
  }

  const cancel = async () => {
    try {
      await backend.cancelJob(job.id);
    } catch (error) {
      notify(
        error instanceof Error ? error.message : "No se pudo cancelar",
        "danger",
      );
    }
  };

  return (
    <div className="flex items-center gap-4 border-t border-border bg-card/80 px-8 py-3 backdrop-blur">
      <span className="grid h-8 w-8 shrink-0 place-items-center rounded-lg bg-muted">
        {job.state === "done" ? (
          <CircleCheck className="h-4 w-4 text-success" />
        ) : job.state === "failed" ? (
          <CircleAlert className="h-4 w-4 text-danger" />
        ) : (
          <LoaderCircle className="h-4 w-4 animate-spin text-accent" />
        )}
      </span>

      <div className="min-w-0 flex-1">
        <div className="flex items-center justify-between gap-3">
          <p className="truncate text-sm font-medium">
            {job.state === "done"
              ? "Operación completada"
              : job.state === "failed"
                ? "La operación falló"
                : job.state === "cancelled"
                  ? "Operación cancelada"
                  : "Procesando…"}
          </p>
          <p className="shrink-0 text-xs text-muted-foreground">
            {job.progress.label || job.kind}
          </p>
        </div>
        <Progress value={job.progress.percent} className="mt-2" />
        {job.error ? (
          <p className="mt-1 text-xs text-danger">{job.error}</p>
        ) : null}
      </div>

      {job.state === "running" || job.state === "queued" ? (
        <Button variant="ghost" size="sm" onClick={cancel}>
          <X className="h-4 w-4" />
          Cancelar
        </Button>
      ) : null}
    </div>
  );
}
