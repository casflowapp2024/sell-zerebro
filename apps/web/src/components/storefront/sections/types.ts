import type {
  LayoutSectionSize,
  Product,
  ProductCategory,
  ProductVariant,
  PublicStorefront,
} from "@/types/zerebro";

/**
 * Shared prop bag every section component receives, even fields it doesn't use: the
 * registry iterates config.layout.sections rendering whichever component matches each
 * ID, so every component needs one uniform shape. Search text and the active category
 * stay here (lifted to the root client) rather than in a per-section store, because
 * SearchSection and CategoriesSection write values CatalogSection reads.
 */
export interface SectionProps {
  store: PublicStorefront;
  categories: ProductCategory[];
  products: Product[];
  featuredProducts: Product[];
  filteredProducts: Product[];
  displayFontFamily: string;
  size: LayoutSectionSize;
  /** Whether this is the first visible section in the configured order. CategoriesSection
   * uses it to decide whether `sticky top-14` (a value tied to the fixed header's height)
   * still makes sense — only when nothing else sits between it and the header. */
  isFirstVisible: boolean;

  search: string;
  setSearch: (value: string) => void;
  activeCategory: number | "all";
  setActiveCategory: (value: number | "all") => void;

  openStatusLabel: string;
  hoursOpen: boolean;
  setHoursOpen: (updater: boolean | ((prev: boolean) => boolean)) => void;
  todayWeekday: string;

  onQuickAdd: (p: Product) => void;
  /** Always opens the detail/variant picker, regardless of variant or modifier count —
   * unlike onQuickAdd, which skips the picker when there's nothing to choose. Lets a
   * customer see a product's photo and description even when it's sold out. */
  onOpenDetail: (p: Product) => void;
  /** Sold out only when every variant is: a Personal size running out must never hide a
   * Familiar size that still has stock. */
  isOutOfStock: (p: Product) => boolean;
  /** The cheapest variant (promo-adjusted where one applies), so the catalog can show
   * "Desde $X" instead of whatever price happens to sit at variants[0]. */
  cheapestVariant: (p: Product) => ProductVariant | undefined;
  formatCOP: (value: number) => string;
}
