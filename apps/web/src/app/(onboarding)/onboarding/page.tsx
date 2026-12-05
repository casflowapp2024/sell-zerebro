"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { orgApi } from "@/lib/api/zerebro";
import { ApiError } from "@/lib/api/client";
import type { BusinessCategory, ThemePreset } from "@/types/zerebro";

const CATEGORIES: { value: BusinessCategory; label: string; desc: string }[] = [
  { value: "restaurant", label: "Restaurante / Domicilios", desc: "Menú con variantes, adiciones, mitad-y-mitad y zonas." },
  { value: "bakery", label: "Panadería / Repostería", desc: "Estilo artesanal, pedidos programados y favoritos." },
  { value: "retail", label: "Tienda / Productos físicos", desc: "Catálogo con tallas, inventario y envíos." },
  { value: "digital_goods", label: "Productos digitales", desc: "Entrega instantánea sin dirección física." },
];

const COLOR_PRESETS: { name: string; preset: ThemePreset; primary: string; accent: string }[] = [
  { name: "Artesanal Cálido", preset: "artisan", primary: "#A98259", accent: "#6B1510" },
  { name: "Verde Botánico", preset: "editorial", primary: "#1B5E3A", accent: "#123D26" },
  { name: "Urbano / Fast-Food", preset: "modern", primary: "#D94E2A", accent: "#1E1B18" },
  { name: "Minimal / Digital", preset: "minimal", primary: "#18181B", accent: "#4F46E5" },
];

function slugify(raw: string): string {
  return raw
    .toLowerCase()
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 63);
}

export default function OnboardingPage() {
  const router = useRouter();
  const [name, setName] = useState("");
  const [slug, setSlug] = useState("");
  const [slugTouched, setSlugTouched] = useState(false);
  const [category, setCategory] = useState<BusinessCategory>("restaurant");
  const [selectedPalette, setSelectedPalette] = useState(COLOR_PRESETS[0]);
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const rootDomain = process.env.NEXT_PUBLIC_ROOT_DOMAIN ?? "zerebro.com";

  function handleNameChange(val: string) {
    setName(val);
    if (!slugTouched) {
      setSlug(slugify(val));
    }
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setSubmitting(true);
    try {
      const org = await orgApi.create({
        name,
        slug: slugify(slug || name),
        business_category: category,
        theme_preset: selectedPalette.preset,
        primary_color: selectedPalette.primary,
        accent_color: selectedPalette.accent,
      });
      router.push(`/org/${org.id}/storefront`);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No pudimos crear tu tienda.");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <main className="min-h-screen flex items-center justify-center px-4 py-12">
      <div className="w-full max-w-2xl rounded-2xl border border-[var(--border)] bg-white p-8 shadow-sm">
        <p className="text-xs font-semibold uppercase tracking-widest text-[var(--primary)]">
          Paso inicial · Tu tienda en Zerebro
        </p>
        <h1 className="mt-1 text-2xl font-semibold tracking-tight">
          Configura la identidad de tu negocio
        </h1>
        <p className="mt-1 text-sm text-[var(--muted-foreground)]">
          Podrás cambiar colores, textos, horarios, métodos de pago y conectar tu propio dominio cuando quieras.
        </p>

        <form onSubmit={handleSubmit} className="mt-6 space-y-6">
          <div className="grid gap-4 sm:grid-cols-2">
            <div>
              <label className="block text-sm font-medium mb-1">Nombre del negocio</label>
              <input
                type="text"
                required
                minLength={2}
                value={name}
                onChange={(e) => handleNameChange(e.target.value)}
                placeholder="Ej: La Hornillería"
                className="w-full rounded-xl border border-[var(--border)] bg-[var(--background)] px-3.5 py-2.5 text-sm outline-none focus:border-[var(--primary)]"
              />
            </div>

            <div>
              <label className="block text-sm font-medium mb-1">Dirección web de tu tienda</label>
              <div className="flex items-center rounded-xl border border-[var(--border)] bg-[var(--background)] px-3 py-2.5 text-sm focus-within:border-[var(--primary)]">
                <input
                  type="text"
                  required
                  minLength={3}
                  value={slug}
                  onChange={(e) => {
                    setSlugTouched(true);
                    setSlug(slugify(e.target.value));
                  }}
                  placeholder="la-hornilleria"
                  className="w-full bg-transparent outline-none font-medium"
                />
                <span className="shrink-0 text-xs text-[var(--muted-foreground)]">
                  .{rootDomain}
                </span>
              </div>
            </div>
          </div>

          <div>
            <label className="block text-sm font-medium mb-2">Tipo de negocio</label>
            <div className="grid gap-3 sm:grid-cols-2">
              {CATEGORIES.map((c) => {
                const active = category === c.value;
                return (
                  <button
                    key={c.value}
                    type="button"
                    onClick={() => setCategory(c.value)}
                    className={`rounded-xl border p-3.5 text-left transition cursor-pointer ${
                      active
                        ? "border-[var(--primary)] bg-emerald-50/50 ring-1 ring-[var(--primary)]"
                        : "border-[var(--border)] hover:bg-[var(--muted)]/60"
                    }`}
                  >
                    <p className="text-sm font-medium">{c.label}</p>
                    <p className="mt-0.5 text-xs text-[var(--muted-foreground)]">{c.desc}</p>
                  </button>
                );
              })}
            </div>
          </div>

          <div>
            <label className="block text-sm font-medium mb-2">Estilo visual inicial</label>
            <div className="grid gap-3 sm:grid-cols-2">
              {COLOR_PRESETS.map((p) => {
                const active = selectedPalette.name === p.name;
                return (
                  <button
                    key={p.name}
                    type="button"
                    onClick={() => setSelectedPalette(p)}
                    className={`flex items-center gap-3 rounded-xl border p-3 text-left transition cursor-pointer ${
                      active
                        ? "border-[var(--primary)] ring-1 ring-[var(--primary)]"
                        : "border-[var(--border)] hover:bg-[var(--muted)]/60"
                    }`}
                  >
                    <div className="flex -space-x-1.5">
                      <span
                        className="h-7 w-7 rounded-full border-2 border-white shadow-xs"
                        style={{ backgroundColor: p.primary }}
                      />
                      <span
                        className="h-7 w-7 rounded-full border-2 border-white shadow-xs"
                        style={{ backgroundColor: p.accent }}
                      />
                    </div>
                    <span className="text-sm font-medium">{p.name}</span>
                  </button>
                );
              })}
            </div>
          </div>

          {error && (
            <p className="rounded-lg bg-red-50 px-3 py-2 text-xs text-red-700">{error}</p>
          )}

          <button
            type="submit"
            disabled={submitting}
            className="w-full rounded-xl bg-[var(--primary)] px-4 py-3 text-sm font-medium text-white transition hover:opacity-90 disabled:opacity-50 cursor-pointer"
          >
            {submitting ? "Creando tu tienda..." : "Crear tienda y abrir diseñador"}
          </button>
        </form>
      </div>
    </main>
  );
}
