import { create } from "zustand";

import type { BackendInfo, Job, ToolId } from "@/lib/types";

type Theme = "light" | "dark";

interface AppState {
  tool: ToolId;
  theme: Theme;
  jobs: Job[];
  backend: BackendInfo | null;

  // Archivos seleccionados por herramienta.
  imageFiles: string[];
  pdfFiles: string[];
  mergeFiles: string[];

  notice: { message: string; tone: "success" | "danger" | "info" } | null;

  // Estado del sidebar: en modo compacto se dibuja como cajón superpuesto.
  sidebarOpen: boolean;

  setTool: (tool: ToolId) => void;
  setSidebarOpen: (open: boolean) => void;
  toggleSidebar: () => void;
  toggleTheme: () => void;
  setBackend: (info: BackendInfo) => void;
  upsertJob: (job: Job) => void;
  dismissNotice: () => void;
  notify: (
    message: string,
    tone?: "success" | "danger" | "info",
  ) => void;

  addImageFiles: (files: string[]) => void;
  removeImageFile: (index: number) => void;
  moveImageFile: (from: number, to: number) => void;
  clearImageFiles: () => void;

  setPdfFiles: (files: string[]) => void;

  addMergeFiles: (files: string[]) => void;
  removeMergeFile: (index: number) => void;
  moveMergeFile: (from: number, to: number) => void;
  clearMergeFiles: () => void;
}

const THEME_KEY = "pdfwisp.theme";

function initialTheme(): Theme {
  const stored = localStorage.getItem(THEME_KEY);
  if (stored === "light" || stored === "dark") {
    return stored;
  }
  return window.matchMedia("(prefers-color-scheme: light)").matches
    ? "light"
    : "dark";
}

export const useAppStore = create<AppState>((set, get) => ({
  tool: "images-to-pdf",
  theme: initialTheme(),
  jobs: [],
  backend: null,
  imageFiles: [],
  pdfFiles: [],
  mergeFiles: [],
  notice: null,
  sidebarOpen: false,

  setTool: (tool) => set({ tool }),

  setSidebarOpen: (sidebarOpen) => set({ sidebarOpen }),
  toggleSidebar: () =>
    set((state) => ({ sidebarOpen: !state.sidebarOpen })),

  toggleTheme: () => {
    const theme = get().theme === "dark" ? "light" : "dark";
    localStorage.setItem(THEME_KEY, theme);
    document.documentElement.classList.toggle("dark", theme === "dark");
    set({ theme });
  },

  setBackend: (backend) => set({ backend }),

  upsertJob: (job) =>
    set((state) => {
      const index = state.jobs.findIndex((item) => item.id === job.id);
      if (index === -1) {
        return { jobs: [...state.jobs, job] };
      }
      const jobs = [...state.jobs];
      jobs[index] = job;
      return { jobs };
    }),

  notify: (message, tone = "info") => set({ notice: { message, tone } }),
  dismissNotice: () => set({ notice: null }),

  addImageFiles: (files) =>
    set((state) => {
      const known = new Set(state.imageFiles);
      const next = files.filter((file) => !known.has(file));
      return { imageFiles: [...state.imageFiles, ...next] };
    }),
  removeImageFile: (index) =>
    set((state) => ({
      imageFiles: state.imageFiles.filter((_, i) => i !== index),
    })),
  moveImageFile: (from, to) =>
    set((state) => {
      const files = [...state.imageFiles];
      if (from < 0 || from >= files.length || to < 0 || to >= files.length) {
        return state;
      }
      const [moved] = files.splice(from, 1);
      files.splice(to, 0, moved);
      return { imageFiles: files };
    }),
  clearImageFiles: () => set({ imageFiles: [] }),

  setPdfFiles: (files) => set({ pdfFiles: files }),

  addMergeFiles: (files) =>
    set((state) => {
      const known = new Set(state.mergeFiles);
      const next = files.filter((file) => !known.has(file));
      return { mergeFiles: [...state.mergeFiles, ...next] };
    }),
  removeMergeFile: (index) =>
    set((state) => ({
      mergeFiles: state.mergeFiles.filter((_, i) => i !== index),
    })),
  moveMergeFile: (from, to) =>
    set((state) => {
      const files = [...state.mergeFiles];
      if (from < 0 || from >= files.length || to < 0 || to >= files.length) {
        return state;
      }
      const [moved] = files.splice(from, 1);
      files.splice(to, 0, moved);
      return { mergeFiles: files };
    }),
  clearMergeFiles: () => set({ mergeFiles: [] }),
}));
