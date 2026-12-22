"use client";

import { Plus, Trash2 } from "lucide-react";
import type { BusinessHour, TimeRange } from "@/types/zerebro";

const WEEKDAY_ORDER = [
  "monday",
  "tuesday",
  "wednesday",
  "thursday",
  "friday",
  "saturday",
  "sunday",
] as const;

const WEEKDAY_LABELS: Record<string, string> = {
  monday: "Lunes",
  tuesday: "Martes",
  wednesday: "Miércoles",
  thursday: "Jueves",
  friday: "Viernes",
  saturday: "Sábado",
  sunday: "Domingo",
};

const MON_TO_FRI = new Set(["monday", "tuesday", "wednesday", "thursday", "friday"]);

interface Props {
  value: BusinessHour[];
  onChange: (hours: BusinessHour[]) => void;
}

// Mirrors the backend's BusinessHour.EffectiveRanges(): prefer `ranges`, fall back to
// the legacy open_time/close_time pair so a config saved before split shifts existed
// still renders one row instead of an empty day.
function effectiveRanges(h: BusinessHour): TimeRange[] {
  if (h.ranges && h.ranges.length > 0) return h.ranges;
  if (h.open_time || h.close_time) {
    return [{ open_time: h.open_time || "08:00", close_time: h.close_time || "20:00" }];
  }
  return [];
}

export function BusinessHoursEditor({ value, onChange }: Props) {
  // Guarantee all seven days exist, in canonical order, so the editor never shows a
  // missing day and the merchant can always see the full week at once.
  const hours: BusinessHour[] = WEEKDAY_ORDER.map((wd) => {
    const existing = value.find((h) => h.weekday === wd);
    return existing ?? { weekday: wd, is_open: false, open_time: "", close_time: "", ranges: [] };
  });

  function updateDay(weekday: string, patch: Partial<BusinessHour>) {
    onChange(hours.map((h) => (h.weekday === weekday ? { ...h, ...patch } : h)));
  }

  function applyTemplate(sourceWeekday: string, targetWeekdays: Set<string> | null) {
    const source = hours.find((h) => h.weekday === sourceWeekday);
    if (!source) return;
    const template = { is_open: source.is_open, ranges: effectiveRanges(source).map((r) => ({ ...r })) };
    onChange(
      hours.map((h) =>
        !targetWeekdays || targetWeekdays.has(h.weekday) ? { ...h, ...template } : h
      )
    );
  }

  return (
    <div className="space-y-3">
      <div className="space-y-2">
        {hours.map((h) => {
          const ranges = effectiveRanges(h);
          return (
            <div
              key={h.weekday}
              className="flex flex-wrap items-center gap-3 rounded-xl border border-[var(--border)] p-3"
            >
              <label className="flex w-28 shrink-0 items-center gap-2 text-sm font-medium cursor-pointer">
                <input
                  type="checkbox"
                  checked={h.is_open}
                  onChange={(e) => {
                    const isOpen = e.target.checked;
                    updateDay(h.weekday, {
                      is_open: isOpen,
                      ranges:
                        isOpen && ranges.length === 0
                          ? [{ open_time: "08:00", close_time: "20:00" }]
                          : ranges,
                    });
                  }}
                />
                {WEEKDAY_LABELS[h.weekday]}
              </label>

              {h.is_open ? (
                <div className="flex flex-1 flex-wrap items-center gap-2">
                  {ranges.map((r, idx) => (
                    <div
                      key={idx}
                      className="flex items-center gap-1.5 rounded-lg border border-[var(--border)] px-2 py-1"
                    >
                      <input
                        type="time"
                        value={r.open_time}
                        onChange={(e) => {
                          const next = [...ranges];
                          next[idx] = { ...next[idx], open_time: e.target.value };
                          updateDay(h.weekday, { ranges: next });
                        }}
                        className="text-xs"
                      />
                      <span className="text-xs text-[var(--muted-foreground)]">a</span>
                      <input
                        type="time"
                        value={r.close_time}
                        onChange={(e) => {
                          const next = [...ranges];
                          next[idx] = { ...next[idx], close_time: e.target.value };
                          updateDay(h.weekday, { ranges: next });
                        }}
                        className="text-xs"
                      />
                      {ranges.length > 1 && (
                        <button
                          type="button"
                          onClick={() =>
                            updateDay(h.weekday, { ranges: ranges.filter((_, i) => i !== idx) })
                          }
                          className="text-red-500 cursor-pointer"
                          aria-label="Eliminar franja"
                        >
                          <Trash2 className="h-3 w-3" />
                        </button>
                      )}
                    </div>
                  ))}
                  <button
                    type="button"
                    onClick={() =>
                      updateDay(h.weekday, {
                        ranges: [...ranges, { open_time: "18:00", close_time: "22:00" }],
                      })
                    }
                    className="inline-flex items-center gap-1 text-xs font-medium text-[var(--primary)] hover:underline cursor-pointer"
                  >
                    <Plus className="h-3 w-3" /> Agregar franja
                  </button>
                </div>
              ) : (
                <span className="text-xs text-[var(--muted-foreground)]">Cerrado todo el día</span>
              )}
            </div>
          );
        })}
      </div>

      <div className="flex flex-wrap gap-4 border-t border-[var(--border)] pt-3 text-xs">
        <button
          type="button"
          onClick={() => applyTemplate("monday", null)}
          className="font-medium text-[var(--primary)] hover:underline cursor-pointer"
        >
          Copiar el horario del lunes a todos los días
        </button>
        <button
          type="button"
          onClick={() => applyTemplate("monday", MON_TO_FRI)}
          className="font-medium text-[var(--primary)] hover:underline cursor-pointer"
        >
          Aplicar el horario del lunes de lunes a viernes
        </button>
      </div>
    </div>
  );
}
