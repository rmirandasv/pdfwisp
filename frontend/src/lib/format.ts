import type { SplitMode } from "./types";

/** Convierte bytes en un texto legible (KB, MB, GB). */
export function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) {
    return "0 B";
  }
  const units = ["B", "KB", "MB", "GB", "TB"];
  const index = Math.min(
    Math.floor(Math.log(bytes) / Math.log(1024)),
    units.length - 1,
  );
  const value = bytes / 1024 ** index;
  return `${value.toFixed(index === 0 ? 0 : 1)} ${units[index]}`;
}

/** Devuelve el nombre del archivo sin ruta ni extensión. */
export function baseName(path: string): string {
  const base = path.split(/[\\/]/).pop() ?? path;
  const dot = base.lastIndexOf(".");
  return dot > 0 ? base.slice(0, dot) : base;
}

/** Devuelve la extensión en minúsculas, con punto. */
export function extensionOf(path: string): string {
  const base = path.split(/[\\/]/).pop() ?? path;
  const dot = base.lastIndexOf(".");
  return dot > 0 ? base.slice(dot).toLowerCase() : "";
}

/**
 * Valida una selección de páginas ("1-3,5,8-10") contra el número de
 * páginas del documento. Devuelve null cuando la selección es válida.
 */
export function validatePageSelection(
  selection: string,
  pageCount: number,
): string | null {
  const trimmed = selection.trim();
  if (!trimmed || trimmed.toLowerCase() === "all") {
    return null;
  }
  if (!/^[0-9,s-]+$/.test(trimmed)) {
    return "Usa un formato como 1-3,5,8-10";
  }
  for (const chunk of trimmed.split(",")) {
    const part = chunk.trim();
    if (!part) {
      continue;
    }
    const parts = part.split("-");
    if (parts.length > 2) {
      return `El rango "${part}" no es válido`;
    }
    const numbers = parts.map((value) => Number.parseInt(value.trim(), 10));
    if (numbers.some((value) => !Number.isFinite(value) || value < 1)) {
      return `El rango "${part}" no es válido`;
    }
    const [from, to = from] = numbers;
    if (to > pageCount) {
      return `El documento solo tiene ${pageCount} páginas`;
    }
  }
  return null;
}

/** Cuenta cuántas páginas seleccionaría una expresión. */
export function countSelectedPages(selection: string, pageCount: number): number {
  const trimmed = selection.trim();
  if (!trimmed || trimmed.toLowerCase() === "all") {
    return pageCount;
  }
  const selected = new Set<number>();
  for (const chunk of trimmed.split(",")) {
    const part = chunk.trim();
    if (!part) {
      continue;
    }
    const parts = part.split("-");
    const from = Number.parseInt(parts[0].trim(), 10);
    const to = parts.length > 1 ? Number.parseInt(parts[1].trim(), 10) : from;
    if (!Number.isFinite(from) || !Number.isFinite(to)) {
      continue;
    }
    for (let page = Math.min(from, to); page <= Math.max(from, to); page++) {
      if (page >= 1 && page <= pageCount) {
        selected.add(page);
      }
    }
  }
  return selected.size;
}

/** Calcula cuántas partes generará un particionado. */
export function countSplitParts(
  mode: SplitMode,
  value: string,
  pageCount: number,
): number {
  if (mode === "every_n") {
    const n = Number.parseInt(value, 10);
    if (!Number.isFinite(n) || n < 1 || pageCount < 1) {
      return 0;
    }
    return Math.ceil(pageCount / n);
  }
  if (mode === "ranges") {
    return value
      .split(",")
      .map((part) => part.trim())
      .filter(Boolean).length;
  }
  return 1;
}

/** Etiqueta legible para el modo de particionado. */
export function splitModeLabel(mode: SplitMode): string {
  switch (mode) {
    case "every_n":
      return "Cada N páginas";
    case "ranges":
      return "Por rangos";
    case "numbers":
      return "Extraer páginas";
  }
}
