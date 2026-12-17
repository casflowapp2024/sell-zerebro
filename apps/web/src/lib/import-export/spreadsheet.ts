import type { DeliveryZone, Product, ProductCategory, ProductVariant } from "@/types/zerebro";

export type ImportEntity = "products" | "categories" | "zones";
export type ExportFormat = "xlsx" | "csv";

export interface ColumnSpec {
  key: string;
  label: string;
  required: boolean;
  description: string;
  example: string;
}

export interface EntitySchema {
  entity: ImportEntity;
  title: string;
  fileBaseName: string;
  sheetName: string;
  columns: ColumnSpec[];
  exampleRows: Record<string, string | number>[];
}

export interface ParsedImportResult<T> {
  totalRows: number;
  items: T[];
  errors: string[];
  newCategories: string[];
  createCount: number;
  updateCount: number;
}

export interface ParsedProductImportItem {
  existingId?: number;
  categoryName: string | null;
  product: Product;
}

export interface ParsedCategoryImportItem {
  existingId?: number;
  category: ProductCategory;
}

export interface ParsedZoneImportItem {
  existingId?: number;
  zone: DeliveryZone;
}

export const ENTITY_SCHEMAS: Record<ImportEntity, EntitySchema> = {
  products: {
    entity: "products",
    title: "Productos",
    fileBaseName: "productos",
    sheetName: "Productos",
    columns: [
      { key: "nombre", label: "nombre", required: true, description: "Nombre del producto. Repite el mismo nombre en varias filas para agregar variantes.", example: "Pan de Arequipe" },
      { key: "categoria", label: "categoria", required: false, description: "Nombre de la categoría (si no existe, se crea automáticamente).", example: "Panes artesanales" },
      { key: "descripcion", label: "descripcion", required: false, description: "Descripción corta visible en la tienda.", example: "Horneado con masa madre" },
      { key: "tipo", label: "tipo", required: false, description: "fisico o digital (por defecto: fisico).", example: "fisico" },
      { key: "variante", label: "variante", required: false, description: "Nombre de la presentación (por defecto: Estándar).", example: "Personal" },
      { key: "precio", label: "precio", required: true, description: "Precio en pesos, número mayor o igual a 0.", example: "12000" },
      { key: "controlar_stock", label: "controlar_stock", required: false, description: "si o no (por defecto: no).", example: "si" },
      { key: "stock", label: "stock", required: false, description: "Cantidad disponible (si controlar_stock es si).", example: "20" },
      { key: "destacado", label: "destacado", required: false, description: "si o no para mostrarlo en Favoritos.", example: "si" },
      { key: "mitad_y_mitad", label: "mitad_y_mitad", required: false, description: "si o no para permitir combinar mitades.", example: "no" },
      { key: "activo", label: "activo", required: false, description: "si o no (por defecto: si).", example: "si" },
      { key: "url_descarga", label: "url_descarga", required: false, description: "Enlace de descarga (solo para productos digitales).", example: "" },
    ],
    exampleRows: [
      {
        nombre: "Pizza Margarita",
        categoria: "Pizzas",
        descripcion: "Tomate italiano, mozzarella y albahaca",
        tipo: "fisico",
        variante: "Personal",
        precio: 22000,
        controlar_stock: "no",
        stock: 0,
        destacado: "si",
        mitad_y_mitad: "si",
        activo: "si",
        url_descarga: "",
      },
      {
        nombre: "Pizza Margarita",
        categoria: "Pizzas",
        descripcion: "Tomate italiano, mozzarella y albahaca",
        tipo: "fisico",
        variante: "Grande",
        precio: 38000,
        controlar_stock: "no",
        stock: 0,
        destacado: "si",
        mitad_y_mitad: "si",
        activo: "si",
        url_descarga: "",
      },
      {
        nombre: "Guía de Masa Madre (PDF)",
        categoria: "Digitales",
        descripcion: "Recetario descargable paso a paso",
        tipo: "digital",
        variante: "Estándar",
        precio: 15000,
        controlar_stock: "no",
        stock: 0,
        destacado: "no",
        mitad_y_mitad: "no",
        activo: "si",
        url_descarga: "https://ejemplo.com/guia.pdf",
      },
    ],
  },
  categories: {
    entity: "categories",
    title: "Categorías",
    fileBaseName: "categorias",
    sheetName: "Categorías",
    columns: [
      { key: "nombre", label: "nombre", required: true, description: "Nombre de la categoría.", example: "Panes artesanales" },
      { key: "descripcion", label: "descripcion", required: false, description: "Descripción opcional de la categoría.", example: "Horneados cada mañana" },
      { key: "posicion", label: "posicion", required: false, description: "Orden numérico en la tienda (0, 1, 2...).", example: "1" },
      { key: "activo", label: "activo", required: false, description: "si o no (por defecto: si).", example: "si" },
    ],
    exampleRows: [
      { nombre: "Panes artesanales", descripcion: "Horneados cada mañana", posicion: 0, activo: "si" },
      { nombre: "Bebidas", descripcion: "Jugos, cafés y sodas", posicion: 1, activo: "si" },
    ],
  },
  zones: {
    entity: "zones",
    title: "Domicilios",
    fileBaseName: "domicilios",
    sheetName: "Domicilios",
    columns: [
      { key: "nombre", label: "nombre", required: true, description: "Nombre del barrio o zona de entrega.", example: "Bocagrande" },
      { key: "costo", label: "costo", required: true, description: "Costo del domicilio (>= 0).", example: "6000" },
      { key: "alias", label: "alias", required: false, description: "Nombres alternativos separados por coma.", example: "Boca, Laguito" },
      { key: "pedido_minimo", label: "pedido_minimo", required: false, description: "Monto mínimo de compra (opcional).", example: "25000" },
      { key: "envio_gratis_desde", label: "envio_gratis_desde", required: false, description: "Monto desde el cual el envío es gratis (opcional).", example: "80000" },
      { key: "minutos_estimados", label: "minutos_estimados", required: false, description: "Tiempo estimado de entrega en minutos (opcional).", example: "35" },
      { key: "activo", label: "activo", required: false, description: "si o no (por defecto: si).", example: "si" },
    ],
    exampleRows: [
      {
        nombre: "Bocagrande",
        costo: 6000,
        alias: "Boca, Laguito",
        pedido_minimo: 25000,
        envio_gratis_desde: 80000,
        minutos_estimados: 35,
        activo: "si",
      },
      {
        nombre: "Centro Histórico",
        costo: 5000,
        alias: "Centro, Getsemaní",
        pedido_minimo: "",
        envio_gratis_desde: "",
        minutos_estimados: 25,
        activo: "si",
      },
    ],
  },
};

function normalizeKey(raw: string): string {
  return raw
    .trim()
    .toLowerCase()
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/[\s-]+/g, "_");
}

function normalizeTextMatch(raw: string): string {
  return raw
    .trim()
    .toLowerCase()
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "");
}

const HEADER_ALIASES: Record<string, string> = {
  name: "nombre",
  producto: "nombre",
  category: "categoria",
  description: "descripcion",
  type: "tipo",
  product_type: "tipo",
  variant: "variante",
  etiqueta: "variante",
  price: "precio",
  track_inventory: "controlar_stock",
  track_stock: "controlar_stock",
  quantity: "stock",
  cantidad: "stock",
  is_featured: "destacado",
  featured: "destacado",
  favorito: "destacado",
  is_splittable: "mitad_y_mitad",
  splittable: "mitad_y_mitad",
  is_active: "activo",
  active: "activo",
  download_url: "url_descarga",
  position: "posicion",
  orden: "posicion",
  cost: "costo",
  tarifa: "costo",
  aliases: "alias",
  min_order_amount: "pedido_minimo",
  free_shipping_threshold: "envio_gratis_desde",
  estimated_minutes: "minutos_estimados",
};

function canonicalHeader(raw: string): string {
  const norm = normalizeKey(raw);
  return HEADER_ALIASES[norm] ?? norm;
}

function parseBool(raw: string, defaultValue: boolean): { value: boolean; error?: string } {
  const norm = normalizeTextMatch(raw);
  if (norm === "") return { value: defaultValue };
  if (["si", "true", "1", "yes", "s", "x", "activo", "activa"].includes(norm)) {
    return { value: true };
  }
  if (["no", "false", "0", "n", "inactivo", "inactiva"].includes(norm)) {
    return { value: false };
  }
  return { value: defaultValue, error: `valor booleano inválido "${raw}" (usa si o no)` };
}

function parseNumber(
  raw: string,
  options: { required?: boolean; min?: number; integer?: boolean } = {}
): { value: number | null; error?: string } {
  const trimmed = raw.trim();
  if (trimmed === "") {
    if (options.required) {
      return { value: null, error: "es obligatorio" };
    }
    return { value: null };
  }

  let cleaned = trimmed.replace(/[$\s]/g, "");
  if (/^\d{1,3}(\.\d{3})+$/.test(cleaned)) {
    cleaned = cleaned.replace(/\./g, "");
  } else if (/^\d{1,3}(,\d{3})+$/.test(cleaned)) {
    cleaned = cleaned.replace(/,/g, "");
  } else if (/^\d+,\d{1,2}$/.test(cleaned)) {
    cleaned = cleaned.replace(",", ".");
  }

  const num = Number(cleaned);
  if (!Number.isFinite(num)) {
    return { value: null, error: `"${raw}" no es un número válido` };
  }
  if (options.min !== undefined && num < options.min) {
    return { value: null, error: `debe ser mayor o igual a ${options.min}` };
  }
  if (options.integer && !Number.isInteger(num)) {
    return { value: null, error: `debe ser un número entero` };
  }
  return { value: num };
}

function parseProductType(raw: string): { value: "physical" | "digital"; error?: string } {
  const norm = normalizeTextMatch(raw);
  if (norm === "" || norm === "fisico" || norm === "physical") {
    return { value: "physical" };
  }
  if (norm === "digital") {
    return { value: "digital" };
  }
  return { value: "physical", error: `tipo inválido "${raw}" (usa fisico o digital)` };
}

// ======================== CSV Read & Write ========================

function detectCsvDelimiter(text: string): string {
  const firstLine = text.split(/\r?\n/, 1)[0] ?? "";
  let commas = 0;
  let semicolons = 0;
  let inQuotes = false;
  for (let i = 0; i < firstLine.length; i++) {
    const ch = firstLine[i];
    if (ch === '"') inQuotes = !inQuotes;
    else if (!inQuotes) {
      if (ch === ",") commas++;
      else if (ch === ";") semicolons++;
    }
  }
  return semicolons > commas ? ";" : ",";
}

export function parseCsvMatrix(rawText: string): string[][] {
  const text = rawText.replace(/^\uFEFF/, "");
  const delimiter = detectCsvDelimiter(text);
  const rows: string[][] = [];
  let row: string[] = [];
  let cell = "";
  let inQuotes = false;

  for (let i = 0; i < text.length; i++) {
    const ch = text[i];
    if (inQuotes) {
      if (ch === '"') {
        if (text[i + 1] === '"') {
          cell += '"';
          i++;
        } else {
          inQuotes = false;
        }
      } else {
        cell += ch;
      }
    } else if (ch === '"') {
      inQuotes = true;
    } else if (ch === delimiter) {
      row.push(cell);
      cell = "";
    } else if (ch === "\r" || ch === "\n") {
      if (ch === "\r" && text[i + 1] === "\n") i++;
      row.push(cell);
      if (row.some((c) => c.trim() !== "")) {
        rows.push(row);
      }
      row = [];
      cell = "";
    } else {
      cell += ch;
    }
  }

  row.push(cell);
  if (row.some((c) => c.trim() !== "")) {
    rows.push(row);
  }
  return rows;
}

function escapeCsvCell(value: unknown): string {
  const str = value === null || value === undefined ? "" : String(value);
  if (/[",\r\n;]/.test(str)) {
    return `"${str.replace(/"/g, '""')}"`;
  }
  return str;
}

// ======================== ExcelJS Read & Write ========================

function extractExcelCellText(value: unknown): string {
  if (value === null || value === undefined) return "";
  if (typeof value === "string" || typeof value === "number" || typeof value === "boolean") {
    return String(value);
  }
  if (value instanceof Date) {
    return value.toISOString();
  }
  if (typeof value === "object") {
    const obj = value as Record<string, unknown>;
    if ("result" in obj && obj.result !== undefined && obj.result !== null) {
      return extractExcelCellText(obj.result);
    }
    if ("richText" in obj && Array.isArray(obj.richText)) {
      return obj.richText.map((part) => String((part as { text?: string }).text ?? "")).join("");
    }
    if ("text" in obj && obj.text !== undefined) {
      return String(obj.text);
    }
  }
  return String(value);
}

export async function readSpreadsheetMatrix(file: File): Promise<string[][]> {
  const lower = file.name.toLowerCase();
  if (lower.endsWith(".csv")) {
    const text = await file.text();
    return parseCsvMatrix(text);
  }

  if (lower.endsWith(".xlsx")) {
    const ExcelJS = await import("exceljs");
    const workbook = new ExcelJS.Workbook();
    const buffer = await file.arrayBuffer();
    await workbook.xlsx.load(buffer);
    const worksheet = workbook.worksheets[0];
    if (!worksheet) return [];

    const matrix: string[][] = [];
    let maxCols = 0;
    worksheet.eachRow({ includeEmpty: false }, (row) => {
      maxCols = Math.max(maxCols, row.cellCount);
    });

    worksheet.eachRow({ includeEmpty: false }, (row) => {
      const cells: string[] = [];
      for (let col = 1; col <= maxCols; col++) {
        cells.push(extractExcelCellText(row.getCell(col).value));
      }
      if (cells.some((c) => c.trim() !== "")) {
        matrix.push(cells);
      }
    });
    return matrix;
  }

  throw new Error("Formato no compatible. Sube un archivo .xlsx o .csv.");
}

function triggerDownload(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = filename;
  document.body.appendChild(anchor);
  anchor.click();
  anchor.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

export async function downloadSpreadsheet(
  schema: EntitySchema,
  rows: Record<string, string | number | null | undefined>[],
  format: ExportFormat,
  filenameSuffix: string
) {
  const headers = schema.columns.map((c) => c.label);
  const filename = `${schema.fileBaseName}-${filenameSuffix}.${format}`;

  if (format === "csv") {
    const lines = [
      headers.map(escapeCsvCell).join(","),
      ...rows.map((r) => headers.map((h) => escapeCsvCell(r[h])).join(",")),
    ];
    const blob = new Blob(["\uFEFF" + lines.join("\r\n")], {
      type: "text/csv;charset=utf-8;",
    });
    triggerDownload(blob, filename);
    return;
  }

  const ExcelJS = await import("exceljs");
  const workbook = new ExcelJS.Workbook();
  const sheet = workbook.addWorksheet(schema.sheetName);

  sheet.columns = schema.columns.map((col) => {
    const longestCell = rows.reduce((max, r) => {
      const len = String(r[col.label] ?? "").length;
      return Math.max(max, len);
    }, col.label.length);
    return {
      header: col.label,
      key: col.label,
      width: Math.min(Math.max(longestCell + 4, 14), 42),
    };
  });

  const headerRow = sheet.getRow(1);
  headerRow.font = { bold: true, color: { argb: "FF1F2937" } };
  headerRow.fill = {
    type: "pattern",
    pattern: "solid",
    fgColor: { argb: "FFF3F4F6" },
  };
  sheet.views = [{ state: "frozen", ySplit: 1 }];

  for (const r of rows) {
    const cleanRow: Record<string, string | number> = {};
    for (const h of headers) {
      const val = r[h];
      cleanRow[h] = val === null || val === undefined ? "" : val;
    }
    sheet.addRow(cleanRow);
  }

  const buffer = await workbook.xlsx.writeBuffer();
  const blob = new Blob([buffer], {
    type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
  });
  triggerDownload(blob, filename);
}

// ======================== Export Mappers ========================

export function categoriesToExportRows(
  categories: ProductCategory[]
): Record<string, string | number>[] {
  return categories.map((c) => ({
    nombre: c.name,
    descripcion: c.description ?? "",
    posicion: c.position,
    activo: c.is_active ? "si" : "no",
  }));
}

export function productsToExportRows(
  products: Product[],
  categories: ProductCategory[]
): Record<string, string | number>[] {
  const categoryNameById = new Map<number, string>();
  for (const c of categories) {
    if (c.id) categoryNameById.set(c.id, c.name);
  }

  const rows: Record<string, string | number>[] = [];
  for (const p of products) {
    const catName =
      p.category_name || (p.category_id ? categoryNameById.get(p.category_id) ?? "" : "");
    const variants =
      p.variants.length > 0
        ? p.variants
        : [
            {
              label: "Estándar",
              price: 0,
              is_active: true,
              quantity: 0,
              low_stock_threshold: 5,
              track_inventory: false,
            },
          ];

    for (const v of variants) {
      rows.push({
        nombre: p.name,
        categoria: catName,
        descripcion: p.description ?? "",
        tipo: p.product_type === "digital" ? "digital" : "fisico",
        variante: v.label || "Estándar",
        precio: v.price,
        controlar_stock: v.track_inventory ? "si" : "no",
        stock: v.quantity,
        destacado: p.is_featured ? "si" : "no",
        mitad_y_mitad: p.is_splittable ? "si" : "no",
        activo: p.is_active ? "si" : "no",
        url_descarga: p.digital_asset?.download_url ?? "",
      });
    }
  }
  return rows;
}

export function zonesToExportRows(
  zones: DeliveryZone[]
): Record<string, string | number>[] {
  return zones.map((z) => ({
    nombre: z.name,
    costo: z.cost,
    alias: z.aliases.join(", "),
    pedido_minimo: z.min_order_amount ?? "",
    envio_gratis_desde: z.free_shipping_threshold ?? "",
    minutos_estimados: z.estimated_minutes ?? "",
    activo: z.is_active ? "si" : "no",
  }));
}

// ======================== Row Indexing & Parsers ========================

function buildRowObjects(matrix: string[][], requiredColumns: string[]): {
  rows: { rowNumber: number; data: Record<string, string> }[];
  errors: string[];
} {
  if (matrix.length === 0) {
    return { rows: [], errors: ["El archivo está vacío."] };
  }

  const headers = matrix[0].map((h) => canonicalHeader(h));
  const missing = requiredColumns.filter((col) => !headers.includes(col));
  if (missing.length > 0) {
    return {
      rows: [],
      errors: [`Faltan columnas obligatorias en el encabezado: ${missing.join(", ")}.`],
    };
  }

  const rows: { rowNumber: number; data: Record<string, string> }[] = [];
  for (let i = 1; i < matrix.length; i++) {
    const rawRow = matrix[i];
    const data: Record<string, string> = {};
    for (let j = 0; j < headers.length; j++) {
      const h = headers[j];
      if (!h) continue;
      if (!(h in data)) {
        data[h] = (rawRow[j] ?? "").trim();
      }
    }
    if (Object.values(data).some((v) => v !== "")) {
      rows.push({ rowNumber: i + 1, data });
    }
  }

  if (rows.length === 0) {
    return { rows: [], errors: ["El archivo no tiene filas de datos para importar."] };
  }

  return { rows, errors: [] };
}

export function parseCategoryRows(
  matrix: string[][],
  existingCategories: ProductCategory[]
): ParsedImportResult<ParsedCategoryImportItem> {
  const { rows, errors } = buildRowObjects(matrix, ["nombre"]);
  if (errors.length > 0) {
    return { totalRows: 0, items: [], errors, newCategories: [], createCount: 0, updateCount: 0 };
  }

  const existingByName = new Map<string, ProductCategory>();
  for (const c of existingCategories) {
    existingByName.set(normalizeTextMatch(c.name), c);
  }

  const seenInFile = new Set<string>();
  const items: ParsedCategoryImportItem[] = [];
  const rowErrors: string[] = [];
  let createCount = 0;
  let updateCount = 0;

  for (const { rowNumber, data } of rows) {
    const name = data.nombre?.trim() ?? "";
    if (!name) {
      rowErrors.push(`Fila ${rowNumber}: "nombre" es obligatorio.`);
      continue;
    }

    const norm = normalizeTextMatch(name);
    if (seenInFile.has(norm)) {
      rowErrors.push(`Fila ${rowNumber}: categoría duplicada "${name}" en el archivo.`);
      continue;
    }
    seenInFile.add(norm);

    const posParsed = parseNumber(data.posicion ?? "", { min: 0, integer: true });
    if (posParsed.error) {
      rowErrors.push(`Fila ${rowNumber} (posicion): ${posParsed.error}.`);
      continue;
    }

    const activeParsed = parseBool(data.activo ?? "", true);
    if (activeParsed.error) {
      rowErrors.push(`Fila ${rowNumber} (activo): ${activeParsed.error}.`);
      continue;
    }

    const existing = existingByName.get(norm);
    if (existing?.id) updateCount++;
    else createCount++;

    items.push({
      existingId: existing?.id,
      category: {
        id: existing?.id,
        name,
        description: data.descripcion || null,
        position: posParsed.value ?? existing?.position ?? existingCategories.length + createCount,
        is_active: activeParsed.value,
      },
    });
  }

  return {
    totalRows: rows.length,
    items,
    errors: rowErrors,
    newCategories: [],
    createCount,
    updateCount,
  };
}

export function parseZoneRows(
  matrix: string[][],
  existingZones: DeliveryZone[]
): ParsedImportResult<ParsedZoneImportItem> {
  const { rows, errors } = buildRowObjects(matrix, ["nombre", "costo"]);
  if (errors.length > 0) {
    return { totalRows: 0, items: [], errors, newCategories: [], createCount: 0, updateCount: 0 };
  }

  const existingByName = new Map<string, DeliveryZone>();
  for (const z of existingZones) {
    existingByName.set(normalizeTextMatch(z.name), z);
  }

  const seenInFile = new Set<string>();
  const items: ParsedZoneImportItem[] = [];
  const rowErrors: string[] = [];
  let createCount = 0;
  let updateCount = 0;

  for (const { rowNumber, data } of rows) {
    const name = data.nombre?.trim() ?? "";
    if (!name) {
      rowErrors.push(`Fila ${rowNumber}: "nombre" es obligatorio.`);
      continue;
    }

    const norm = normalizeTextMatch(name);
    if (seenInFile.has(norm)) {
      rowErrors.push(`Fila ${rowNumber}: zona duplicada "${name}" en el archivo.`);
      continue;
    }
    seenInFile.add(norm);

    const costParsed = parseNumber(data.costo ?? "", { required: true, min: 0 });
    if (costParsed.error || costParsed.value === null) {
      rowErrors.push(`Fila ${rowNumber} (costo): ${costParsed.error ?? "es obligatorio"}.`);
      continue;
    }

    const minOrderParsed = parseNumber(data.pedido_minimo ?? "", { min: 0 });
    if (minOrderParsed.error) {
      rowErrors.push(`Fila ${rowNumber} (pedido_minimo): ${minOrderParsed.error}.`);
      continue;
    }

    const freeShipParsed = parseNumber(data.envio_gratis_desde ?? "", { min: 0 });
    if (freeShipParsed.error) {
      rowErrors.push(`Fila ${rowNumber} (envio_gratis_desde): ${freeShipParsed.error}.`);
      continue;
    }

    const estMinParsed = parseNumber(data.minutos_estimados ?? "", { min: 1, integer: true });
    if (estMinParsed.error) {
      rowErrors.push(`Fila ${rowNumber} (minutos_estimados): ${estMinParsed.error}.`);
      continue;
    }

    const activeParsed = parseBool(data.activo ?? "", true);
    if (activeParsed.error) {
      rowErrors.push(`Fila ${rowNumber} (activo): ${activeParsed.error}.`);
      continue;
    }

    const aliases = (data.alias ?? "")
      .split(",")
      .map((a) => a.trim())
      .filter(Boolean);

    const existing = existingByName.get(norm);
    if (existing?.id) updateCount++;
    else createCount++;

    items.push({
      existingId: existing?.id,
      zone: {
        id: existing?.id,
        name,
        cost: costParsed.value,
        min_order_amount: minOrderParsed.value,
        free_shipping_threshold: freeShipParsed.value,
        estimated_minutes: estMinParsed.value,
        is_active: activeParsed.value,
        position: existing?.position ?? existingZones.length + createCount,
        aliases,
      },
    });
  }

  return {
    totalRows: rows.length,
    items,
    errors: rowErrors,
    newCategories: [],
    createCount,
    updateCount,
  };
}

export function parseProductRows(
  matrix: string[][],
  existingProducts: Product[],
  existingCategories: ProductCategory[]
): ParsedImportResult<ParsedProductImportItem> {
  const { rows, errors } = buildRowObjects(matrix, ["nombre", "precio"]);
  if (errors.length > 0) {
    return { totalRows: 0, items: [], errors, newCategories: [], createCount: 0, updateCount: 0 };
  }

  const existingProdByName = new Map<string, Product>();
  for (const p of existingProducts) {
    existingProdByName.set(normalizeTextMatch(p.name), p);
  }

  const existingCatNames = new Set(
    existingCategories.map((c) => normalizeTextMatch(c.name))
  );
  const missingCategoryMap = new Map<string, string>();
  const rowErrors: string[] = [];

  interface GroupAccumulator {
    productName: string;
    categoryName: string | null;
    description: string | null;
    productType: "physical" | "digital";
    isFeatured: boolean;
    isSplittable: boolean;
    isActive: boolean;
    downloadUrl: string;
    variants: ProductVariant[];
  }

  const grouped = new Map<string, GroupAccumulator>();

  for (const { rowNumber, data } of rows) {
    const name = data.nombre?.trim() ?? "";
    if (!name) {
      rowErrors.push(`Fila ${rowNumber}: "nombre" es obligatorio.`);
      continue;
    }

    const priceParsed = parseNumber(data.precio ?? "", { required: true, min: 0 });
    if (priceParsed.error || priceParsed.value === null) {
      rowErrors.push(`Fila ${rowNumber} (precio): ${priceParsed.error ?? "es obligatorio"}.`);
      continue;
    }

    const typeParsed = parseProductType(data.tipo ?? "");
    if (typeParsed.error) {
      rowErrors.push(`Fila ${rowNumber} (tipo): ${typeParsed.error}.`);
      continue;
    }

    const trackParsed = parseBool(data.controlar_stock ?? "", false);
    if (trackParsed.error) {
      rowErrors.push(`Fila ${rowNumber} (controlar_stock): ${trackParsed.error}.`);
      continue;
    }

    const stockParsed = parseNumber(data.stock ?? "", { min: 0, integer: true });
    if (stockParsed.error) {
      rowErrors.push(`Fila ${rowNumber} (stock): ${stockParsed.error}.`);
      continue;
    }

    const featuredParsed = parseBool(data.destacado ?? "", false);
    if (featuredParsed.error) {
      rowErrors.push(`Fila ${rowNumber} (destacado): ${featuredParsed.error}.`);
      continue;
    }

    const splittableParsed = parseBool(data.mitad_y_mitad ?? "", false);
    if (splittableParsed.error) {
      rowErrors.push(`Fila ${rowNumber} (mitad_y_mitad): ${splittableParsed.error}.`);
      continue;
    }

    const activeParsed = parseBool(data.activo ?? "", true);
    if (activeParsed.error) {
      rowErrors.push(`Fila ${rowNumber} (activo): ${activeParsed.error}.`);
      continue;
    }

    const catRaw = data.categoria?.trim() ?? "";
    if (catRaw) {
      const catNorm = normalizeTextMatch(catRaw);
      if (!existingCatNames.has(catNorm) && !missingCategoryMap.has(catNorm)) {
        missingCategoryMap.set(catNorm, catRaw);
      }
    }

    const variant: ProductVariant = {
      label: data.variante?.trim() || "Estándar",
      price: priceParsed.value,
      is_active: true,
      quantity: stockParsed.value ?? 0,
      low_stock_threshold: 5,
      track_inventory: trackParsed.value,
    };

    const key = normalizeTextMatch(name);
    const existingGroup = grouped.get(key);
    if (existingGroup) {
      existingGroup.variants.push(variant);
      if (!existingGroup.categoryName && catRaw) existingGroup.categoryName = catRaw;
      if (!existingGroup.description && data.descripcion) existingGroup.description = data.descripcion;
      if (!existingGroup.downloadUrl && data.url_descarga) existingGroup.downloadUrl = data.url_descarga;
    } else {
      grouped.set(key, {
        productName: name,
        categoryName: catRaw || null,
        description: data.descripcion || null,
        productType: typeParsed.value,
        isFeatured: featuredParsed.value,
        isSplittable: splittableParsed.value,
        isActive: activeParsed.value,
        downloadUrl: data.url_descarga ?? "",
        variants: [variant],
      });
    }
  }

  const items: ParsedProductImportItem[] = [];
  let createCount = 0;
  let updateCount = 0;

  for (const [normName, group] of grouped.entries()) {
    const existing = existingProdByName.get(normName);
    if (existing?.id) updateCount++;
    else createCount++;

    const product: Product = {
      id: existing?.id,
      slug: existing?.slug,
      name: group.productName,
      description: group.description,
      category_id: existing?.category_id ?? null,
      image_key: existing?.image_key ?? null,
      image_url: existing?.image_url ?? null,
      product_type: group.productType,
      digital_asset: {
        auto_deliver_on_paid: existing?.digital_asset?.auto_deliver_on_paid ?? true,
        download_url: group.downloadUrl,
        delivery_instructions: existing?.digital_asset?.delivery_instructions ?? "",
      },
      is_active: group.isActive,
      is_featured: group.isFeatured,
      is_splittable: group.isSplittable,
      tags: existing?.tags ?? [],
      promotion: existing?.promotion ?? {
        enabled: false,
        discount_type: "percentage",
        discount_value: 10,
        schedule_type: "permanent",
      },
      position: existing?.position ?? existingProducts.length + createCount,
      variants: group.variants,
      modifier_groups: existing?.modifier_groups ?? [],
    };

    items.push({
      existingId: existing?.id,
      categoryName: group.categoryName,
      product,
    });
  }

  return {
    totalRows: rows.length,
    items,
    errors: rowErrors,
    newCategories: Array.from(missingCategoryMap.values()),
    createCount,
    updateCount,
  };
}

export function normalizeCategoryLookupKey(raw: string): string {
  return normalizeTextMatch(raw);
}
