"use client";

import { useEffect, useRef, useState } from "react";
import { ImageOff, Loader2, Upload } from "lucide-react";
import { ApiError } from "@/lib/api/client";

interface UploadedMedia {
  image_key: string;
  image_url: string;
}

interface ImageUploadFieldProps {
  label: string;
  helperText?: string;
  previewUrl?: string | null;
  /** "square" shows a compact thumbnail next to the upload button (logos).
   * "wide" shows a full-width banner-shaped preview above the button (hero banners). */
  layout?: "square" | "wide";
  onUpload: (file: File) => Promise<UploadedMedia>;
  onUploaded: (result: UploadedMedia) => void;
  /** When provided, a "Quitar" button appears whenever an image is set. */
  onRemove?: () => void;
}

export function ImageUploadField({
  label,
  helperText,
  previewUrl,
  layout = "square",
  onUpload,
  onUploaded,
  onRemove,
}: ImageUploadFieldProps) {
  const inputRef = useRef<HTMLInputElement>(null);
  const [uploading, setUploading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  // Shows the just-picked file instantly, before the upload round-trip resolves,
  // instead of leaving the old image (or a blank box) up while uploading.
  const [localPreview, setLocalPreview] = useState<string | null>(null);

  useEffect(() => {
    return () => {
      if (localPreview) URL.revokeObjectURL(localPreview);
    };
  }, [localPreview]);

  async function handleFile(file: File) {
    const objectUrl = URL.createObjectURL(file);
    setLocalPreview(objectUrl);
    setUploading(true);
    setError(null);
    try {
      const result = await onUpload(file);
      onUploaded(result);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No pudimos subir la imagen.");
    } finally {
      setUploading(false);
      setLocalPreview((prev) => {
        if (prev) URL.revokeObjectURL(prev);
        return null;
      });
    }
  }

  const effectivePreview = localPreview ?? previewUrl;

  const preview = (
    <div
      className={`relative shrink-0 overflow-hidden rounded-xl border border-dashed border-[var(--border)] bg-[var(--muted)]/40 ${
        layout === "wide" ? "aspect-[21/9] w-full" : "aspect-square w-28"
      }`}
    >
      {effectivePreview ? (
        // eslint-disable-next-line @next/next/no-img-element
        <img src={effectivePreview} alt={label} className="h-full w-full object-cover" />
      ) : (
        <div className="flex h-full w-full items-center justify-center text-[var(--muted-foreground)]">
          <ImageOff className="h-6 w-6" />
        </div>
      )}
      {uploading && (
        <div className="absolute inset-0 flex items-center justify-center bg-white/70">
          <Loader2 className="h-5 w-5 animate-spin text-[var(--primary)]" />
        </div>
      )}
    </div>
  );

  const controls = (
    <div className="space-y-1.5">
      <div className="flex flex-wrap items-center gap-2">
        <button
          type="button"
          disabled={uploading}
          onClick={() => inputRef.current?.click()}
          className="inline-flex items-center gap-1.5 rounded-xl border border-[var(--border)] bg-white px-3.5 py-2 text-xs font-medium hover:bg-[var(--muted)] disabled:opacity-50 cursor-pointer"
        >
          <Upload className="h-3.5 w-3.5" />
          {uploading ? "Subiendo..." : effectivePreview ? "Cambiar imagen" : "Subir imagen"}
        </button>
        {onRemove && effectivePreview && !uploading && (
          <button
            type="button"
            onClick={onRemove}
            className="rounded-xl px-2.5 py-2 text-xs text-red-600 hover:bg-red-50 cursor-pointer"
          >
            Quitar
          </button>
        )}
      </div>
      {helperText && <p className="text-[11px] text-[var(--muted-foreground)]">{helperText}</p>}
      {error && <p className="text-[11px] text-red-600">{error}</p>}
    </div>
  );

  return (
    <div className="space-y-2">
      <label className="block text-xs font-medium text-[var(--muted-foreground)]">{label}</label>
      {layout === "wide" ? (
        <div className="space-y-3">
          {preview}
          {controls}
        </div>
      ) : (
        <div className="flex items-center gap-4">
          {preview}
          {controls}
        </div>
      )}

      <input
        ref={inputRef}
        type="file"
        accept="image/jpeg,image/png,image/webp,image/gif"
        className="hidden"
        onChange={(e) => {
          const file = e.target.files?.[0];
          e.target.value = "";
          if (file) void handleFile(file);
        }}
      />
    </div>
  );
}
