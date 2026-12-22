import { describe, expect, it } from "vitest";
import {
  describeNextOpening,
  formatHHMMes,
  formatScheduledDateTimeEs,
  findTodayWeekday,
  todaysClosingLabel,
} from "./hours";
import type { BusinessHour } from "@/types/zerebro";

describe("formatHHMMes", () => {
  it("formats an evening time in Spanish 12-hour format", () => {
    expect(formatHHMMes("20:00")).toBe("8:00 p. m.");
  });

  it("formats a morning time in Spanish 12-hour format", () => {
    expect(formatHHMMes("08:00")).toBe("8:00 a. m.");
  });
});

describe("formatScheduledDateTimeEs", () => {
  it("formats an ISO instant as a short Spanish date and time", () => {
    expect(formatScheduledDateTimeEs("2026-12-09T19:00:00Z", "America/Bogota")).toBe(
      "mié, 9 de dic, 2:00 p. m."
    );
  });
});

describe("findTodayWeekday", () => {
  it("resolves the weekday key in the store's timezone", () => {
    // 2026-12-12 13:00 UTC is Saturday in America/Bogota (UTC-5, no DST).
    const now = new Date("2026-12-12T13:00:00Z");
    expect(findTodayWeekday("America/Bogota", now)).toBe("saturday");
  });
});

describe("describeNextOpening", () => {
  const tz = "America/Bogota";

  it("returns null when there is nothing to describe", () => {
    expect(describeNextOpening(null, tz)).toBeNull();
    expect(describeNextOpening(undefined, tz)).toBeNull();
  });

  it("says 'hoy' when reopening later the same local day", () => {
    const now = new Date("2026-12-12T13:00:00Z"); // Saturday 08:00 Bogotá
    const next = new Date("2026-12-12T23:00:00Z"); // Saturday 18:00 Bogotá
    expect(describeNextOpening(next.toISOString(), tz, now)).toBe("hoy a las 6:00 p. m.");
  });

  it("says 'mañana' when reopening the following local day", () => {
    const now = new Date("2026-12-12T13:00:00Z"); // Saturday 08:00 Bogotá
    const next = new Date("2026-12-13T13:00:00Z"); // Sunday 08:00 Bogotá
    expect(describeNextOpening(next.toISOString(), tz, now)).toBe("mañana a las 8:00 a. m.");
  });

  it("names the weekday when reopening further out", () => {
    const now = new Date("2026-12-07T13:00:00Z"); // Monday 08:00 Bogotá
    const next = new Date("2026-12-09T13:00:00Z"); // Wednesday 08:00 Bogotá
    expect(describeNextOpening(next.toISOString(), tz, now)).toBe("el miércoles a las 8:00 a. m.");
  });
});

describe("todaysClosingLabel", () => {
  const tz = "America/Bogota";
  const now = new Date("2026-12-12T13:00:00Z"); // Saturday 08:00 Bogotá

  it("returns the closing time for a simple single-shift day", () => {
    const hours: BusinessHour[] = [
      { weekday: "saturday", is_open: true, open_time: "08:00", close_time: "20:00" },
    ];
    expect(todaysClosingLabel(hours, tz, now)).toBe("8:00 p. m.");
  });

  it("returns null for a split-shift day rather than guessing which range closes", () => {
    const hours: BusinessHour[] = [
      {
        weekday: "saturday",
        is_open: true,
        open_time: "",
        close_time: "",
        ranges: [
          { open_time: "08:00", close_time: "14:00" },
          { open_time: "18:00", close_time: "22:00" },
        ],
      },
    ];
    expect(todaysClosingLabel(hours, tz, now)).toBeNull();
  });

  it("returns null when today has no configured hours at all", () => {
    expect(todaysClosingLabel([], tz, now)).toBeNull();
  });
});
