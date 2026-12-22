"use client";

import { ChevronDown, ChevronUp, Copy, Trash2 } from "lucide-react";
import { NumericInput } from "@/components/ui/NumericInput";
import type { ModifierGroup, Product } from "@/types/zerebro";

interface Props {
  groups: ModifierGroup[];
  onChange: (groups: ModifierGroup[]) => void;
  /** Other products already saved in the catalog, so a group like "Salsas" that
   * repeats across the menu can be copied instead of rebuilt by hand every time. */
  otherProducts: Product[];
}

function emptyGroup(): ModifierGroup {
  return { name: "", min_select: 0, max_select: 1, is_required: false, modifiers: [] };
}

function cloneGroup(g: ModifierGroup): ModifierGroup {
  return {
    ...g,
    id: undefined,
    modifiers: g.modifiers.map((m) => ({ ...m, id: undefined })),
  };
}

/** Mirrors ModifierGroups.Validate() in the Go domain, so an invalid group is caught
 * here instead of round-tripping to the server first. */
export function validateModifierGroups(groups: ModifierGroup[]): string | null {
  for (const g of groups) {
    const label = g.name.trim() || "sin nombre";
    if (!g.name.trim()) return "Cada grupo de adiciones necesita un nombre.";
    if (g.max_select < 1) return `El grupo "${label}" necesita un máximo de al menos 1.`;
    if (g.min_select < 0 || g.min_select > g.max_select) {
      return `El grupo "${label}" tiene un mínimo inválido: no puede ser mayor que el máximo.`;
    }
    for (const m of g.modifiers) {
      if (!m.name.trim()) return `Cada adición del grupo "${label}" necesita un nombre.`;
    }
  }
  return null;
}

export function ModifierGroupsEditor({ groups, onChange, otherProducts }: Props) {
  function updateGroup(idx: number, patch: Partial<ModifierGroup>) {
    const next = [...groups];
    next[idx] = { ...next[idx], ...patch };
    onChange(next);
  }

  function moveGroup(idx: number, dir: -1 | 1) {
    const target = idx + dir;
    if (target < 0 || target >= groups.length) return;
    const next = [...groups];
    [next[idx], next[target]] = [next[target], next[idx]];
    onChange(next);
  }

  function copyGroupsFromProduct(product: Product) {
    onChange([...groups, ...product.modifier_groups.map(cloneGroup)]);
  }

  function addModifier(groupIdx: number) {
    const next = [...groups];
    next[groupIdx] = {
      ...next[groupIdx],
      modifiers: [...next[groupIdx].modifiers, { name: "", price_delta: 0, is_active: true }],
    };
    onChange(next);
  }

  function updateModifier(
    groupIdx: number,
    modIdx: number,
    patch: Partial<ModifierGroup["modifiers"][number]>
  ) {
    const next = [...groups];
    const mods = [...next[groupIdx].modifiers];
    mods[modIdx] = { ...mods[modIdx], ...patch };
    next[groupIdx] = { ...next[groupIdx], modifiers: mods };
    onChange(next);
  }

  function removeModifier(groupIdx: number, modIdx: number) {
    const next = [...groups];
    next[groupIdx] = {
      ...next[groupIdx],
      modifiers: next[groupIdx].modifiers.filter((_, i) => i !== modIdx),
    };
    onChange(next);
  }

  const copyCandidates = otherProducts.filter((p) => p.modifier_groups.length > 0);

  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between gap-2 flex-wrap">
        <span className="text-xs font-semibold uppercase tracking-wide">Grupos de adiciones</span>
        <div className="flex items-center gap-3">
          {copyCandidates.length > 0 && (
            <select
              value=""
              onChange={(e) => {
                const product = copyCandidates.find((p) => String(p.id) === e.target.value);
                if (product) copyGroupsFromProduct(product);
                e.target.value = "";
              }}
              className="rounded-lg border border-[var(--border)] px-2 py-1 text-[11px]"
            >
              <option value="" disabled>
                Copiar grupos de otro producto...
              </option>
              {copyCandidates.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </select>
          )}
          <button
            type="button"
            onClick={() => onChange([...groups, emptyGroup()])}
            className="text-xs text-[var(--primary)] font-medium hover:underline cursor-pointer"
          >
            + Agregar grupo
          </button>
        </div>
      </div>

      {groups.map((g, gi) => (
        <div key={gi} className="space-y-2.5 rounded-xl border border-[var(--border)] p-3">
          <div className="flex items-center gap-1.5">
            <input
              placeholder="Ej: Salsas, Términos de cocción, Adiciones"
              value={g.name}
              onChange={(e) => updateGroup(gi, { name: e.target.value })}
              className="flex-1 rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-xs"
            />
            <button
              type="button"
              onClick={() => moveGroup(gi, -1)}
              disabled={gi === 0}
              aria-label="Mover arriba"
              className="p-1 rounded hover:bg-[var(--muted)] disabled:opacity-30 disabled:cursor-not-allowed cursor-pointer"
            >
              <ChevronUp className="h-3.5 w-3.5" />
            </button>
            <button
              type="button"
              onClick={() => moveGroup(gi, 1)}
              disabled={gi === groups.length - 1}
              aria-label="Mover abajo"
              className="p-1 rounded hover:bg-[var(--muted)] disabled:opacity-30 disabled:cursor-not-allowed cursor-pointer"
            >
              <ChevronDown className="h-3.5 w-3.5" />
            </button>
            <button
              type="button"
              onClick={() => onChange([...groups.slice(0, gi + 1), cloneGroup(g), ...groups.slice(gi + 1)])}
              aria-label="Duplicar grupo"
              title="Duplicar grupo"
              className="p-1 rounded hover:bg-[var(--muted)] cursor-pointer"
            >
              <Copy className="h-3.5 w-3.5" />
            </button>
            <button
              type="button"
              onClick={() => onChange(groups.filter((_, i) => i !== gi))}
              aria-label="Eliminar grupo"
              className="p-1 rounded text-red-500 hover:bg-red-50 cursor-pointer"
            >
              <Trash2 className="h-3.5 w-3.5" />
            </button>
          </div>

          <div className="flex items-center gap-4 text-[11px]">
            <label className="flex items-center gap-1.5 cursor-pointer">
              <input
                type="checkbox"
                checked={g.is_required}
                onChange={(e) => updateGroup(gi, { is_required: e.target.checked })}
              />
              Obligatorio
            </label>
            <label className="flex items-center gap-1.5">
              Mínimo
              <NumericInput
                min={0}
                value={g.min_select}
                onChange={(min_select) => updateGroup(gi, { min_select })}
                className="w-14 rounded-lg border border-[var(--border)] px-2 py-1"
              />
            </label>
            <label className="flex items-center gap-1.5">
              Máximo
              <NumericInput
                min={1}
                value={g.max_select}
                onChange={(max_select) => updateGroup(gi, { max_select })}
                className="w-14 rounded-lg border border-[var(--border)] px-2 py-1"
              />
            </label>
          </div>

          <div className="space-y-1.5">
            {g.modifiers.map((m, mi) => (
              <div key={mi} className="grid grid-cols-12 gap-2 items-center">
                <input
                  placeholder="Nombre (ej: Queso extra)"
                  value={m.name}
                  onChange={(e) => updateModifier(gi, mi, { name: e.target.value })}
                  className="col-span-7 rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-xs"
                />
                <NumericInput
                  value={m.price_delta}
                  onChange={(price_delta) => updateModifier(gi, mi, { price_delta })}
                  placeholder="+ $0"
                  className="col-span-4 rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-xs"
                />
                <button
                  type="button"
                  onClick={() => removeModifier(gi, mi)}
                  aria-label="Eliminar adición"
                  className="col-span-1 flex justify-center text-red-500 cursor-pointer"
                >
                  <Trash2 className="h-3.5 w-3.5" />
                </button>
              </div>
            ))}
            <button
              type="button"
              onClick={() => addModifier(gi)}
              className="text-[11px] text-[var(--primary)] font-medium hover:underline cursor-pointer"
            >
              + Agregar adición
            </button>
          </div>
        </div>
      ))}
    </div>
  );
}
