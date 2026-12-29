"use client";

import Link from "next/link";
import { useParams, usePathname, useRouter } from "next/navigation";
import { useEffect } from "react";
import { ExternalLink, Globe, LogOut, Palette, Package, ShoppingBag, MessageSquare, Percent } from "lucide-react";
import { useAuthStore } from "@/store/authStore";
import { useOrgStore } from "@/store/orgStore";
import { selectTotalUnread, useInboxStore } from "@/store/inboxStore";
import { useInboxSocket } from "@/hooks/useInboxSocket";

export default function OrgDashboardLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const params = useParams<{ orgId: string }>();
  const pathname = usePathname();
  const router = useRouter();
  const { user, fetchMe, logout } = useAuthStore();
  const { currentOrg, loadOrgContext } = useOrgStore();
  const unreadInbox = useInboxStore(selectTotalUnread);

  useInboxSocket(user ? params.orgId : undefined);

  useEffect(() => {
    void fetchMe().then((u) => {
      if (!u) router.replace("/login");
    });
  }, [fetchMe, router]);

  useEffect(() => {
    if (params.orgId) {
      void loadOrgContext(params.orgId);
    }
  }, [params.orgId, loadOrgContext]);

  const navItems = [
    { href: `/org/${params.orgId}/storefront`, label: "Diseño y Reglas", icon: Palette, enabled: true },
    { href: `/org/${params.orgId}/catalog`, label: "Catálogo y Domicilios", icon: Package, enabled: true },
    { href: `/org/${params.orgId}/promotions`, label: "Promociones", icon: Percent, enabled: true },
    { href: `/org/${params.orgId}/orders`, label: "Pedidos en vivo", icon: ShoppingBag, enabled: true, badge: 0 },
    { href: `/org/${params.orgId}/whatsapp`, label: "WhatsApp y Reglas", icon: MessageSquare, enabled: true, badge: unreadInbox },
    { href: `/org/${params.orgId}/domains`, label: "Dominio propio", icon: Globe, enabled: true, badge: 0 },
  ];

  return (
    <div className="h-screen flex bg-[var(--background)] overflow-hidden">
      <aside className="w-64 shrink-0 overflow-y-auto border-r border-[var(--border)] bg-white flex flex-col justify-between p-5">
        <div>
          <div className="mb-6">
            <p className="text-xs font-semibold uppercase tracking-widest text-[var(--primary)]">
              Zerebro Admin
            </p>
            <h2 className="mt-1 text-lg font-semibold truncate">
              {currentOrg?.name ?? "Cargando tienda..."}
            </h2>
            {currentOrg && (
              <Link
                href={`/store/${currentOrg.slug}`}
                target="_blank"
                className="mt-1.5 inline-flex items-center gap-1 text-xs text-[var(--primary)] hover:underline"
              >
                Ver tienda pública
                <ExternalLink className="h-3 w-3" />
              </Link>
            )}
          </div>

          <nav className="space-y-1">
            {navItems.map((item) => {
              const Icon = item.icon;
              const active = pathname === item.href;
              if (!item.enabled) {
                return (
                  <div
                    key={item.href}
                    className="flex items-center gap-2.5 rounded-xl px-3 py-2 text-sm text-[var(--muted-foreground)]/60 cursor-not-allowed"
                  >
                    <Icon className="h-4 w-4" />
                    <span>{item.label}</span>
                  </div>
                );
              }
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  className={`flex items-center gap-2.5 rounded-xl px-3 py-2 text-sm font-medium transition ${
                    active
                      ? "bg-emerald-50 text-[var(--primary)]"
                      : "text-[var(--muted-foreground)] hover:bg-[var(--muted)]"
                  }`}
                >
                  <Icon className="h-4 w-4" />
                  <span className="flex-1 truncate">{item.label}</span>
                  {"badge" in item && typeof item.badge === "number" && item.badge > 0 && (
                    <span className="inline-flex h-5 min-w-5 items-center justify-center rounded-full bg-[var(--primary)] px-1.5 text-[10px] font-semibold text-white">
                      {item.badge}
                    </span>
                  )}
                </Link>
              );
            })}
          </nav>
        </div>

        <div className="border-t border-[var(--border)] pt-4">
          <p className="text-xs font-medium truncate">{user?.full_name}</p>
          <p className="text-xs text-[var(--muted-foreground)] truncate">{user?.email}</p>
          <button
            type="button"
            onClick={async () => {
              await logout();
              router.replace("/login");
            }}
            className="mt-3 flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-xs text-[var(--muted-foreground)] hover:bg-[var(--muted)] cursor-pointer"
          >
            <LogOut className="h-3.5 w-3.5" />
            Cerrar sesión
          </button>
        </div>
      </aside>

      <main className="flex-1 overflow-y-auto p-6 lg:p-8">{children}</main>
    </div>
  );
}
