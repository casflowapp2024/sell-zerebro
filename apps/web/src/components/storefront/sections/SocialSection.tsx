import { SOCIAL_PLATFORMS } from "@/lib/storefront/social";
import type { SectionProps } from "./types";

export function SocialSection({ store }: SectionProps) {
  const links = store.config.social_links;
  const active = SOCIAL_PLATFORMS.filter((p) => links[p.key]);
  if (active.length === 0) return null;

  return (
    <section>
      <h2 className="text-sm font-bold mb-3 opacity-80">Síguenos</h2>
      <div className="flex flex-wrap gap-2.5">
        {active.map(({ key, label, icon: Icon }) => (
          <a
            key={key}
            href={links[key]}
            target="_blank"
            rel="noopener noreferrer"
            className="inline-flex items-center gap-1.5 rounded-full px-3.5 py-2 text-xs font-semibold"
            style={{ backgroundColor: "var(--store-surface)" }}
          >
            <Icon className="h-3.5 w-3.5" style={{ color: "var(--store-accent)" }} />
            {label}
          </a>
        ))}
      </div>
    </section>
  );
}
