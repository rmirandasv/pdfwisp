import { describe, expect, it } from "vitest";

import {
  baseName,
  countSelectedPages,
  countSplitParts,
  extensionOf,
  formatBytes,
  validatePageSelection,
} from "./format";

describe("formatBytes", () => {
  it("formatea bytes", () => {
    expect(formatBytes(0)).toBe("0 B");
    expect(formatBytes(512)).toBe("512 B");
    expect(formatBytes(2048)).toBe("2.0 KB");
    expect(formatBytes(5 * 1024 * 1024)).toBe("5.0 MB");
  });
});

describe("baseName y extensionOf", () => {
  it("quita la ruta y la extensión", () => {
    expect(baseName("/home/usuario/documento.pdf")).toBe("documento");
    expect(baseName("C:\\temp\\factura.PDF")).toBe("factura");
    expect(extensionOf("/tmp/imagen.PNG")).toBe(".png");
    expect(extensionOf("sin-extension")).toBe("");
  });
});

describe("validatePageSelection", () => {
  it("acepta 'all' y vacíos", () => {
    expect(validatePageSelection("all", 10)).toBeNull();
    expect(validatePageSelection("", 10)).toBeNull();
  });

  it("acepta rangos válidos", () => {
    expect(validatePageSelection("1-3,5,8-10", 10)).toBeNull();
  });

  it("rechaza valores fuera del documento", () => {
    expect(validatePageSelection("1-20", 10)).toContain("10 páginas");
  });

  it("rechaza texto no numérico", () => {
    expect(validatePageSelection("abc", 10)).not.toBeNull();
  });
});

describe("countSelectedPages", () => {
  it("cuenta páginas sin repetir", () => {
    expect(countSelectedPages("1-3,3-5", 10)).toBe(5);
    expect(countSelectedPages("all", 7)).toBe(7);
  });
});

describe("countSplitParts", () => {
  it("calcula las partes por bloques", () => {
    expect(countSplitParts("every_n", "3", 10)).toBe(4);
  });

  it("cuenta los rangos", () => {
    expect(countSplitParts("ranges", "1-3,5-7", 10)).toBe(2);
  });
});
