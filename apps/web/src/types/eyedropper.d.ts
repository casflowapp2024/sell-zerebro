// Ambient declaration for the Chromium-only EyeDropper API
// (https://developer.mozilla.org/en-US/docs/Web/API/EyeDropper).
// Not part of TS 5.x's bundled `dom` lib yet, so we declare it ourselves.
// Omitted from Window by design: feature-detect with `window.EyeDropper`
// before constructing, since the API is absent in Firefox/Safari.

interface EyeDropperOpenOptions {
  signal?: AbortSignal;
}

interface EyeDropperOpenResult {
  sRGBHex: string;
}

interface EyeDropper {
  open(options?: EyeDropperOpenOptions): Promise<EyeDropperOpenResult>;
}

interface EyeDropperConstructor {
  new (): EyeDropper;
}

interface Window {
  EyeDropper?: EyeDropperConstructor;
}
