// Tipos espejo de los structs de Go (internal/domain). Deben coincidir con las
// etiquetas JSON del backend.

export type PageSizeKind = "a4" | "letter" | "legal" | "fit";
export type Orientation = "auto" | "portrait" | "landscape";
export type FitMode = "contain" | "cover" | "stretch";
export type ImageFormat = "png" | "jpg";
export type SplitMode = "every_n" | "ranges" | "numbers";

export interface ImagesToPDFRequest {
  files: string[];
  pageSize: PageSizeKind;
  orientation: Orientation;
  marginMm: number;
  fit: FitMode;
  jpegQuality: number;
  outputPath: string;
}

export interface PDFToImagesRequest {
  inputPath: string;
  pages: string;
  format: ImageFormat;
  dpi: number;
  outputDir: string;
  outputZip: string;
  transparent: boolean;
}

export interface MergeRequest {
  files: string[];
  dividerPage: boolean;
  outputPath: string;
}

export interface SplitRequest {
  inputPath: string;
  mode: SplitMode;
  everyN: number;
  ranges: string;
  outputDir: string;
  outputZip: string;
}

export type JobState =
  | "queued"
  | "running"
  | "done"
  | "failed"
  | "cancelled";

export interface Job {
  id: string;
  kind: string;
  state: JobState;
  progress: {
    jobId: string;
    kind: string;
    current: number;
    total: number;
    percent: number;
    label: string;
  };
  error?: string;
  startedAt: string;
  finishedAt?: string;
}

export interface PDFInfo {
  path: string;
  name: string;
  fileSize: number;
  pageCount: number;
  pageSizes: { width: number; height: number }[];
}

export interface BackendInfo {
  name: string;
  version: string;
}

export type ToolId =
  | "images-to-pdf"
  | "pdf-to-images"
  | "merge"
  | "split";
