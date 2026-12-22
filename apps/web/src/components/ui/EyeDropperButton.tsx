"use client";

import { Pipette } from "lucide-react";

interface EyeDropperButtonProps {
  /** Called with an uppercase hex string (e.g. "#FF8800") when a color is picked. */
  onPick: (hex: string) => void;
  className?: string;
}

/**
 * Button that opens the browser's native eyedropper (window.EyeDropper), letting
 * the user sample a color from anywhere on screen. Chromium-only API (Chrome, Edge,
 * Opera) — renders nothing on browsers that lack it (Firefox, Safari), so the
 * sibling <input type="color"> swatch remains the only way to pick a color there.
 */
export function EyeDropperButton({ onPick, className }: EyeDropperButtonProps) {
  if (typeof window === "undefined" || !window.EyeDropper) {
    return null;
  }

  async function handleClick() {
    const eyeDropper = new window.EyeDropper!();
    try {
      const result = await eyeDropper.open();
      onPick(result.sRGBHex.toUpperCase());
    } catch (err) {
      if (err instanceof DOMException && err.name === "AbortError") return;
      console.error("No pudimos leer el color seleccionado.", err);
    }
  }

  return (
    <button
      type="button"
      onClick={() => void handleClick()}
      title="Elegir color de la pantalla"
      aria-label="Elegir color de la pantalla"
      className={
        className ??
        "inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-md text-[var(--muted-foreground)] hover:bg-[var(--muted)] hover:text-[var(--foreground)] cursor-pointer"
      }
    >
      <Pipette className="h-3.5 w-3.5" />
    </button>
  );
}
