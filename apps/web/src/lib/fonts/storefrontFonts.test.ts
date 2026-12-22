import { describe, expect, it, vi } from "vitest";

// next/font/google relies on Next's build-time SWC/webpack loader to turn each named
// export into a real font-loading function; calling the exports directly (as Vitest
// must) throws "X is not a function". Stub every export with a deterministic factory
// so storefrontFonts.ts can be imported and exercised like any other module.
vi.mock("next/font/google", () => {
  const makeFont = (name: string) => (opts: { variable?: string } = {}) => ({
    variable: opts.variable ?? "",
    className: `font-${name.toLowerCase()}`,
    style: { fontFamily: `'${name}', sans-serif` },
  });
  // Vitest resolves ESM named exports statically, so every export storefrontFonts.ts
  // actually imports must be listed explicitly here; a Proxy has no enumerable own
  // properties for the interop layer to see.
  return {
    Bebas_Neue: makeFont("Bebas_Neue"),
    DM_Sans: makeFont("DM_Sans"),
    Figtree: makeFont("Figtree"),
    Fraunces: makeFont("Fraunces"),
    Fredoka: makeFont("Fredoka"),
    Inter: makeFont("Inter"),
    Lato: makeFont("Lato"),
    Lora: makeFont("Lora"),
    Merriweather: makeFont("Merriweather"),
    Montserrat: makeFont("Montserrat"),
    Nunito: makeFont("Nunito"),
    Playfair_Display: makeFont("Playfair_Display"),
    Plus_Jakarta_Sans: makeFont("Plus_Jakarta_Sans"),
    Poppins: makeFont("Poppins"),
    Roboto: makeFont("Roboto"),
  };
});

const {
  DISPLAY_FONTS,
  BODY_FONTS,
  FONT_PAIRINGS,
  resolveDisplayFontFamily,
  resolveBodyFontFamily,
  resolveStorefrontFonts,
} = await import("./storefrontFonts");

describe("storefrontFonts", () => {
  it("resolves a known display font case-insensitively", () => {
    const family = resolveDisplayFontFamily("playfair display");
    expect(family).toContain("Playfair_Display");
  });

  it("falls back to the default display font for an unknown name", () => {
    expect(resolveDisplayFontFamily("Comic Sans MS")).toContain("Fredoka");
  });

  it("falls back to the default display font when given null or undefined", () => {
    expect(resolveDisplayFontFamily(undefined)).toContain("Fredoka");
    expect(resolveDisplayFontFamily(null)).toContain("Fredoka");
  });

  it("falls back to the default body font for an unknown name", () => {
    expect(resolveBodyFontFamily("Nonexistent Font")).toContain("Figtree");
  });

  it("resolves both fonts together from a typography object", () => {
    const result = resolveStorefrontFonts({
      display_font: "Montserrat",
      body_font: "Inter",
    });
    expect(result.displayFontFamily).toContain("Montserrat");
    expect(result.bodyFontFamily).toContain("Inter");
  });

  it("falls back to both defaults when typography is undefined", () => {
    const result = resolveStorefrontFonts(undefined);
    expect(result.displayFontFamily).toContain("Fredoka");
    expect(result.bodyFontFamily).toContain("Figtree");
  });

  it("every font pairing references fonts that actually exist in the catalogs", () => {
    const displayNames = new Set(DISPLAY_FONTS.map((f) => f.name));
    const bodyNames = new Set(BODY_FONTS.map((f) => f.name));
    for (const pair of FONT_PAIRINGS) {
      expect(displayNames.has(pair.displayFont)).toBe(true);
      expect(bodyNames.has(pair.bodyFont)).toBe(true);
    }
  });
});
