import Link from "next/link";

export default function MarketingHomePage() {
  return (
    <main className="min-h-screen flex flex-col items-center justify-center px-6 py-20 text-center">
      <span className="inline-flex items-center rounded-full border border-[var(--border)] bg-[var(--muted)] px-3.5 py-1 text-xs font-medium tracking-wide uppercase text-[var(--muted-foreground)]">
        zerebro.com · Commerce + WhatsApp AI
      </span>
      <h1 className="mt-6 max-w-2xl text-4xl font-semibold tracking-tight sm:text-5xl">
        Tu tienda online configurable y tu agente de ventas en WhatsApp Business
      </h1>
      <p className="mt-4 max-w-xl text-base text-[var(--muted-foreground)]">
        Diseñado para restaurantes, panaderías, domicilios y negocios de productos físicos o digitales.
      </p>
      <div className="mt-8 flex flex-wrap items-center justify-center gap-3">
        <Link
          href="/register"
          className="rounded-xl bg-[var(--primary)] px-6 py-3 text-sm font-medium text-white transition hover:opacity-90"
        >
          Crear mi tienda gratis
        </Link>
        <Link
          href="/login"
          className="rounded-xl border border-[var(--border)] bg-white px-6 py-3 text-sm font-medium text-[var(--foreground)] transition hover:bg-[var(--muted)]"
        >
          Iniciar sesión
        </Link>
      </div>
    </main>
  );
}
