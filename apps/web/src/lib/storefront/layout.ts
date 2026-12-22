import type { LayoutSectionId, LayoutSectionSize } from "@/types/zerebro";

// Mirrors apps/api/internal/enums/organization.go's LayoutSectionAllowedSizes /
// NonHideableLayoutSections: the backend is the source of truth and re-validates
// every save, this just drives which controls the editor offers.
export const SECTION_ALLOWED_SIZES: Record<LayoutSectionId, LayoutSectionSize[]> = {
  hero: ["compact", "normal", "large"],
  search: ["normal"],
  featured: ["compact", "normal", "large"],
  categories: ["normal"],
  catalog: ["compact", "normal", "large"],
  hours: ["normal"],
  social: ["normal"],
};

export const NON_HIDEABLE_SECTION_IDS = new Set<LayoutSectionId>(["catalog"]);

export const SIZE_LABELS_ES: Record<LayoutSectionSize, string> = {
  compact: "Compacto",
  normal: "Normal",
  large: "Grande",
};
