import type { BusinessHour, TimeRange } from "@/types/zerebro";

export const WEEKDAY_ORDER = [
  "monday",
  "tuesday",
  "wednesday",
  "thursday",
  "friday",
  "saturday",
  "sunday",
] as const;

export const WEEKDAY_LABELS_ES: Record<string, string> = {
  monday: "Lunes",
  tuesday: "Martes",
  wednesday: "Miércoles",
  thursday: "Jueves",
  friday: "Viernes",
  saturday: "Sábado",
  sunday: "Domingo",
};

// Mirrors BusinessHour.EffectiveRanges() in the Go domain: prefer `ranges`, fall back
// to the legacy open_time/close_time pair.
export function effectiveRanges(h: BusinessHour): TimeRange[] {
  if (h.ranges && h.ranges.length > 0) return h.ranges;
  if (h.open_time || h.close_time) {
    return [{ open_time: h.open_time, close_time: h.close_time }];
  }
  return [];
}

/**
 * Formats an ISO instant as a short Spanish date and time in the given timezone, e.g.
 * "mié, 9 de dic, 2:00 p. m." Used for a scheduled order's requested time in the
 * dashboard, where the merchant needs the full date, not just today's hours.
 */
export function formatScheduledDateTimeEs(iso: string, timezone: string): string {
  return new Intl.DateTimeFormat("es-CO", {
    timeZone: timezone,
    weekday: "short",
    day: "numeric",
    month: "short",
    hour: "numeric",
    minute: "2-digit",
    hour12: true,
  }).format(new Date(iso));
}

/** Formats a 24h "HH:MM" string as Spanish 12h time, e.g. "20:00" -> "8:00 p. m." */
export function formatHHMMes(hhmm: string): string {
  const [h, m] = hhmm.split(":").map(Number);
  if (Number.isNaN(h) || Number.isNaN(m)) return hhmm;
  const d = new Date(Date.UTC(2000, 0, 1, h, m));
  return new Intl.DateTimeFormat("es-CO", {
    timeZone: "UTC",
    hour: "numeric",
    minute: "2-digit",
    hour12: true,
  }).format(d);
}

export function findTodayWeekday(timezone: string, now: Date = new Date()): string {
  const idx = new Intl.DateTimeFormat("en-US", { timeZone: timezone, weekday: "long" })
    .format(now)
    .toLowerCase();
  return idx;
}

/**
 * Today's closing time, formatted in Spanish, for the simple single-shift case only.
 * Returns null for a day with a split shift (which range is "the" closing time is
 * ambiguous for a short header label) or a day with no configured hours, so the
 * caller can fall back to a generic "Abierto ahora" instead of guessing.
 */
export function todaysClosingLabel(
  hours: BusinessHour[],
  timezone: string,
  now: Date = new Date()
): string | null {
  const weekday = findTodayWeekday(timezone, now);
  const today = hours.find((h) => h.weekday === weekday);
  if (!today) return null;
  const ranges = effectiveRanges(today);
  if (ranges.length !== 1) return null;
  return formatHHMMes(ranges[0].close_time);
}

/**
 * Describes when the store reopens in plain Spanish, relative to the store's own
 * timezone ("hoy a las 8:00 a. m.", "mañana a las 8:00 a. m.", "el sábado a las 8:00 a.
 * m."). Returns null when there is nothing to describe (store already open, or no
 * configured day is ever open).
 */
export function describeNextOpening(
  nextOpeningAtISO: string | null | undefined,
  timezone: string,
  now: Date = new Date()
): string | null {
  if (!nextOpeningAtISO) return null;
  const next = new Date(nextOpeningAtISO);
  if (Number.isNaN(next.getTime())) return null;

  const dayKeyFormatter = new Intl.DateTimeFormat("en-CA", { timeZone: timezone });
  const todayKey = dayKeyFormatter.format(now);
  const nextKey = dayKeyFormatter.format(next);
  const tomorrow = new Date(now.getTime() + 24 * 60 * 60 * 1000);
  const tomorrowKey = dayKeyFormatter.format(tomorrow);

  const timeLabel = new Intl.DateTimeFormat("es-CO", {
    timeZone: timezone,
    hour: "numeric",
    minute: "2-digit",
    hour12: true,
  }).format(next);

  if (nextKey === todayKey) return `hoy a las ${timeLabel}`;
  if (nextKey === tomorrowKey) return `mañana a las ${timeLabel}`;

  const weekday = new Intl.DateTimeFormat("es-CO", { timeZone: timezone, weekday: "long" }).format(
    next
  );
  return `el ${weekday} a las ${timeLabel}`;
}
