import "@testing-library/jest-dom/vitest";

import { fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { App } from "./App";
import { useAppStore } from "@/state/store";

vi.mock("@/lib/api", () => ({
  backend: {
    backendInfo: async () => ({ name: "PDFium", version: "0.1.0" }),
    listJobs: async () => [],
  },
  onFilesDropped: () => () => {},
  onJobUpdated: () => () => {},
}));

/** jsdom no evalúa media queries: siempre devuelve false. */
function stubMatchMedia(matches: boolean) {
  Object.defineProperty(window, "matchMedia", {
    writable: true,
    configurable: true,
    value: (query: string) => ({
      matches,
      media: query,
      onchange: null,
      addEventListener: () => {},
      removeEventListener: () => {},
      addListener: () => {},
      removeListener: () => {},
      dispatchEvent: () => false,
    }),
  });
}

function sidebar() {
  const element = document.getElementById("app-sidebar");
  if (!element) {
    throw new Error("no se encontró el sidebar");
  }
  return element;
}

function menuButton() {
  return screen.getByRole("button", { name: "Mostrar herramientas" });
}

describe("layout compacto", () => {
  beforeEach(() => {
    useAppStore.setState({ sidebarOpen: false, tool: "images-to-pdf" });
  });

  afterEach(() => {
    stubMatchMedia(false);
  });

  it("oculta el botón de menú cuando la ventana es ancha", () => {
    stubMatchMedia(false);
    render(<App />);

    expect(
      screen.queryByRole("button", { name: "Mostrar herramientas" }),
    ).toBeNull();
    expect(sidebar()).not.toHaveAttribute("inert");
  });

  it("muestra el botón de menú cuando la ventana es estrecha", () => {
    stubMatchMedia(true);
    render(<App />);

    expect(menuButton()).toBeInTheDocument();
    expect(sidebar()).toHaveAttribute("inert");
  });

  it("abre y cierra el cajón con el botón de menú", () => {
    stubMatchMedia(true);
    render(<App />);

    fireEvent.click(menuButton());
    expect(menuButton()).toHaveAttribute("aria-expanded", "true");
    expect(sidebar()).not.toHaveAttribute("inert");

    fireEvent.click(menuButton());
    expect(menuButton()).toHaveAttribute("aria-expanded", "false");
    expect(sidebar()).toHaveAttribute("inert");
  });

  it("cierra el cajón al elegir una herramienta", () => {
    stubMatchMedia(true);
    render(<App />);

    fireEvent.click(menuButton());
    fireEvent.click(screen.getByRole("button", { name: /Combinar PDF/ }));

    expect(menuButton()).toHaveAttribute("aria-expanded", "false");
    expect(sidebar()).toHaveAttribute("inert");
    expect(useAppStore.getState().tool).toBe("merge");
  });

  it("cierra el cajón con la tecla Escape", () => {
    stubMatchMedia(true);
    render(<App />);

    fireEvent.click(menuButton());
    fireEvent.keyDown(window, { key: "Escape" });

    expect(menuButton()).toHaveAttribute("aria-expanded", "false");
    expect(sidebar()).toHaveAttribute("inert");
  });

  it("cierra el cajón al pulsar el fondo oscurecido", () => {
    stubMatchMedia(true);
    render(<App />);

    fireEvent.click(menuButton());
    const backdrop = document.querySelector("div[aria-hidden='true'].fixed");
    expect(backdrop).not.toBeNull();
    fireEvent.click(backdrop as Element);

    expect(menuButton()).toHaveAttribute("aria-expanded", "false");
    expect(sidebar()).toHaveAttribute("inert");
  });
});
