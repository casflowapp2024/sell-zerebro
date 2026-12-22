import { describe, expect, it } from "vitest";
import type { ModifierGroup } from "@/types/zerebro";
import { validateModifierGroups } from "./ModifierGroupsEditor";

function group(overrides: Partial<ModifierGroup> = {}): ModifierGroup {
  return {
    name: "Salsas",
    min_select: 0,
    max_select: 1,
    is_required: false,
    modifiers: [],
    ...overrides,
  };
}

describe("validateModifierGroups", () => {
  it("accepts a well-formed set of groups", () => {
    const groups = [
      group({ modifiers: [{ name: "BBQ", price_delta: 0, is_active: true }] }),
    ];
    expect(validateModifierGroups(groups)).toBeNull();
  });

  it("rejects a group with an empty name", () => {
    expect(validateModifierGroups([group({ name: "" })])).toMatch(/nombre/);
  });

  it("rejects a max_select below 1", () => {
    expect(validateModifierGroups([group({ max_select: 0 })])).toMatch(/máximo/);
  });

  it("rejects a min_select greater than max_select", () => {
    expect(validateModifierGroups([group({ min_select: 3, max_select: 2 })])).toMatch(/mínimo/);
  });

  it("rejects a negative min_select", () => {
    expect(validateModifierGroups([group({ min_select: -1, max_select: 2 })])).toMatch(/mínimo/);
  });

  it("rejects a modifier with an empty name", () => {
    const groups = [group({ modifiers: [{ name: "", price_delta: 0, is_active: true }] })];
    expect(validateModifierGroups(groups)).toMatch(/adición/);
  });

  it("returns null for an empty list of groups", () => {
    expect(validateModifierGroups([])).toBeNull();
  });
});
