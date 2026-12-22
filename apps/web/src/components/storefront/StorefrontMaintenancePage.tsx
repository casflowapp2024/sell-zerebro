import { SOCIAL_PLATFORMS } from "@/lib/storefront/social";
import type { StorefrontMaintenanceInfo } from "@/types/zerebro";

interface Props {
  info: StorefrontMaintenanceInfo;
}

export function StorefrontMaintenancePage({ info }: Props) {
  const links = SOCIAL_PLATFORMS.filter((p) => info.social_links[p.key]);

  return (
    <main
      className="min-h-screen flex flex-col items-center justify-center px-6 py-20 text-center"
      style={{ backgroundColor: info.colors.bg, color: info.colors.ink }}
    >
      {info.logo_url && (
        // eslint-disable-next-line @next/next/no-img-element
        <img
          src={info.logo_url}
          alt={info.organization_name}
          className="h-16 w-16 rounded-full object-cover mb-4"
        />
      )}
      <p
        className="text-xs font-semibold uppercase tracking-widest"
        style={{ color: info.colors.accent }}
      >
        {info.organization_name}
      </p>
      <h1 className="mt-2 text-2xl font-bold">Estamos en mantenimiento</h1>
      <p className="mt-2 max-w-md text-sm opacity-75">Vuelve pronto.</p>

      {links.length > 0 && (
        <div className="mt-6 flex flex-wrap justify-center gap-2.5">
          {links.map(({ key, label, icon: Icon }) => (
            <a
              key={key}
              href={info.social_links[key]}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-1.5 rounded-full px-3.5 py-2 text-xs font-semibold"
              style={{ backgroundColor: info.colors.surface }}
            >
              <Icon className="h-3.5 w-3.5" style={{ color: info.colors.accent }} />
              {label}
            </a>
          ))}
        </div>
      )}
    </main>
  );
}
