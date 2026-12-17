import {
  Bebas_Neue,
  DM_Sans,
  Figtree,
  Fraunces,
  Fredoka,
  Inter,
  Lato,
  Lora,
  Merriweather,
  Montserrat,
  Nunito,
  Playfair_Display,
  Plus_Jakarta_Sans,
  Poppins,
  Roboto,
} from "next/font/google";
import type { StorefrontTypography } from "@/types/zerebro";

const fredoka = Fredoka({ subsets: ["latin"], variable: "--font-store-fredoka" });
const figtree = Figtree({ subsets: ["latin"], variable: "--font-store-figtree" });
const fraunces = Fraunces({ subsets: ["latin"], variable: "--font-store-fraunces" });
const playfair = Playfair_Display({ subsets: ["latin"], variable: "--font-store-playfair" });
const lora = Lora({ subsets: ["latin"], variable: "--font-store-lora" });
const bebasNeue = Bebas_Neue({ weight: "400", subsets: ["latin"], variable: "--font-store-bebas" });
const montserrat = Montserrat({ subsets: ["latin"], variable: "--font-store-montserrat" });
const poppins = Poppins({
  weight: ["400", "500", "600", "700"],
  subsets: ["latin"],
  variable: "--font-store-poppins",
});
const plusJakarta = Plus_Jakarta_Sans({ subsets: ["latin"], variable: "--font-store-jakarta" });
const inter = Inter({ subsets: ["latin"], variable: "--font-store-inter" });
const dmSans = DM_Sans({ subsets: ["latin"], variable: "--font-store-dmsans" });
const nunito = Nunito({ subsets: ["latin"], variable: "--font-store-nunito" });
const lato = Lato({ weight: ["400", "700"], subsets: ["latin"], variable: "--font-store-lato" });
const merriweather = Merriweather({ subsets: ["latin"], variable: "--font-store-merriweather" });
const roboto = Roboto({ subsets: ["latin"], variable: "--font-store-roboto" });

export const STOREFRONT_FONT_VARIABLES = [
  fredoka.variable,
  figtree.variable,
  fraunces.variable,
  playfair.variable,
  lora.variable,
  bebasNeue.variable,
  montserrat.variable,
  poppins.variable,
  plusJakarta.variable,
  inter.variable,
  dmSans.variable,
  nunito.variable,
  lato.variable,
  merriweather.variable,
  roboto.variable,
].join(" ");

export interface FontOption {
  name: string;
  label: string;
  vibe: string;
  cssFamily: string;
}

export const DISPLAY_FONTS: FontOption[] = [
  { name: "Fredoka", label: "Fredoka", vibe: "Amigable y artesanal", cssFamily: fredoka.style.fontFamily },
  { name: "Fraunces", label: "Fraunces", vibe: "Editorial cálida", cssFamily: fraunces.style.fontFamily },
  { name: "Playfair Display", label: "Playfair Display", vibe: "Clásica y elegante", cssFamily: playfair.style.fontFamily },
  { name: "Bebas Neue", label: "Bebas Neue", vibe: "Urbana e impactante", cssFamily: bebasNeue.style.fontFamily },
  { name: "Montserrat", label: "Montserrat", vibe: "Geométrica moderna", cssFamily: montserrat.style.fontFamily },
  { name: "Poppins", label: "Poppins", vibe: "Actual y versátil", cssFamily: poppins.style.fontFamily },
  { name: "Lora", label: "Lora", vibe: "Serif acogedora", cssFamily: lora.style.fontFamily },
  { name: "Plus Jakarta Sans", label: "Plus Jakarta Sans", vibe: "Limpia y minimalista", cssFamily: plusJakarta.style.fontFamily },
];

export const BODY_FONTS: FontOption[] = [
  { name: "Figtree", label: "Figtree", vibe: "Clara y amigable", cssFamily: figtree.style.fontFamily },
  { name: "Inter", label: "Inter", vibe: "Neutra y muy legible", cssFamily: inter.style.fontFamily },
  { name: "DM Sans", label: "DM Sans", vibe: "Moderna y ligera", cssFamily: dmSans.style.fontFamily },
  { name: "Plus Jakarta Sans", label: "Plus Jakarta Sans", vibe: "Geométrica limpia", cssFamily: plusJakarta.style.fontFamily },
  { name: "Nunito", label: "Nunito", vibe: "Suave y cercana", cssFamily: nunito.style.fontFamily },
  { name: "Lato", label: "Lato", vibe: "Clásica y equilibrada", cssFamily: lato.style.fontFamily },
  { name: "Merriweather", label: "Merriweather", vibe: "Lectura editorial", cssFamily: merriweather.style.fontFamily },
  { name: "Roboto", label: "Roboto", vibe: "Estándar y directa", cssFamily: roboto.style.fontFamily },
];

export interface FontPairing {
  id: string;
  label: string;
  description: string;
  displayFont: string;
  bodyFont: string;
}

export const FONT_PAIRINGS: FontPairing[] = [
  {
    id: "artisan",
    label: "Artesanal",
    description: "Panaderías, repostería y cafés",
    displayFont: "Fredoka",
    bodyFont: "Figtree",
  },
  {
    id: "editorial",
    label: "Elegante",
    description: "Boutiques, regalos y vinos",
    displayFont: "Playfair Display",
    bodyFont: "Lato",
  },
  {
    id: "modern",
    label: "Moderno",
    description: "Restaurantes y retail actual",
    displayFont: "Montserrat",
    bodyFont: "Inter",
  },
  {
    id: "urban",
    label: "Urbano",
    description: "Hamburguesas y comida rápida",
    displayFont: "Bebas Neue",
    bodyFont: "DM Sans",
  },
  {
    id: "bistro",
    label: "Gastronómico",
    description: "Cocina de autor y bistró",
    displayFont: "Fraunces",
    bodyFont: "Nunito",
  },
  {
    id: "minimal",
    label: "Minimalista",
    description: "Marcas tech y productos digitales",
    displayFont: "Plus Jakarta Sans",
    bodyFont: "Inter",
  },
];

const FONT_FAMILY_BY_NAME = new Map<string, string>(
  [...DISPLAY_FONTS, ...BODY_FONTS].map((font) => [font.name.toLowerCase(), font.cssFamily])
);

export function resolveDisplayFontFamily(name?: string | null): string {
  const key = (name ?? "").trim().toLowerCase();
  return FONT_FAMILY_BY_NAME.get(key) ?? fredoka.style.fontFamily;
}

export function resolveBodyFontFamily(name?: string | null): string {
  const key = (name ?? "").trim().toLowerCase();
  return FONT_FAMILY_BY_NAME.get(key) ?? figtree.style.fontFamily;
}

export function resolveStorefrontFonts(typography?: Partial<StorefrontTypography>) {
  return {
    displayFontFamily: resolveDisplayFontFamily(typography?.display_font),
    bodyFontFamily: resolveBodyFontFamily(typography?.body_font),
  };
}
