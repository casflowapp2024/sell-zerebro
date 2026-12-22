import { ChevronDown, Clock } from "lucide-react";
import {
  effectiveRanges,
  formatHHMMes,
  WEEKDAY_LABELS_ES,
  WEEKDAY_ORDER,
} from "@/lib/storefront/hours";
import type { SectionProps } from "./types";

export function HoursSection({
  store,
  displayFontFamily,
  openStatusLabel,
  hoursOpen,
  setHoursOpen,
  todayWeekday,
}: SectionProps) {
  const { config } = store;

  return (
    <section id="horarios-tienda" className="scroll-mt-20">
      <button
        type="button"
        onClick={() => setHoursOpen((v) => !v)}
        className="flex w-full items-center justify-between gap-2 rounded-2xl p-4 text-left cursor-pointer"
        style={{ backgroundColor: "var(--store-surface)" }}
      >
        <span className="flex items-center gap-2">
          <Clock className="h-4 w-4" style={{ color: "var(--store-accent)" }} />
          <span className="text-sm font-bold" style={{ fontFamily: displayFontFamily }}>
            Horarios de atención
          </span>
        </span>
        <span className="flex items-center gap-2 text-xs opacity-75">
          {openStatusLabel}
          <ChevronDown className={`h-4 w-4 transition-transform ${hoursOpen ? "rotate-180" : ""}`} />
        </span>
      </button>

      {hoursOpen && (
        <div
          className="mt-2 divide-y divide-black/10 rounded-2xl p-4"
          style={{ backgroundColor: "var(--store-surface)" }}
        >
          {WEEKDAY_ORDER.map((wd) => {
            const hour = config.business_hours.find((h) => h.weekday === wd);
            const isToday = wd === todayWeekday;
            const ranges = hour ? effectiveRanges(hour) : [];
            const isOpenDay = hour?.is_open && ranges.length > 0;
            return (
              <div
                key={wd}
                className={`flex items-center justify-between gap-3 py-2 text-sm ${
                  isToday ? "font-bold" : !isOpenDay ? "opacity-50" : ""
                }`}
              >
                <span>
                  {WEEKDAY_LABELS_ES[wd]}
                  {isToday && (
                    <span
                      className="ml-2 rounded-full px-2 py-0.5 text-[10px] font-semibold text-white"
                      style={{ backgroundColor: "var(--store-accent)" }}
                    >
                      Hoy
                    </span>
                  )}
                </span>
                <span className="text-right">
                  {isOpenDay
                    ? ranges.map((r) => `${formatHHMMes(r.open_time)} – ${formatHHMMes(r.close_time)}`).join(" y ")
                    : "Cerrado"}
                </span>
              </div>
            );
          })}
        </div>
      )}
    </section>
  );
}
