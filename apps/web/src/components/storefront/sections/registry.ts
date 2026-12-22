import type { ComponentType } from "react";
import type { LayoutSectionId } from "@/types/zerebro";
import { HeroSection } from "./HeroSection";
import { SearchSection } from "./SearchSection";
import { FeaturedSection } from "./FeaturedSection";
import { CategoriesSection } from "./CategoriesSection";
import { CatalogSection } from "./CatalogSection";
import { HoursSection } from "./HoursSection";
import { SocialSection } from "./SocialSection";
import type { SectionProps } from "./types";

/** Full-bleed sections render edge to edge and carry their own background color;
 * every other section renders inside the shared max-width, padded content column. */
export const FULL_BLEED_SECTION_IDS: ReadonlySet<LayoutSectionId> = new Set(["hero", "search"]);

export const SECTION_REGISTRY: Partial<Record<LayoutSectionId, ComponentType<SectionProps>>> = {
  hero: HeroSection,
  search: SearchSection,
  featured: FeaturedSection,
  categories: CategoriesSection,
  catalog: CatalogSection,
  hours: HoursSection,
  social: SocialSection,
};

export const SECTION_LABELS_ES: Record<LayoutSectionId, string> = {
  hero: "Portada",
  search: "Buscador",
  featured: "Favoritos de la casa",
  categories: "Categorías",
  catalog: "Catálogo de productos",
  hours: "Horarios de atención",
  social: "Redes sociales",
};

export type { SectionProps } from "./types";
