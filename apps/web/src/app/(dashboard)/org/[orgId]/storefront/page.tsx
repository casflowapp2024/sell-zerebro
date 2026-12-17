"use client";

import { useParams } from "next/navigation";
import { useState } from "react";
import { Check, Plus, Save, ShoppingBag, Trash2, Type } from "lucide-react";
import { orgApi } from "@/lib/api/zerebro";
import { ApiError } from "@/lib/api/client";
import {
  BODY_FONTS,
  DISPLAY_FONTS,
  FONT_PAIRINGS,
  resolveStorefrontFonts,
} from "@/lib/fonts/storefrontFonts";
import { useOrgStore } from "@/store/orgStore";
import type { StorefrontConfig, TransferAccount } from "@/types/zerebro";

export default function StorefrontDesignerPage() {
  const params = useParams<{ orgId: string }>();
  const { currentOrg, storefront, setStorefront } = useOrgStore();
  const [editedDraft, setEditedDraft] = useState<StorefrontConfig | null>(null);
  const [saving, setSaving] = useState(false);
  const [savedNotice, setSavedNotice] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const draft = editedDraft ?? storefront;
  const setDraft = setEditedDraft;

  if (!draft || !currentOrg) {
    return (
      <div className="py-12 text-sm text-[var(--muted-foreground)]">
        Cargando configuración de tu tienda...
      </div>
    );
  }

  const { displayFontFamily, bodyFontFamily } = resolveStorefrontFonts(draft.typography);

  async function handleSave() {
    if (!draft) return;
    setSaving(true);
    setError(null);
    setSavedNotice(false);
    try {
      const updated = await orgApi.updateStorefront(params.orgId, draft);
      setStorefront(updated);
      setDraft(structuredClone(updated));
      setSavedNotice(true);
      setTimeout(() => setSavedNotice(false), 3000);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Error al guardar cambios.");
    } finally {
      setSaving(false);
    }
  }

  function addTransferAccount() {
    if (!draft) return;
    const next: TransferAccount = {
      bank_name: "Nequi",
      account_type: "Cuenta",
      account_number: "",
      account_holder: currentOrg?.name ?? "",
    };
    setDraft({
      ...draft,
      payment_methods: {
        ...draft.payment_methods,
        transfer_accounts: [...draft.payment_methods.transfer_accounts, next],
      },
    });
  }

  return (
    <div className="max-w-6xl mx-auto">
      <div className="flex flex-wrap items-center justify-between gap-4 mb-6">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Diseño y Reglas de tu Tienda</h1>
          <p className="text-sm text-[var(--muted-foreground)]">
            Personaliza marca, colores, modos de entrega y pagos para{" "}
            <span className="font-medium text-[var(--foreground)]">
              {currentOrg.slug}.{process.env.NEXT_PUBLIC_ROOT_DOMAIN ?? "zerebro.com"}
            </span>
          </p>
        </div>

        <button
          type="button"
          onClick={handleSave}
          disabled={saving}
          className="inline-flex items-center gap-2 rounded-xl bg-[var(--primary)] px-5 py-2.5 text-sm font-medium text-white transition hover:opacity-90 disabled:opacity-50 cursor-pointer"
        >
          {savedNotice ? <Check className="h-4 w-4" /> : <Save className="h-4 w-4" />}
          {saving ? "Guardando..." : savedNotice ? "Guardado" : "Guardar cambios"}
        </button>
      </div>

      {error && (
        <div className="mb-4 rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>
      )}

      <div className="grid gap-8 lg:grid-cols-[1.1fr_0.9fr] items-start">
        {/* Editor Controls */}
        <div className="space-y-6">
          {/* Brand & Colors */}
          <section className="rounded-2xl border border-[var(--border)] bg-white p-6 space-y-4">
            <h2 className="text-base font-semibold">Marca y Colores</h2>
            <div className="grid grid-cols-2 sm:grid-cols-3 gap-4">
              {(
                [
                  ["primary", "Color principal"],
                  ["accent", "Color acento / CTA"],
                  ["bg", "Fondo catálogo"],
                  ["surface", "Superficie tarjetas"],
                  ["ink", "Texto principal"],
                ] as const
              ).map(([key, label]) => (
                <label key={key} className="block text-xs font-medium space-y-1.5">
                  <span className="text-[var(--muted-foreground)]">{label}</span>
                  <div className="flex items-center gap-2 rounded-xl border border-[var(--border)] px-2.5 py-1.5">
                    <input
                      type="color"
                      value={draft.colors[key]}
                      onChange={(e) =>
                        setDraft({
                          ...draft,
                          colors: { ...draft.colors, [key]: e.target.value.toUpperCase() },
                        })
                      }
                      className="h-6 w-6 rounded cursor-pointer border-0 bg-transparent"
                    />
                    <span className="font-mono text-xs">{draft.colors[key]}</span>
                  </div>
                </label>
              ))}
            </div>
          </section>

          {/* Typography */}
          <section className="rounded-2xl border border-[var(--border)] bg-white p-6 space-y-5">
            <div className="flex items-center gap-2">
              <Type className="h-4 w-4 text-[var(--primary)]" />
              <div>
                <h2 className="text-base font-semibold">Tipografía y Estilo</h2>
                <p className="text-xs text-[var(--muted-foreground)]">
                  Elige una combinación recomendada o personaliza las fuentes de títulos y textos.
                </p>
              </div>
            </div>

            <div className="space-y-2">
              <p className="text-xs font-medium text-[var(--muted-foreground)]">
                Estilos recomendados
              </p>
              <div className="grid gap-2 sm:grid-cols-3">
                {FONT_PAIRINGS.map((pair) => {
                  const active =
                    draft.typography.display_font === pair.displayFont &&
                    draft.typography.body_font === pair.bodyFont;
                  const pairFonts = resolveStorefrontFonts({
                    display_font: pair.displayFont,
                    body_font: pair.bodyFont,
                  });
                  return (
                    <button
                      key={pair.id}
                      type="button"
                      onClick={() =>
                        setDraft({
                          ...draft,
                          typography: {
                            display_font: pair.displayFont,
                            body_font: pair.bodyFont,
                          },
                        })
                      }
                      className={`rounded-xl border p-3 text-left transition cursor-pointer ${
                        active
                          ? "border-[var(--primary)] bg-emerald-50/70"
                          : "border-[var(--border)] hover:bg-[var(--muted)]/40"
                      }`}
                    >
                      <p
                        className="text-sm font-bold leading-tight"
                        style={{ fontFamily: pairFonts.displayFontFamily }}
                      >
                        {pair.label}
                      </p>
                      <p
                        className="mt-0.5 text-[11px] text-[var(--muted-foreground)]"
                        style={{ fontFamily: pairFonts.bodyFontFamily }}
                      >
                        {pair.description}
                      </p>
                      <p className="mt-1.5 text-[10px] font-mono text-[var(--muted-foreground)]">
                        {pair.displayFont} + {pair.bodyFont}
                      </p>
                    </button>
                  );
                })}
              </div>
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-2">
                <label className="block text-xs font-medium text-[var(--muted-foreground)]">
                  Fuente de títulos (Marca y encabezados)
                </label>
                <div className="grid gap-1.5 max-h-56 overflow-y-auto pr-1">
                  {DISPLAY_FONTS.map((font) => {
                    const selected = draft.typography.display_font === font.name;
                    return (
                      <button
                        key={font.name}
                        type="button"
                        onClick={() =>
                          setDraft({
                            ...draft,
                            typography: { ...draft.typography, display_font: font.name },
                          })
                        }
                        className={`flex items-center justify-between rounded-xl border px-3 py-2 text-left transition cursor-pointer ${
                          selected
                            ? "border-[var(--primary)] bg-emerald-50/70"
                            : "border-[var(--border)] hover:bg-[var(--muted)]/40"
                        }`}
                      >
                        <span className="text-sm font-bold" style={{ fontFamily: font.cssFamily }}>
                          {font.label}
                        </span>
                        <span className="text-[11px] text-[var(--muted-foreground)]">
                          {font.vibe}
                        </span>
                      </button>
                    );
                  })}
                </div>
              </div>

              <div className="space-y-2">
                <label className="block text-xs font-medium text-[var(--muted-foreground)]">
                  Fuente de textos (Descripciones y precios)
                </label>
                <div className="grid gap-1.5 max-h-56 overflow-y-auto pr-1">
                  {BODY_FONTS.map((font) => {
                    const selected = draft.typography.body_font === font.name;
                    return (
                      <button
                        key={font.name}
                        type="button"
                        onClick={() =>
                          setDraft({
                            ...draft,
                            typography: { ...draft.typography, body_font: font.name },
                          })
                        }
                        className={`flex items-center justify-between rounded-xl border px-3 py-2 text-left transition cursor-pointer ${
                          selected
                            ? "border-[var(--primary)] bg-emerald-50/70"
                            : "border-[var(--border)] hover:bg-[var(--muted)]/40"
                        }`}
                      >
                        <span className="text-sm font-medium" style={{ fontFamily: font.cssFamily }}>
                          {font.label}
                        </span>
                        <span className="text-[11px] text-[var(--muted-foreground)]">
                          {font.vibe}
                        </span>
                      </button>
                    );
                  })}
                </div>
              </div>
            </div>
          </section>

          {/* Hero Copy */}
          <section className="rounded-2xl border border-[var(--border)] bg-white p-6 space-y-4">
            <h2 className="text-base font-semibold">Portada (Hero)</h2>
            <div className="space-y-3">
              <div>
                <label className="block text-xs font-medium text-[var(--muted-foreground)] mb-1">
                  Etiqueta superior (Kicker)
                </label>
                <input
                  type="text"
                  value={draft.hero.kicker}
                  onChange={(e) =>
                    setDraft({ ...draft, hero: { ...draft.hero, kicker: e.target.value } })
                  }
                  className="w-full rounded-xl border border-[var(--border)] px-3.5 py-2 text-sm"
                />
              </div>
              <div>
                <label className="block text-xs font-medium text-[var(--muted-foreground)] mb-1">
                  Título principal
                </label>
                <input
                  type="text"
                  value={draft.hero.headline}
                  onChange={(e) =>
                    setDraft({ ...draft, hero: { ...draft.hero, headline: e.target.value } })
                  }
                  className="w-full rounded-xl border border-[var(--border)] px-3.5 py-2 text-sm"
                />
              </div>
              <div>
                <label className="block text-xs font-medium text-[var(--muted-foreground)] mb-1">
                  Subtítulo / Métodos de pago
                </label>
                <input
                  type="text"
                  value={draft.hero.subheadline}
                  onChange={(e) =>
                    setDraft({ ...draft, hero: { ...draft.hero, subheadline: e.target.value } })
                  }
                  className="w-full rounded-xl border border-[var(--border)] px-3.5 py-2 text-sm"
                />
              </div>
              <div className="flex items-center gap-4 pt-1">
                <span className="text-xs font-medium text-[var(--muted-foreground)]">Divisor:</span>
                {(["wave", "none"] as const).map((style) => (
                  <button
                    key={style}
                    type="button"
                    onClick={() =>
                      setDraft({ ...draft, hero: { ...draft.hero, divider_style: style } })
                    }
                    className={`rounded-lg px-3 py-1 text-xs font-medium border cursor-pointer ${
                      draft.hero.divider_style === style
                        ? "border-[var(--primary)] bg-emerald-50 text-[var(--primary)]"
                        : "border-[var(--border)]"
                    }`}
                  >
                    {style === "wave" ? "Onda orgánica" : "Recto limpio"}
                  </button>
                ))}
              </div>
            </div>
          </section>

          {/* Fulfillment & Payment Rules */}
          <section className="rounded-2xl border border-[var(--border)] bg-white p-6 space-y-5">
            <h2 className="text-base font-semibold">Modos de Entrega y Pagos</h2>

            <div className="grid grid-cols-2 gap-3 text-sm">
              {(
                [
                  ["delivery_enabled", "Domicilio por barrios"],
                  ["pickup_enabled", "Recoger en tienda"],
                  ["digital_enabled", "Entrega digital"],
                  ["scheduled_enabled", "Pedidos programados"],
                ] as const
              ).map(([key, label]) => (
                <label
                  key={key}
                  className="flex items-center gap-2.5 rounded-xl border border-[var(--border)] p-3 cursor-pointer"
                >
                  <input
                    type="checkbox"
                    checked={draft.fulfillment_modes[key]}
                    onChange={(e) =>
                      setDraft({
                        ...draft,
                        fulfillment_modes: {
                          ...draft.fulfillment_modes,
                          [key]: e.target.checked,
                        },
                      })
                    }
                  />
                  <span>{label}</span>
                </label>
              ))}
            </div>

            <div className="border-t border-[var(--border)] pt-4 space-y-3">
              <div className="flex items-center justify-between">
                <label className="flex items-center gap-2 text-sm font-medium cursor-pointer">
                  <input
                    type="checkbox"
                    checked={draft.payment_methods.transfer_enabled}
                    onChange={(e) =>
                      setDraft({
                        ...draft,
                        payment_methods: {
                          ...draft.payment_methods,
                          transfer_enabled: e.target.checked,
                        },
                      })
                    }
                  />
                  Pago por transferencia (Nequi / Bancolombia / Bre-B)
                </label>
                {draft.payment_methods.transfer_enabled && (
                  <button
                    type="button"
                    onClick={addTransferAccount}
                    className="inline-flex items-center gap-1 text-xs font-medium text-[var(--primary)] hover:underline cursor-pointer"
                  >
                    <Plus className="h-3.5 w-3.5" /> Agregar cuenta
                  </button>
                )}
              </div>

              {draft.payment_methods.transfer_enabled && (
                <>
                  <label className="flex items-center gap-2 text-xs text-[var(--muted-foreground)] cursor-pointer">
                    <input
                      type="checkbox"
                      checked={draft.payment_methods.transfer_require_proof}
                      onChange={(e) =>
                        setDraft({
                          ...draft,
                          payment_methods: {
                            ...draft.payment_methods,
                            transfer_require_proof: e.target.checked,
                          },
                        })
                      }
                    />
                    Exigir comprobante de pago obligatorio antes de enviar pedido
                  </label>

                  {draft.payment_methods.transfer_accounts.map((acc, idx) => (
                    <div
                      key={idx}
                      className="grid grid-cols-3 gap-2 rounded-xl border border-[var(--border)] p-3"
                    >
                      <input
                        placeholder="Banco / Nequi"
                        value={acc.bank_name}
                        onChange={(e) => {
                          const list = [...draft.payment_methods.transfer_accounts];
                          list[idx] = { ...list[idx], bank_name: e.target.value };
                          setDraft({
                            ...draft,
                            payment_methods: { ...draft.payment_methods, transfer_accounts: list },
                          });
                        }}
                        className="rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-xs"
                      />
                      <input
                        placeholder="Número / Llave"
                        value={acc.account_number}
                        onChange={(e) => {
                          const list = [...draft.payment_methods.transfer_accounts];
                          list[idx] = { ...list[idx], account_number: e.target.value };
                          setDraft({
                            ...draft,
                            payment_methods: { ...draft.payment_methods, transfer_accounts: list },
                          });
                        }}
                        className="rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-xs"
                      />
                      <div className="flex items-center gap-1.5">
                        <input
                          placeholder="Titular"
                          value={acc.account_holder}
                          onChange={(e) => {
                            const list = [...draft.payment_methods.transfer_accounts];
                            list[idx] = { ...list[idx], account_holder: e.target.value };
                            setDraft({
                              ...draft,
                              payment_methods: { ...draft.payment_methods, transfer_accounts: list },
                            });
                          }}
                          className="w-full rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-xs"
                        />
                        <button
                          type="button"
                          onClick={() => {
                            const list = draft.payment_methods.transfer_accounts.filter(
                              (_, i) => i !== idx
                            );
                            setDraft({
                              ...draft,
                              payment_methods: { ...draft.payment_methods, transfer_accounts: list },
                            });
                          }}
                          className="p-1 text-red-500 hover:bg-red-50 rounded cursor-pointer"
                        >
                          <Trash2 className="h-3.5 w-3.5" />
                        </button>
                      </div>
                    </div>
                  ))}
                </>
              )}

              <label className="flex items-center gap-2 text-sm font-medium pt-2 cursor-pointer">
                <input
                  type="checkbox"
                  checked={draft.payment_methods.cash_enabled}
                  onChange={(e) =>
                    setDraft({
                      ...draft,
                      payment_methods: {
                        ...draft.payment_methods,
                        cash_enabled: e.target.checked,
                      },
                    })
                  }
                />
                Efectivo al recibir
              </label>

              <div className="pt-2 space-y-2">
                <label className="flex items-center gap-2 text-sm font-medium cursor-pointer">
                  <input
                    type="checkbox"
                    checked={draft.payment_methods.wompi_enabled}
                    onChange={(e) =>
                      setDraft({
                        ...draft,
                        payment_methods: {
                          ...draft.payment_methods,
                          wompi_enabled: e.target.checked,
                        },
                      })
                    }
                  />
                  Pago en línea con Wompi (Tarjeta, PSE, Nequi)
                </label>

                {draft.payment_methods.wompi_enabled && (
                  <div className="grid sm:grid-cols-2 gap-3 pl-6">
                    <input
                      placeholder="Llave pública Wompi (pub_prod_...)"
                      value={draft.payment_methods.wompi_public_key ?? ""}
                      onChange={(e) =>
                        setDraft({
                          ...draft,
                          payment_methods: {
                            ...draft.payment_methods,
                            wompi_public_key: e.target.value,
                          },
                        })
                      }
                      className="rounded-lg border border-[var(--border)] px-3 py-1.5 text-xs"
                    />
                    <div className="flex items-center gap-2">
                      <span className="text-xs text-[var(--muted-foreground)] shrink-0">
                        Recargo pasarela (%):
                      </span>
                      <input
                        type="number"
                        min={0}
                        max={25}
                        step={0.5}
                        value={draft.payment_methods.wompi_surcharge_percent}
                        onChange={(e) =>
                          setDraft({
                            ...draft,
                            payment_methods: {
                              ...draft.payment_methods,
                              wompi_surcharge_percent: Number(e.target.value) || 0,
                            },
                          })
                        }
                        className="w-20 rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-xs"
                      />
                    </div>
                  </div>
                )}
              </div>
            </div>
          </section>
        </div>

        {/* Live Storefront Phone Preview */}
        <div className="lg:sticky lg:top-6">
          <p className="text-xs font-semibold uppercase tracking-wider text-[var(--muted-foreground)] mb-3">
            Vista previa en tiempo real
          </p>
          <div
            className="mx-auto max-w-[360px] overflow-hidden rounded-[2rem] border-4 border-neutral-900 shadow-xl"
            style={{
              backgroundColor: draft.colors.bg,
              color: draft.colors.ink,
              fontFamily: bodyFontFamily,
            }}
          >
            {/* Header */}
            <div
              className="flex items-center justify-between px-5 py-4"
              style={{ backgroundColor: draft.colors.primary }}
            >
              <span
                className="text-sm font-bold tracking-wide uppercase"
                style={{ color: draft.colors.accent, fontFamily: displayFontFamily }}
              >
                {currentOrg.name}
              </span>
              <div className="relative">
                <ShoppingBag className="h-5 w-5" style={{ color: draft.colors.accent }} />
                <span
                  className="absolute -top-1.5 -right-2 flex h-4 w-4 items-center justify-center rounded-full text-[10px] font-bold text-white"
                  style={{ backgroundColor: draft.colors.accent }}
                >
                  2
                </span>
              </div>
            </div>

            {/* Hero */}
            <div
              className="px-5 pt-2 pb-8 text-center"
              style={{ backgroundColor: draft.colors.primary }}
            >
              <p className="text-[10px] font-semibold tracking-widest uppercase opacity-80">
                {draft.hero.kicker}
              </p>
              <h3
                className="mt-1.5 text-2xl font-bold leading-tight"
                style={{ color: draft.colors.accent, fontFamily: displayFontFamily }}
              >
                {draft.hero.headline}
              </h3>
              <p className="mt-1 text-xs opacity-85">{draft.hero.subheadline}</p>
              <div className="mt-4 rounded-full bg-white px-4 py-2 text-left text-xs text-neutral-400 shadow-xs">
                ¿Qué se te antoja hoy?
              </div>
            </div>

            {draft.hero.divider_style === "wave" && (
              <svg
                viewBox="0 0 1440 80"
                className="-mt-6 block w-full"
                preserveAspectRatio="none"
              >
                <path
                  d="M0,40 C360,90 1080,-10 1440,45 L1440,80 L0,80 Z"
                  fill={draft.colors.bg}
                />
              </svg>
            )}

            {/* Sample Catalog Preview */}
            <div className="p-5 space-y-4">
              <div className="flex gap-2 overflow-hidden">
                <span
                  className="rounded-full px-3 py-1 text-xs font-medium text-white"
                  style={{ backgroundColor: draft.colors.accent }}
                >
                  Destacados
                </span>
                <span className="rounded-full border border-neutral-200 px-3 py-1 text-xs">
                  Especiales
                </span>
                <span className="rounded-full border border-neutral-200 px-3 py-1 text-xs">
                  Bebidas
                </span>
              </div>

              {[
                { title: "Producto Estrella", price: "$ 14.000", desc: "Recién preparado con ingredientes frescos." },
                { title: "Combo Especial", price: "$ 28.000", desc: "Ideal para compartir a domicilio." },
              ].map((item) => (
                <div
                  key={item.title}
                  className="flex items-center justify-between gap-3 rounded-2xl p-3"
                  style={{ backgroundColor: draft.colors.surface }}
                >
                  <div>
                    <p className="text-sm font-semibold" style={{ fontFamily: displayFontFamily }}>
                      {item.title}
                    </p>
                    <p className="text-xs opacity-70">{item.desc}</p>
                    <p className="mt-1 text-sm font-bold" style={{ color: draft.colors.accent }}>
                      {item.price}
                    </p>
                  </div>
                  <div
                    className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full text-white font-bold text-sm"
                    style={{ backgroundColor: draft.colors.accent }}
                  >
                    +
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
