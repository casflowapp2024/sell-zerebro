import type { BusinessHour } from "@/types/zerebro";
import { effectiveRanges, formatHHMMes, WEEKDAY_LABELS_ES } from "./hours";

// Must stay in sync with enums.MinScheduleLeadMinutes in apps/api: the minimum notice
// a scheduled order must give before its requested time. Generating a slot the server
// would reject just wastes the customer's tap, so the two constants should match.
const MIN_LEAD_MINUTES = 30;
const SLOT_STEP_MINUTES = 30;
const DAYS_AHEAD = 7;

export interface ScheduleSlot {
  /** The scheduled moment, ready to send as scheduled_for (ISO 8601). */
  at: Date;
  label: string;
}

export interface ScheduleDay {
  /** Calendar date (noon UTC on that civil day) used only as a stable key/label source. */
  date: Date;
  weekday: string;
  label: string;
  slots: ScheduleSlot[];
}

/**
 * Converts a civil date and time expressed in `timezone` into the correct UTC instant,
 * without a timezone database library. Safe for Colombia's single fixed offset
 * (America/Bogota has no DST); for a zone with DST this picks the offset in effect at
 * the naive instant, which can be off by an hour exactly at a transition edge.
 */
function zonedTimeToUtc(
  year: number,
  month: number,
  day: number,
  hour: number,
  minute: number,
  timezone: string
): Date {
  const asUTC = Date.UTC(year, month - 1, day, hour, minute);
  const probe = new Date(asUTC);
  const tzLocal = new Date(probe.toLocaleString("en-US", { timeZone: timezone }));
  const utcLocal = new Date(probe.toLocaleString("en-US", { timeZone: "UTC" }));
  const offsetMs = tzLocal.getTime() - utcLocal.getTime();
  return new Date(asUTC - offsetMs);
}

function civilPartsInZone(date: Date, timezone: string): { year: number; month: number; day: number } {
  const parts = new Intl.DateTimeFormat("en-CA", {
    timeZone: timezone,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).formatToParts(date);
  const get = (type: string) => Number(parts.find((p) => p.type === type)?.value ?? 0);
  return { year: get("year"), month: get("month"), day: get("day") };
}

function weekdayInZone(date: Date, timezone: string): string {
  return new Intl.DateTimeFormat("en-US", { timeZone: timezone, weekday: "long" })
    .format(date)
    .toLowerCase();
}

function dayLabel(dayOffset: number, date: Date, timezone: string): string {
  if (dayOffset === 0) return "Hoy";
  if (dayOffset === 1) return "Mañana";
  const weekday = WEEKDAY_LABELS_ES[weekdayInZone(date, timezone)] ?? "";
  const dayNumber = new Intl.DateTimeFormat("es-CO", { timeZone: timezone, day: "numeric" }).format(
    date
  );
  return `${weekday} ${dayNumber}`;
}

/**
 * Builds the pickable schedule, one entry per open day within the next week, each with
 * its 30-minute slots. A day with no open hours (or whose every slot has already
 * passed the minimum lead time) is omitted entirely, so the customer never sees an
 * empty day to tap into.
 */
export function buildScheduleDays(
  businessHours: BusinessHour[],
  timezone: string,
  now: Date = new Date()
): ScheduleDay[] {
  const earliest = new Date(now.getTime() + MIN_LEAD_MINUTES * 60 * 1000);
  const days: ScheduleDay[] = [];

  // offset < DAYS_AHEAD (not <=): DAYS_AHEAD=7 must mean exactly one week, today
  // included, so each weekday appears at most once. An inclusive bound here would
  // show "today" again a week later under the same weekday.
  for (let offset = 0; offset < DAYS_AHEAD; offset++) {
    const probeDate = new Date(now.getTime() + offset * 24 * 60 * 60 * 1000);
    const weekday = weekdayInZone(probeDate, timezone);
    const hour = businessHours.find((h) => h.weekday === weekday);
    if (!hour || !hour.is_open) continue;

    const { year, month, day } = civilPartsInZone(probeDate, timezone);
    const slots: ScheduleSlot[] = [];

    for (const r of effectiveRanges(hour)) {
      const [openH, openM] = r.open_time.split(":").map(Number);
      const [closeH, closeM] = r.close_time.split(":").map(Number);
      if ([openH, openM, closeH, closeM].some(Number.isNaN)) continue;

      const startMinute = openH * 60 + openM;
      let endMinute = closeH * 60 + closeM;
      if (endMinute <= startMinute) endMinute += 24 * 60; // overnight range

      for (let m = startMinute; m <= endMinute; m += SLOT_STEP_MINUTES) {
        const slotDay = day + Math.floor(m / (24 * 60));
        const slotMinuteOfDay = m % (24 * 60);
        const at = zonedTimeToUtc(
          year,
          month,
          slotDay,
          Math.floor(slotMinuteOfDay / 60),
          slotMinuteOfDay % 60,
          timezone
        );
        if (at < earliest) continue;
        slots.push({ at, label: formatHHMMes(minutesToHHMM(slotMinuteOfDay)) });
      }
    }

    if (slots.length === 0) continue;
    days.push({
      date: probeDate,
      weekday,
      label: dayLabel(offset, probeDate, timezone),
      slots,
    });
  }

  return days;
}

function minutesToHHMM(totalMinutes: number): string {
  const h = Math.floor(totalMinutes / 60) % 24;
  const m = totalMinutes % 60;
  return `${String(h).padStart(2, "0")}:${String(m).padStart(2, "0")}`;
}
