import type { Metadata } from "next";
import { STOREFRONT_FONT_VARIABLES } from "@/lib/fonts/storefrontFonts";
import "./globals.css";

export const metadata: Metadata = {
  title: "Zerebro — Tienda online y ventas por WhatsApp Business",
  description:
    "Crea tu tienda configurable para restaurantes, domicilios y productos digitales, y automatiza tus ventas en WhatsApp Business con reglas e IA.",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="es" className={STOREFRONT_FONT_VARIABLES}>
      <body>{children}</body>
    </html>
  );
}
