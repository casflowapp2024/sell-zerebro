"use client";

import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { CheckCircle2, Globe, RefreshCw, Trash2 } from "lucide-react";
import { apiRequest, ApiError } from "@/lib/api/client";

interface CustomDomain {
  ID: number;
  Domain: string;
  Status: string;
  VerificationToken: string;
}

export default function CustomDomainsPage() {
  const params = useParams<{ orgId: string }>();
  const [domains, setDomains] = useState<CustomDomain[]>([]);
  const [newDomain, setNewDomain] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [verifyingId, setVerifyingId] = useState<number | null>(null);

  const rootDomain = process.env.NEXT_PUBLIC_ROOT_DOMAIN ?? "zerebro.com";

  useEffect(() => {
    let active = true;
    apiRequest<CustomDomain[]>(`/orgs/${params.orgId}/domains`)
      .then((list) => {
        if (active) setDomains(list);
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [params.orgId]);

  async function handleAdd(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    try {
      const created = await apiRequest<CustomDomain>(`/orgs/${params.orgId}/domains`, {
        method: "POST",
        body: JSON.stringify({ domain: newDomain }),
      });
      setDomains((prev) => [created, ...prev]);
      setNewDomain("");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No pudimos agregar el dominio.");
    }
  }

  async function handleVerify(id: number) {
    setVerifyingId(id);
    setError(null);
    try {
      const updated = await apiRequest<CustomDomain>(
        `/orgs/${params.orgId}/domains/${id}/verify`,
        { method: "POST" }
      );
      setDomains((prev) => prev.map((d) => (d.ID === updated.ID ? updated : d)));
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No se pudo verificar el DNS.");
    } finally {
      setVerifyingId(null);
    }
  }

  return (
    <div className="max-w-3xl mx-auto space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Dominio personalizado</h1>
        <p className="text-sm text-[var(--muted-foreground)]">
          Conecta tu propio dominio (ej. <code className="font-mono">www.lahornilleria.com</code>) a tu tienda en Zerebro con SSL automático.
        </p>
      </div>

      <form onSubmit={handleAdd} className="flex gap-2">
        <input
          required
          placeholder="www.tunegocio.com"
          value={newDomain}
          onChange={(e) => setNewDomain(e.target.value)}
          className="flex-1 rounded-xl border border-[var(--border)] bg-white px-4 py-2.5 text-sm"
        />
        <button
          type="submit"
          className="rounded-xl bg-[var(--primary)] px-5 py-2.5 text-sm font-medium text-white cursor-pointer"
        >
          Agregar dominio
        </button>
      </form>

      {error && <div className="rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>}

      <div className="space-y-4">
        {domains.map((d) => (
          <div
            key={d.ID}
            className="rounded-2xl border border-[var(--border)] bg-white p-5 space-y-3"
          >
            <div className="flex items-center justify-between gap-3">
              <div className="flex items-center gap-2">
                <Globe className="h-4 w-4 text-[var(--primary)]" />
                <span className="font-mono text-sm font-semibold">{d.Domain}</span>
                {d.Status === "active" ? (
                  <span className="inline-flex items-center gap-1 rounded-full bg-emerald-100 px-2.5 py-0.5 text-xs font-semibold text-emerald-800">
                    <CheckCircle2 className="h-3 w-3" /> Activo
                  </span>
                ) : (
                  <span className="rounded-full bg-amber-100 px-2.5 py-0.5 text-xs font-semibold text-amber-800">
                    Pendiente DNS
                  </span>
                )}
              </div>

              <div className="flex items-center gap-2">
                {d.Status !== "active" && (
                  <button
                    type="button"
                    disabled={verifyingId === d.ID}
                    onClick={() => void handleVerify(d.ID)}
                    className="inline-flex items-center gap-1 rounded-lg border border-[var(--border)] px-3 py-1.5 text-xs font-medium hover:bg-[var(--muted)] cursor-pointer"
                  >
                    <RefreshCw className={`h-3.5 w-3.5 ${verifyingId === d.ID ? "animate-spin" : ""}`} />
                    Verificar DNS
                  </button>
                )}
                <button
                  type="button"
                  onClick={async () => {
                    await apiRequest(`/orgs/${params.orgId}/domains/${d.ID}`, { method: "DELETE" });
                    setDomains((prev) => prev.filter((item) => item.ID !== d.ID));
                  }}
                  className="p-1.5 text-red-500 rounded-lg hover:bg-red-50 cursor-pointer"
                >
                  <Trash2 className="h-4 w-4" />
                </button>
              </div>
            </div>

            {d.Status !== "active" && (
              <div className="rounded-xl bg-[var(--muted)]/60 p-3.5 text-xs space-y-1.5">
                <p className="font-semibold">Configura uno de estos registros en tu proveedor DNS:</p>
                <p>
                  <strong>CNAME:</strong> <code className="font-mono">{d.Domain}</code> →{" "}
                  <code className="font-mono">shops.{rootDomain}</code>
                </p>
                <p>
                  <strong>TXT (alternativo):</strong> <code className="font-mono">_zerebro.{d.Domain}</code> →{" "}
                  <code className="font-mono">{d.VerificationToken}</code>
                </p>
              </div>
            )}
          </div>
        ))}
        {domains.length === 0 && (
          <div className="rounded-2xl border border-[var(--border)] bg-white p-8 text-center text-sm text-[var(--muted-foreground)]">
            Aún no has conectado un dominio personalizado. Tu tienda ya funciona en su subdominio gratuito de Zerebro.
          </div>
        )}
      </div>
    </div>
  );
}
