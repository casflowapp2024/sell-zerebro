"use client";

import { ChevronDown, ChevronUp, Eye, EyeOff } from "lucide-react";
import { SECTION_LABELS_ES } from "@/components/storefront/sections/registry";
import { NON_HIDEABLE_SECTION_IDS, SECTION_ALLOWED_SIZES, SIZE_LABELS_ES } from "@/lib/storefront/layout";
import type { LayoutSectionSize, StorefrontLayout } from "@/types/zerebro";

interface Props {
  value: StorefrontLayout;
  onChange: (layout: StorefrontLayout) => void;
}

export function LayoutSectionsEditor({ value, onChange }: Props) {
  const sections = value.sections;

  function move(index: number, dir: -1 | 1) {
    const target = index + dir;
    if (target < 0 || target >= sections.length) return;
    const next = [...sections];
    [next[index], next[target]] = [next[target], next[index]];
    onChange({ sections: next });
  }

  function toggleVisible(index: number) {
    const s = sections[index];
    if (NON_HIDEABLE_SECTION_IDS.has(s.id)) return;
    const next = [...sections];
    next[index] = { ...s, visible: !s.visible };
    onChange({ sections: next });
  }

  function setSize(index: number, size: LayoutSectionSize) {
    const next = [...sections];
    next[index] = { ...sections[index], size };
    onChange({ sections: next });
  }

  return (
    <div className="space-y-2">
      {sections.map((s, i) => {
        const nonHideable = NON_HIDEABLE_SECTION_IDS.has(s.id);
        const allowedSizes = SECTION_ALLOWED_SIZES[s.id] ?? ["normal"];
        return (
          <div
            key={s.id}
            className={`rounded-xl border border-[var(--border)] p-3 space-y-2.5 transition ${
              s.visible ? "" : "opacity-55"
            }`}
          >
            <div className="flex items-center justify-between gap-2">
              <span className="text-sm font-medium">{SECTION_LABELS_ES[s.id]}</span>
              <div className="flex items-center gap-1">
                <button
                  type="button"
                  onClick={() => move(i, -1)}
                  disabled={i === 0}
                  aria-label="Mover arriba"
                  className="rounded-lg p-1.5 hover:bg-[var(--muted)] disabled:opacity-30 disabled:cursor-not-allowed cursor-pointer"
                >
                  <ChevronUp className="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  onClick={() => move(i, 1)}
                  disabled={i === sections.length - 1}
                  aria-label="Mover abajo"
                  className="rounded-lg p-1.5 hover:bg-[var(--muted)] disabled:opacity-30 disabled:cursor-not-allowed cursor-pointer"
                >
                  <ChevronDown className="h-3.5 w-3.5" />
                </button>
                <button
                  type="button"
                  onClick={() => toggleVisible(i)}
                  disabled={nonHideable}
                  aria-label={s.visible ? "Ocultar sección" : "Mostrar sección"}
                  title={nonHideable ? "El catálogo siempre está visible" : undefined}
                  className="rounded-lg p-1.5 hover:bg-[var(--muted)] disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer"
                >
                  {s.visible ? <Eye className="h-3.5 w-3.5" /> : <EyeOff className="h-3.5 w-3.5" />}
                </button>
              </div>
            </div>

            {allowedSizes.length > 1 && (
              <div className="flex items-center gap-1.5">
                {allowedSizes.map((size) => (
                  <button
                    key={size}
                    type="button"
                    onClick={() => setSize(i, size)}
                    className={`rounded-full px-2.5 py-1 text-[11px] font-medium border cursor-pointer ${
                      s.size === size
                        ? "border-[var(--primary)] bg-emerald-50 text-[var(--primary)]"
                        : "border-[var(--border)]"
                    }`}
                  >
                    {SIZE_LABELS_ES[size]}
                  </button>
                ))}
              </div>
            )}

            {nonHideable && (
              <p className="text-[11px] text-[var(--muted-foreground)]">
                El catálogo siempre está visible
              </p>
            )}
          </div>
        );
      })}
    </div>
  );
}
