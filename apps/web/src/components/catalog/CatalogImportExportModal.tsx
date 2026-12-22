"use client";

import { useState } from "react";
import {
  AlertCircle,
  CheckCircle2,
  ChevronDown,
  ChevronUp,
  Download,
  FileSpreadsheet,
  HelpCircle,
  Loader2,
  Upload,
  X,
} from "lucide-react";
import { catalogApi, deliveryApi } from "@/lib/api/zerebro";
import { ApiError } from "@/lib/api/client";
import { GoogleSheetImportPanel } from "@/components/catalog/GoogleSheetImportPanel";
import {
  ENTITY_SCHEMAS,
  categoriesToExportRows,
  downloadSpreadsheet,
  normalizeCategoryLookupKey,
  parseCategoryRows,
  parseProductRows,
  parseZoneRows,
  productsToExportRows,
  readSpreadsheetMatrix,
  zonesToExportRows,
  type ExportFormat,
  type ImportEntity,
  type ParsedCategoryImportItem,
  type ParsedImportResult,
  type ParsedProductImportItem,
  type ParsedZoneImportItem,
} from "@/lib/import-export/spreadsheet";
import type { DeliveryZone, Product, ProductCategory } from "@/types/zerebro";

interface Props {
  orgId: string;
  initialEntity: ImportEntity;
  categories: ProductCategory[];
  products: Product[];
  zones: DeliveryZone[];
  onClose: () => void;
  onCategoriesChange: (categories: ProductCategory[]) => void;
  onProductsChange: (products: Product[]) => void;
  onZonesChange: (zones: DeliveryZone[]) => void;
}

type ParsedAny =
  | { entity: "products"; result: ParsedImportResult<ParsedProductImportItem> }
  | { entity: "categories"; result: ParsedImportResult<ParsedCategoryImportItem> }
  | { entity: "zones"; result: ParsedImportResult<ParsedZoneImportItem> };

export function CatalogImportExportModal({
  orgId,
  initialEntity,
  categories,
  products,
  zones,
  onClose,
  onCategoriesChange,
  onProductsChange,
  onZonesChange,
}: Props) {
  const [entity, setEntity] = useState<ImportEntity>(initialEntity);
  const [showColumns, setShowColumns] = useState(true);
  const [importSource, setImportSource] = useState<"file" | "sheets">("file");
  const [selectedFileName, setSelectedFileName] = useState<string | null>(null);
  const [parsed, setParsed] = useState<ParsedAny | null>(null);
  const [parseError, setParseError] = useState<string | null>(null);
  const [importing, setImporting] = useState(false);
  const [progress, setProgress] = useState<{ current: number; total: number } | null>(null);
  const [importSummary, setImportSummary] = useState<{
    created: number;
    updated: number;
    categoriesCreated: number;
    failures: string[];
  } | null>(null);

  const schema = ENTITY_SCHEMAS[entity];
  const savedCount =
    entity === "products"
      ? products.length
      : entity === "categories"
        ? categories.length
        : zones.length;

  function switchEntity(next: ImportEntity) {
    setEntity(next);
    setImportSource("file");
    setSelectedFileName(null);
    setParsed(null);
    setParseError(null);
    setImportSummary(null);
    setProgress(null);
  }

  async function handleDownloadTemplate(format: ExportFormat) {
    await downloadSpreadsheet(schema, schema.exampleRows, format, "plantilla");
  }

  async function handleDownloadSaved(format: ExportFormat) {
    const rows =
      entity === "products"
        ? productsToExportRows(products, categories)
        : entity === "categories"
          ? categoriesToExportRows(categories)
          : zonesToExportRows(zones);
    await downloadSpreadsheet(schema, rows, format, "guardados");
  }

  function parseMatrixForEntity(matrix: string[][]): ParsedAny {
    if (entity === "products") {
      return { entity: "products", result: parseProductRows(matrix, products, categories) };
    }
    if (entity === "categories") {
      return { entity: "categories", result: parseCategoryRows(matrix, categories) };
    }
    return { entity: "zones", result: parseZoneRows(matrix, zones) };
  }

  async function handleFileSelect(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = "";
    if (!file) return;

    setSelectedFileName(file.name);
    setParsed(null);
    setParseError(null);
    setImportSummary(null);

    try {
      const matrix = await readSpreadsheetMatrix(file);
      setParsed(parseMatrixForEntity(matrix));
    } catch (err) {
      setParseError(err instanceof Error ? err.message : "No se pudo leer el archivo.");
    }
  }

  function handleSheetPreview(matrix: string[][]) {
    setSelectedFileName(null);
    setParseError(null);
    setImportSummary(null);
    setParsed(parseMatrixForEntity(matrix));
  }

  async function handleConfirmImport() {
    if (!parsed || parsed.result.items.length === 0 || importing) return;

    setImporting(true);
    setImportSummary(null);
    const total = parsed.result.items.length;
    setProgress({ current: 0, total });

    let created = 0;
    let updated = 0;
    let categoriesCreated = 0;
    const failures: string[] = [];

    try {
      if (parsed.entity === "categories") {
        const nextCategories = [...categories];
        for (let i = 0; i < parsed.result.items.length; i++) {
          const item = parsed.result.items[i];
          setProgress({ current: i + 1, total });
          try {
            if (item.existingId) {
              const saved = await catalogApi.updateCategory(orgId, item.existingId, item.category);
              const idx = nextCategories.findIndex((c) => c.id === saved.id);
              if (idx >= 0) nextCategories[idx] = saved;
              else nextCategories.push(saved);
              updated++;
            } else {
              const saved = await catalogApi.createCategory(orgId, item.category);
              nextCategories.push(saved);
              created++;
            }
          } catch (err) {
            failures.push(
              `Categoría "${item.category.name}": ${
                err instanceof ApiError ? err.message : "error al guardar"
              }`
            );
          }
        }
        onCategoriesChange(nextCategories);
      } else if (parsed.entity === "zones") {
        const nextZones = [...zones];
        for (let i = 0; i < parsed.result.items.length; i++) {
          const item = parsed.result.items[i];
          setProgress({ current: i + 1, total });
          try {
            if (item.existingId) {
              const saved = await deliveryApi.updateZone(orgId, item.existingId, item.zone);
              const idx = nextZones.findIndex((z) => z.id === saved.id);
              if (idx >= 0) nextZones[idx] = saved;
              else nextZones.push(saved);
              updated++;
            } else {
              const saved = await deliveryApi.createZone(orgId, item.zone);
              nextZones.push(saved);
              created++;
            }
          } catch (err) {
            failures.push(
              `Domicilio "${item.zone.name}": ${
                err instanceof ApiError ? err.message : "error al guardar"
              }`
            );
          }
        }
        onZonesChange(nextZones);
      } else {
        const nextCategories = [...categories];
        const categoryIdByNorm = new Map<string, number>();
        for (const c of nextCategories) {
          if (c.id) categoryIdByNorm.set(normalizeCategoryLookupKey(c.name), c.id);
        }

        for (const catName of parsed.result.newCategories) {
          const norm = normalizeCategoryLookupKey(catName);
          if (categoryIdByNorm.has(norm)) continue;
          try {
            const savedCat = await catalogApi.createCategory(orgId, {
              name: catName,
              position: nextCategories.length,
              is_active: true,
            });
            nextCategories.push(savedCat);
            if (savedCat.id) categoryIdByNorm.set(norm, savedCat.id);
            categoriesCreated++;
          } catch (err) {
            failures.push(
              `Categoría "${catName}": ${
                err instanceof ApiError ? err.message : "no se pudo crear"
              }`
            );
          }
        }
        if (categoriesCreated > 0) {
          onCategoriesChange(nextCategories);
        }

        const nextProducts = [...products];
        for (let i = 0; i < parsed.result.items.length; i++) {
          const item = parsed.result.items[i];
          setProgress({ current: i + 1, total });

          const resolvedCatId = item.categoryName
            ? categoryIdByNorm.get(normalizeCategoryLookupKey(item.categoryName)) ??
              item.product.category_id ??
              null
            : item.product.category_id ?? null;

          const payload: Product = {
            ...item.product,
            category_id: resolvedCatId,
          };

          try {
            if (item.existingId) {
              const saved = await catalogApi.updateProduct(orgId, item.existingId, payload);
              const idx = nextProducts.findIndex((p) => p.id === saved.id);
              if (idx >= 0) nextProducts[idx] = saved;
              else nextProducts.push(saved);
              updated++;
            } else {
              const saved = await catalogApi.createProduct(orgId, payload);
              nextProducts.push(saved);
              created++;
            }
          } catch (err) {
            failures.push(
              `Producto "${item.product.name}": ${
                err instanceof ApiError ? err.message : "error al guardar"
              }`
            );
          }
        }
        onProductsChange(nextProducts);
      }
    } finally {
      setImporting(false);
      setProgress(null);
      setImportSummary({ created, updated, categoriesCreated, failures });
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4">
      <div className="max-h-[92vh] w-full max-w-3xl overflow-y-auto rounded-2xl bg-white p-6 shadow-xl space-y-5">
        {/* Header */}
        <div className="flex items-start justify-between gap-4 border-b border-[var(--border)] pb-3">
          <div className="flex items-center gap-2.5">
            <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-[var(--primary)]/10 text-[var(--primary)]">
              <FileSpreadsheet className="h-5 w-5" />
            </div>
            <div>
              <h2 className="text-lg font-semibold">Importar y Exportar (Excel / CSV)</h2>
              <p className="text-xs text-[var(--muted-foreground)]">
                Carga masiva con plantilla o descarga tus datos actuales para editarlos.
              </p>
            </div>
          </div>
          <button
            type="button"
            disabled={importing}
            onClick={onClose}
            className="p-1 rounded-lg hover:bg-[var(--muted)] disabled:opacity-50 cursor-pointer"
          >
            <X className="h-5 w-5" />
          </button>
        </div>

        {/* Entity selector */}
        <div className="flex flex-wrap gap-2">
          {(
            [
              ["products", `Productos (${products.length})`],
              ["categories", `Categorías (${categories.length})`],
              ["zones", `Domicilios (${zones.length})`],
            ] as const
          ).map(([id, label]) => {
            const active = entity === id;
            return (
              <button
                key={id}
                type="button"
                disabled={importing}
                onClick={() => switchEntity(id)}
                className={`rounded-xl px-3.5 py-2 text-xs font-medium border transition cursor-pointer ${
                  active
                    ? "border-[var(--primary)] bg-[var(--primary)] text-white"
                    : "border-[var(--border)] bg-white hover:bg-[var(--muted)]/50"
                }`}
              >
                {label}
              </button>
            );
          })}
        </div>

        {/* How it works guide */}
        <div className="rounded-2xl border border-[var(--border)] bg-[var(--muted)]/25 p-4 space-y-3">
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-2 text-xs font-semibold">
              <HelpCircle className="h-4 w-4 text-[var(--primary)]" />
              ¿Cómo funciona?
            </div>
            <button
              type="button"
              onClick={() => setShowColumns((v) => !v)}
              className="inline-flex items-center gap-1 text-[11px] font-medium text-[var(--primary)] hover:underline cursor-pointer"
            >
              {showColumns ? "Ocultar columnas" : "Ver columnas requeridas"}
              {showColumns ? <ChevronUp className="h-3.5 w-3.5" /> : <ChevronDown className="h-3.5 w-3.5" />}
            </button>
          </div>

          <ol className="grid gap-1.5 text-xs text-[var(--muted-foreground)] list-decimal list-inside">
            <li>
              <strong className="text-[var(--foreground)]">Descarga la plantilla</strong> en Excel o CSV con las columnas requeridas, o descarga tus datos guardados para editarlos.
            </li>
            <li>
              <strong className="text-[var(--foreground)]">Completa las filas sin cambiar los encabezados.</strong>{" "}
              {entity === "products"
                ? "Si un producto tiene varias variantes, repite el mismo nombre en varias filas. Las categorías nuevas se crean automáticamente y los nombres ya existentes se actualizan."
                : "Si un registro tiene el mismo nombre que uno ya guardado, se actualizará en lugar de duplicarse."}
            </li>
            <li>
              <strong className="text-[var(--foreground)]">Sube el archivo (.xlsx o .csv)</strong> abajo para validar cada fila antes de guardar.
            </li>
          </ol>

          {showColumns && (
            <div className="overflow-x-auto rounded-xl border border-[var(--border)] bg-white">
              <table className="w-full text-left text-[11px]">
                <thead className="border-b border-[var(--border)] bg-[var(--muted)]/40 text-[var(--muted-foreground)]">
                  <tr>
                    <th className="px-3 py-2 font-semibold">Columna</th>
                    <th className="px-3 py-2 font-semibold">Requerida</th>
                    <th className="px-3 py-2 font-semibold">Descripción</th>
                    <th className="px-3 py-2 font-semibold">Ejemplo</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[var(--border)]">
                  {schema.columns.map((col) => (
                    <tr key={col.key}>
                      <td className="px-3 py-1.5 font-mono font-medium">{col.label}</td>
                      <td className="px-3 py-1.5">
                        {col.required ? (
                          <span className="rounded-full bg-amber-100 px-2 py-0.5 text-[10px] font-semibold text-amber-800">
                            Obligatoria
                          </span>
                        ) : (
                          <span className="text-[var(--muted-foreground)]">Opcional</span>
                        )}
                      </td>
                      <td className="px-3 py-1.5 text-[var(--muted-foreground)]">{col.description}</td>
                      <td className="px-3 py-1.5 font-mono text-[10px]">{col.example || "—"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>

        {/* Downloads: Templates + Saved Data */}
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="rounded-2xl border border-[var(--border)] p-4 space-y-2.5">
            <p className="text-xs font-semibold uppercase tracking-wide text-[var(--muted-foreground)]">
              1. Descargar plantilla ({schema.title})
            </p>
            <p className="text-xs text-[var(--muted-foreground)]">
              Incluye las columnas requeridas y filas de ejemplo.
            </p>
            <div className="flex flex-wrap gap-2 pt-1">
              <button
                type="button"
                onClick={() => handleDownloadTemplate("xlsx")}
                className="inline-flex items-center gap-1.5 rounded-xl border border-[var(--border)] px-3 py-2 text-xs font-medium hover:bg-[var(--muted)]/50 cursor-pointer"
              >
                <Download className="h-3.5 w-3.5" /> Plantilla Excel (.xlsx)
              </button>
              <button
                type="button"
                onClick={() => handleDownloadTemplate("csv")}
                className="inline-flex items-center gap-1.5 rounded-xl border border-[var(--border)] px-3 py-2 text-xs font-medium hover:bg-[var(--muted)]/50 cursor-pointer"
              >
                <Download className="h-3.5 w-3.5" /> Plantilla CSV (.csv)
              </button>
            </div>
          </div>

          <div className="rounded-2xl border border-[var(--border)] p-4 space-y-2.5">
            <p className="text-xs font-semibold uppercase tracking-wide text-[var(--muted-foreground)]">
              2. Descargar datos guardados ({savedCount})
            </p>
            <p className="text-xs text-[var(--muted-foreground)]">
              Exporta lo que ya tienes guardado para respaldar o editar en masa.
            </p>
            <div className="flex flex-wrap gap-2 pt-1">
              <button
                type="button"
                disabled={savedCount === 0}
                onClick={() => handleDownloadSaved("xlsx")}
                className="inline-flex items-center gap-1.5 rounded-xl border border-[var(--border)] px-3 py-2 text-xs font-medium hover:bg-[var(--muted)]/50 disabled:opacity-40 cursor-pointer"
              >
                <Download className="h-3.5 w-3.5" /> Exportar Excel (.xlsx)
              </button>
              <button
                type="button"
                disabled={savedCount === 0}
                onClick={() => handleDownloadSaved("csv")}
                className="inline-flex items-center gap-1.5 rounded-xl border border-[var(--border)] px-3 py-2 text-xs font-medium hover:bg-[var(--muted)]/50 disabled:opacity-40 cursor-pointer"
              >
                <Download className="h-3.5 w-3.5" /> Exportar CSV (.csv)
              </button>
            </div>
            <p className="pt-1 text-[11px] text-[var(--muted-foreground)]">
              Para llevarlo a Google Sheets: abre Sheets →{" "}
              <strong className="text-[var(--foreground)]">Archivo → Importar → Subir</strong>, elige el
              archivo exportado, y luego vuelve aquí para enlazarlo abajo.
            </p>
          </div>
        </div>

        {/* Upload Area */}
        <div className="rounded-2xl border border-dashed border-[var(--border)] p-5 space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="text-xs font-semibold uppercase tracking-wide text-[var(--muted-foreground)]">
              3. Cargar {schema.title}
            </p>
            <div className="flex gap-1.5">
              {(
                [
                  ["file", "Subir archivo"],
                  ["sheets", "Google Sheets"],
                ] as const
              ).map(([id, label]) => (
                <button
                  key={id}
                  type="button"
                  disabled={importing}
                  onClick={() => setImportSource(id)}
                  className={`rounded-lg px-3 py-1.5 text-[11px] font-medium border cursor-pointer ${
                    importSource === id
                      ? "border-[var(--primary)] bg-emerald-50 text-[var(--primary)]"
                      : "border-[var(--border)]"
                  }`}
                >
                  {label}
                </button>
              ))}
            </div>
          </div>

          {importSource === "file" ? (
            <div className="flex flex-wrap items-center justify-between gap-3">
              <p className="text-xs text-[var(--muted-foreground)]">
                {selectedFileName
                  ? `Archivo seleccionado: ${selectedFileName}`
                  : "Acepta archivos .xlsx (Excel) o .csv"}
              </p>
              <label className="inline-flex items-center gap-2 rounded-xl bg-[var(--primary)] px-4 py-2 text-xs font-medium text-white hover:opacity-90 cursor-pointer">
                <Upload className="h-3.5 w-3.5" />
                {selectedFileName ? "Elegir otro archivo" : "Seleccionar archivo"}
                <input
                  type="file"
                  accept=".xlsx,.csv,text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
                  disabled={importing}
                  onChange={handleFileSelect}
                  className="sr-only"
                />
              </label>
            </div>
          ) : (
            <GoogleSheetImportPanel orgId={orgId} entity={entity} onPreview={handleSheetPreview} />
          )}

          {parseError && (
            <div className="flex items-start gap-2 rounded-xl bg-red-50 px-3.5 py-2.5 text-xs text-red-700">
              <AlertCircle className="h-4 w-4 shrink-0 mt-0.5" />
              <span>{parseError}</span>
            </div>
          )}

          {parsed && (
            <div className="space-y-3 pt-1">
              <div className="rounded-xl bg-[var(--muted)]/40 px-3.5 py-2.5 text-xs space-y-1">
                <p className="font-medium">
                  {parsed.result.totalRows} fila(s) leída(s) ·{" "}
                  <span className="text-emerald-700">{parsed.result.createCount} nuevo(s)</span> ·{" "}
                  <span className="text-blue-700">{parsed.result.updateCount} para actualizar</span>
                  {parsed.result.newCategories.length > 0 && (
                    <span className="text-amber-700">
                      {" "}
                      · {parsed.result.newCategories.length} categoría(s) nueva(s) se crearán
                    </span>
                  )}
                </p>
              </div>

              {parsed.result.errors.length > 0 && (
                <div className="rounded-xl bg-red-50 px-3.5 py-2.5 text-xs text-red-700 space-y-1 max-h-36 overflow-y-auto">
                  <p className="font-semibold">
                    Se encontraron {parsed.result.errors.length} error(es) (esas filas se omitirán):
                  </p>
                  <ul className="list-disc list-inside space-y-0.5">
                    {parsed.result.errors.map((err, idx) => (
                      <li key={idx}>{err}</li>
                    ))}
                  </ul>
                </div>
              )}
            </div>
          )}

          {importSummary && (
            <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-3.5 py-3 text-xs text-emerald-900 space-y-1.5">
              <div className="flex items-center gap-2 font-semibold">
                <CheckCircle2 className="h-4 w-4 text-emerald-700" />
                Importación finalizada: {importSummary.created} creado(s), {importSummary.updated}{" "}
                actualizado(s)
                {importSummary.categoriesCreated > 0 &&
                  ` · ${importSummary.categoriesCreated} categoría(s) creada(s)`}
                .
              </div>
              {importSummary.failures.length > 0 && (
                <ul className="list-disc list-inside text-red-700 space-y-0.5">
                  {importSummary.failures.map((msg, i) => (
                    <li key={i}>{msg}</li>
                  ))}
                </ul>
              )}
            </div>
          )}
        </div>

        {/* Footer */}
        <div className="flex items-center justify-end gap-2 border-t border-[var(--border)] pt-3">
          <button
            type="button"
            disabled={importing}
            onClick={onClose}
            className="rounded-xl border border-[var(--border)] px-4 py-2 text-sm disabled:opacity-50 cursor-pointer"
          >
            Cerrar
          </button>
          <button
            type="button"
            disabled={!parsed || parsed.result.items.length === 0 || importing}
            onClick={handleConfirmImport}
            className="inline-flex items-center gap-2 rounded-xl bg-[var(--primary)] px-5 py-2 text-sm font-medium text-white disabled:opacity-40 cursor-pointer"
          >
            {importing && <Loader2 className="h-4 w-4 animate-spin" />}
            {importing && progress
              ? `Importando ${progress.current}/${progress.total}...`
              : "Confirmar importación"}
          </button>
        </div>
      </div>
    </div>
  );
}
