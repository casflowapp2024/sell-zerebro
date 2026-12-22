import type { CartModifier } from "@/store/cartStore";
import type { ModifierGroup } from "@/types/zerebro";

export function countSelectedInGroup(group: ModifierGroup, selected: CartModifier[]): number {
  const idsInGroup = new Set(group.modifiers.map((m) => m.id));
  return selected.filter((sm) => sm.modifier_id !== undefined && idsInGroup.has(sm.modifier_id)).length;
}

// A required group needs at least one pick even if min_select is left at 0 (the two
// are independent knobs in the domain: IsRequired and MinSelect are checked
// separately in ModifierGroups.ValidateSelection).
export function minRequiredForGroup(group: ModifierGroup): number {
  return Math.max(group.min_select, group.is_required ? 1 : 0);
}

export function isGroupSatisfied(group: ModifierGroup, selected: CartModifier[]): boolean {
  const count = countSelectedInGroup(group, selected);
  return count >= minRequiredForGroup(group) && count <= group.max_select;
}

/**
 * One message per unmet modifier-group rule, in group order, so the storefront can
 * show exactly why "Agregar al pedido" is disabled instead of a button that silently
 * fails (or, worse, submits a selection the server then rejects).
 */
export function unmetModifierGroupMessages(groups: ModifierGroup[], selected: CartModifier[]): string[] {
  const messages: string[] = [];
  for (const g of groups) {
    const count = countSelectedInGroup(g, selected);
    const minNeeded = minRequiredForGroup(g);
    if (count < minNeeded) {
      messages.push(
        minNeeded === 1
          ? `Elige una opción en "${g.name}".`
          : `Elige al menos ${minNeeded} opciones en "${g.name}".`
      );
    } else if (count > g.max_select) {
      messages.push(`Elige máximo ${g.max_select} opciones en "${g.name}".`);
    }
  }
  return messages;
}

export function modifierGroupHeaderLabel(group: ModifierGroup): string {
  if (group.is_required) return `${group.name} · Obligatorio`;
  if (group.max_select > 1) return `${group.name} · Elige hasta ${group.max_select}`;
  return `${group.name} · Opcional`;
}
