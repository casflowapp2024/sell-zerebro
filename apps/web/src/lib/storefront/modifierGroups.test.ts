import { describe, expect, it } from "vitest";
import type { CartModifier } from "@/store/cartStore";
import type { ModifierGroup } from "@/types/zerebro";
import {
  countSelectedInGroup,
  isGroupSatisfied,
  minRequiredForGroup,
  modifierGroupHeaderLabel,
  unmetModifierGroupMessages,
} from "./modifierGroups";

function group(overrides: Partial<ModifierGroup> = {}): ModifierGroup {
  return {
    id: 1,
    name: "Salsas",
    min_select: 0,
    max_select: 1,
    is_required: false,
    modifiers: [
      { id: 10, name: "BBQ", price_delta: 0, is_active: true },
      { id: 11, name: "Picante", price_delta: 0, is_active: true },
    ],
    ...overrides,
  };
}

function selection(modifierId: number): CartModifier {
  return { modifier_id: modifierId, group_name: "Salsas", name: "x", price_delta: 0 };
}

describe("countSelectedInGroup", () => {
  it("counts only selections whose modifier_id belongs to this group", () => {
    const g = group();
    const otherGroupSelection: CartModifier = { modifier_id: 999, name: "y", price_delta: 0 };
    expect(countSelectedInGroup(g, [selection(10), otherGroupSelection])).toBe(1);
  });

  it("does not miscount a same-named modifier from a different group (matches by id, not name)", () => {
    const g = group({ id: 1, modifiers: [{ id: 10, name: "Extra", price_delta: 0, is_active: true }] });
    const otherGroupExtra: CartModifier = { modifier_id: 20, name: "Extra", price_delta: 0 };
    expect(countSelectedInGroup(g, [otherGroupExtra])).toBe(0);
  });
});

describe("minRequiredForGroup", () => {
  it("is 0 when not required and min_select is 0", () => {
    expect(minRequiredForGroup(group({ is_required: false, min_select: 0 }))).toBe(0);
  });

  it("is at least 1 when required even if min_select is 0", () => {
    expect(minRequiredForGroup(group({ is_required: true, min_select: 0 }))).toBe(1);
  });

  it("respects a min_select higher than the required floor", () => {
    expect(minRequiredForGroup(group({ is_required: true, min_select: 3 }))).toBe(3);
  });
});

describe("isGroupSatisfied", () => {
  it("is unsatisfied when a required group has no selection", () => {
    const g = group({ is_required: true });
    expect(isGroupSatisfied(g, [])).toBe(false);
  });

  it("is satisfied once the minimum is met", () => {
    const g = group({ is_required: true, max_select: 1 });
    expect(isGroupSatisfied(g, [selection(10)])).toBe(true);
  });

  it("is unsatisfied when selections exceed max_select", () => {
    const g = group({ max_select: 1 });
    expect(isGroupSatisfied(g, [selection(10), selection(11)])).toBe(false);
  });
});

describe("unmetModifierGroupMessages", () => {
  it("reports a required group with nothing selected", () => {
    const groups = [group({ name: "Término", is_required: true })];
    expect(unmetModifierGroupMessages(groups, [])).toEqual([`Elige una opción en "Término".`]);
  });

  it("reports nothing when every group is satisfied", () => {
    const groups = [group({ is_required: true })];
    expect(unmetModifierGroupMessages(groups, [selection(10)])).toEqual([]);
  });

  it("reports a group that needs more than one selection", () => {
    const groups = [group({ name: "Toppings", is_required: true, min_select: 2, max_select: 3 })];
    expect(unmetModifierGroupMessages(groups, [selection(10)])).toEqual([
      `Elige al menos 2 opciones en "Toppings".`,
    ]);
  });
});

describe("modifierGroupHeaderLabel", () => {
  it("labels a required group", () => {
    expect(modifierGroupHeaderLabel(group({ name: "Término", is_required: true }))).toBe("Término · Obligatorio");
  });

  it("labels an optional multi-select group with its cap", () => {
    expect(modifierGroupHeaderLabel(group({ name: "Salsas", is_required: false, max_select: 2 }))).toBe(
      "Salsas · Elige hasta 2"
    );
  });

  it("labels an optional single-select group", () => {
    expect(modifierGroupHeaderLabel(group({ name: "Salsas", is_required: false, max_select: 1 }))).toBe(
      "Salsas · Opcional"
    );
  });
});
