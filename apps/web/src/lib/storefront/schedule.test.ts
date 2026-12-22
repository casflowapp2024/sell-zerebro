import { describe, expect, it } from "vitest";
import { buildScheduleDays } from "./schedule";
import type { BusinessHour } from "@/types/zerebro";

const TZ = "America/Bogota"; // fixed UTC-5, no DST, keeps instants predictable

describe("buildScheduleDays", () => {
  it("generates 30-minute slots within a single-shift day as UTC instants", () => {
    const now = new Date("2026-12-07T12:00:00Z"); // Monday 07:00 Bogotá
    const hours: BusinessHour[] = [
      { weekday: "monday", is_open: true, open_time: "08:00", close_time: "09:00" },
    ];

    const days = buildScheduleDays(hours, TZ, now);
    expect(days).toHaveLength(1);
    expect(days[0].label).toBe("Hoy");
    expect(days[0].slots.map((s) => s.at.toISOString())).toEqual([
      "2026-12-07T13:00:00.000Z", // 08:00 Bogotá
      "2026-12-07T13:30:00.000Z", // 08:30 Bogotá
      "2026-12-07T14:00:00.000Z", // 09:00 Bogotá (inclusive of the closing boundary)
    ]);
    expect(days[0].slots.map((s) => s.label)).toEqual(["8:00 a. m.", "8:30 a. m.", "9:00 a. m."]);
  });

  it("excludes slots that fall before the minimum lead time", () => {
    const now = new Date("2026-12-07T12:45:00Z"); // Monday 07:45 Bogotá; earliest = 08:15
    const hours: BusinessHour[] = [
      { weekday: "monday", is_open: true, open_time: "08:00", close_time: "09:00" },
    ];

    const days = buildScheduleDays(hours, TZ, now);
    expect(days[0].slots.map((s) => s.at.toISOString())).toEqual([
      "2026-12-07T13:30:00.000Z", // 08:30, the first slot past the 30-minute lead time
      "2026-12-07T14:00:00.000Z",
    ]);
  });

  it("omits a day that is marked closed entirely", () => {
    const now = new Date("2026-12-07T12:00:00Z"); // Monday
    const hours: BusinessHour[] = [{ weekday: "monday", is_open: false, open_time: "", close_time: "" }];

    expect(buildScheduleDays(hours, TZ, now)).toHaveLength(0);
  });

  it("rolls an overnight range's late slots into the next calendar day", () => {
    const now = new Date("2026-12-07T12:00:00Z"); // Monday 07:00 Bogotá
    const hours: BusinessHour[] = [
      { weekday: "monday", is_open: true, open_time: "22:00", close_time: "02:00" },
    ];

    const days = buildScheduleDays(hours, TZ, now);
    const isos = days[0].slots.map((s) => s.at.toISOString());
    expect(isos[0]).toBe("2026-12-08T03:00:00.000Z"); // 22:00 Monday Bogotá
    expect(isos.at(-1)).toBe("2026-12-08T07:00:00.000Z"); // 02:00 Tuesday Bogotá
    // Every slot still lands on the Monday entry's schedule, just past midnight.
    expect(isos).toContain("2026-12-08T05:00:00.000Z"); // 00:00 Tuesday Bogotá
  });

  it("labels the second day 'Mañana'", () => {
    const now = new Date("2026-12-07T12:00:00Z"); // Monday
    const hours: BusinessHour[] = [
      { weekday: "monday", is_open: true, open_time: "08:00", close_time: "09:00" },
      { weekday: "tuesday", is_open: true, open_time: "08:00", close_time: "09:00" },
    ];

    const days = buildScheduleDays(hours, TZ, now);
    expect(days.map((d) => d.label)).toEqual(["Hoy", "Mañana"]);
  });
});
