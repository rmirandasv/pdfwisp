import { Events } from "@wailsio/runtime";

import * as Service from "../../bindings/github.com/rmirandasv/pdfwisp/internal/appservice/service.js";
import {
  FitMode,
  ImageFormat,
  Orientation,
  PageSizeKind,
  SplitMode,
} from "../../bindings/github.com/rmirandasv/pdfwisp/internal/domain/models.js";
import type {
  FitMode as FitModeValue,
  ImageFormat as ImageFormatValue,
  Orientation as OrientationValue,
  PageSizeKind as PageSizeKindValue,
  SplitMode as SplitModeValue,
} from "./types";
import type {
  BackendInfo,
  ImagesToPDFRequest,
  Job,
  MergeRequest,
  PDFInfo,
  PDFToImagesRequest,
  SplitRequest,
} from "./types";

// Los bindings generados usan enums de TypeScript; la interfaz trabaja con
// cadenas simples. Estas tablas son el único punto de traducción.
const fitModes: Record<FitModeValue, FitMode> = {
  contain: FitMode.FitContain,
  cover: FitMode.FitCover,
  stretch: FitMode.FitStretch,
};

const pageSizes: Record<PageSizeKindValue, PageSizeKind> = {
  a4: PageSizeKind.PageSizeA4,
  letter: PageSizeKind.PageSizeLetter,
  legal: PageSizeKind.PageSizeLegal,
  fit: PageSizeKind.PageSizeFit,
};

const orientations: Record<OrientationValue, Orientation> = {
  auto: Orientation.OrientationAuto,
  portrait: Orientation.OrientationPortrait,
  landscape: Orientation.OrientationLandscape,
};

const imageFormats: Record<ImageFormatValue, ImageFormat> = {
  png: ImageFormat.ImageFormatPNG,
  jpg: ImageFormat.ImageFormatJPG,
};

const splitModes: Record<SplitModeValue, SplitMode> = {
  every_n: SplitMode.SplitEveryN,
  ranges: SplitMode.SplitRanges,
  numbers: SplitMode.SplitNumbers,
};

export const backend = {
  startImagesToPDF: (req: ImagesToPDFRequest): Promise<string> =>
    Service.StartImageToPDF({
      files: req.files,
      pageSize: pageSizes[req.pageSize],
      orientation: orientations[req.orientation],
      marginMm: req.marginMm,
      fit: fitModes[req.fit],
      jpegQuality: req.jpegQuality,
      outputPath: req.outputPath,
    }),

  startPDFToImage: (req: PDFToImagesRequest): Promise<string> =>
    Service.StartPDFToImage({
      inputPath: req.inputPath,
      pages: req.pages,
      format: imageFormats[req.format],
      dpi: req.dpi,
      outputDir: req.outputDir,
      outputZip: req.outputZip,
      transparent: req.transparent,
    }),

  startMerge: (req: MergeRequest): Promise<string> =>
    Service.StartMerge({
      files: req.files,
      dividerPage: req.dividerPage,
      outputPath: req.outputPath,
    }),

  startSplit: (req: SplitRequest): Promise<string> =>
    Service.StartSplit({
      inputPath: req.inputPath,
      mode: splitModes[req.mode],
      everyN: req.everyN,
      ranges: req.ranges,
      outputDir: req.outputDir,
      outputZip: req.outputZip,
    }),

  cancelJob: (jobId: string): Promise<void> => Service.CancelJob(jobId),

  listJobs: (): Promise<Job[]> =>
    Service.ListJobs() as unknown as Promise<Job[]>,

  inspectPDF: (path: string): Promise<PDFInfo> =>
    Service.InspectPDF(path) as unknown as Promise<PDFInfo>,

  backendInfo: (): Promise<BackendInfo> =>
    Service.BackendInfo() as unknown as Promise<BackendInfo>,

  pickImages: async (): Promise<string[]> =>
    (await Service.PickImages()) ?? [],

  pickPDFs: async (): Promise<string[]> => (await Service.PickPDFs()) ?? [],

  pickOutputPDF: async (defaultName: string): Promise<string> =>
    (await Service.PickOutputPDF(defaultName)) ?? "",

  pickOutputFolder: async (): Promise<string> =>
    (await Service.PickOutputFolder()) ?? "",
};

/** Escucha las actualizaciones de los trabajos en curso. */
export function onJobUpdated(handler: (job: Job) => void): () => void {
  return Events.On("job:updated", (event) => {
    handler(event.data as Job);
  });
}

/** Escucha los archivos soltados sobre la ventana. */
export function onFilesDropped(handler: (files: string[]) => void): () => void {
  return Events.On("files-dropped", (event) => {
    const data = event.data as string[] | undefined;
    handler(Array.isArray(data) ? data : []);
  });
}
