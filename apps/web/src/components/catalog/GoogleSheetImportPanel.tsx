"use client";

import { useEffect, useState } from "react";
import { AlertTriangle, Link2, Loader2, RefreshCw, Unlink } from "lucide-react";
import { catalogApi } from "@/lib/api/zerebro";
import { ApiError } from "@/lib/api/client";
import type { ImportEntity } from "@/lib/import-export/spreadsheet";
import type { CatalogSheetLink } from "@/types/zerebro";

interface Props {
  orgId: string;
  entity: ImportEntity;
  onPreview: (matrix: string[][]) => void;
}

/**
 * The Google Sheets side of catalog import: paste a public share link, preview its
 * rows through the exact same row-by-row validation an uploaded file goes through
 * (the parent owns that — this component only fetches rows and hands them back), and
 * optionally remember the link to re-sync later without pasting it again.
 */
export function GoogleSheetImportPanel({ orgId, entity, onPreview }: Props) {
  const [sheetUrl, setSheetUrl] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [rememberLink, setRememberLink] = useState(true);
  const [links, setLinks] = useState<CatalogSheetLink[]>([]);
  const [syncing, setSyncing] = useState(false);

  useEffect(() => {
    let active = true;
    catalogApi
      .listSheetLinks(orgId)
      .then((list) => {
        if (active) setLinks(list);
      })
      .catch(() => {
        // A failed load here just means the "linked sheet" card doesn't show yet;
        // pasting a URL and previewing still works without it.
      });
    return () => {
      active = false;
    };
  }, [orgId]);

  const link = links.find((l) => l.entity === entity) ?? null;

  async function handlePreview() {
    const url = sheetUrl.trim();
    if (!url) return;
    setLoading(true);
    setError(null);
    try {
      const { rows } = await catalogApi.previewSheet(orgId, url);
      onPreview(rows);
      if (rememberLink) {
        const saved = await catalogApi.saveSheetLink(orgId, entity, url);
        setLinks((prev) => [...prev.filter((l) => l.entity !== entity), saved]);
      }
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No pudimos leer la hoja.");
    } finally {
      setLoading(false);
    }
  }

  async function handleResync() {
    if (!link) return;
    setSyncing(true);
    setError(null);
    try {
      const saved = await catalogApi.saveSheetLink(orgId, entity, link.sheet_url);
      setLinks((prev) => [...prev.filter((l) => l.entity !== entity), saved]);
      if (saved.last_error) {
        setError(saved.last_error);
        return;
      }
      const { rows } = await catalogApi.previewSheet(orgId, link.sheet_url);
      onPreview(rows);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No pudimos sincronizar la hoja.");
    } finally {
      setSyncing(false);
    }
  }

  async function handleDisconnect() {
    if (!link) return;
    await catalogApi.deleteSheetLink(orgId, entity);
    setLinks((prev) => prev.filter((l) => l.entity !== entity));
  }

  return (
    <div className="space-y-3">
      <div className="rounded-xl bg-[var(--muted)]/30 px-3.5 py-2.5 text-[11px] text-[var(--muted-foreground)]">
        En Google Sheets: <strong>Compartir</strong> → <strong>Cualquier persona con el enlace</strong> →{" "}
        <strong>Lector</strong>. Luego copia la URL y pégala aquí.
      </div>

      <div className="flex flex-wrap gap-2">
        <input
          placeholder="https://docs.google.com/spreadsheets/d/..."
          value={sheetUrl}
          onChange={(e) => setSheetUrl(e.target.value)}
          className="min-w-0 flex-1 rounded-xl border border-[var(--border)] px-3 py-2 text-xs"
        />
        <button
          type="button"
          disabled={loading || !sheetUrl.trim()}
          onClick={handlePreview}
          className="inline-flex items-center gap-1.5 rounded-xl bg-[var(--primary)] px-4 py-2 text-xs font-medium text-white disabled:opacity-40 cursor-pointer"
        >
          {loading && <Loader2 className="h-3.5 w-3.5 animate-spin" />}
          Previsualizar
        </button>
      </div>

      <label className="flex items-center gap-1.5 text-[11px] text-[var(--muted-foreground)] cursor-pointer">
        <input
          type="checkbox"
          checked={rememberLink}
          onChange={(e) => setRememberLink(e.target.checked)}
        />
        Recordar este enlace para volver a sincronizar
      </label>

      {error && (
        <div className="flex items-start gap-2 rounded-xl bg-red-50 px-3.5 py-2.5 text-xs text-red-700">
          <AlertTriangle className="h-4 w-4 shrink-0 mt-0.5" />
          <span>{error}</span>
        </div>
      )}

      {link && (
        <div className="rounded-xl border border-[var(--border)] px-3.5 py-2.5 text-xs space-y-1.5">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span className="flex items-center gap-1.5 font-medium">
              <Link2 className="h-3.5 w-3.5" /> Hoja enlazada
            </span>
            <div className="flex items-center gap-3">
              <button
                type="button"
                onClick={handleResync}
                disabled={syncing}
                className="inline-flex items-center gap-1 text-[var(--primary)] hover:underline disabled:opacity-40 cursor-pointer"
              >
                <RefreshCw className={`h-3 w-3 ${syncing ? "animate-spin" : ""}`} />
                Volver a sincronizar
              </button>
              <button
                type="button"
                onClick={handleDisconnect}
                className="inline-flex items-center gap-1 text-red-600 hover:underline cursor-pointer"
              >
                <Unlink className="h-3 w-3" />
                Desconectar
              </button>
            </div>
          </div>
          <p className="text-[var(--muted-foreground)]">
            {link.last_synced_at
              ? `Última sincronización: ${new Date(link.last_synced_at).toLocaleString("es-CO")} · ${
                  link.last_row_count ?? 0
                } fila(s)`
              : "Todavía no se ha sincronizado con éxito."}
          </p>
          {link.last_error && (
            <p className="text-red-600">La última sincronización falló: {link.last_error}</p>
          )}
        </div>
      )}
    </div>
  );
}
