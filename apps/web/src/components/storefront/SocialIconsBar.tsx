import { SOCIAL_PLATFORMS } from "@/lib/storefront/social";
import type { SocialLinks } from "@/types/zerebro";

interface Props {
  socialLinks: SocialLinks;
}

/**
 * Renders directly under the sticky header, above every configurable layout
 * section — so the social links stay visible the moment the page loads, before any
 * scrolling, regardless of where the owner positioned the labeled "Síguenos" section
 * further down the page.
 */
export function SocialIconsBar({ socialLinks }: Props) {
  const active = SOCIAL_PLATFORMS.filter((p) => socialLinks[p.key]);
  if (active.length === 0) return null;

  return (
    <div
      className="flex items-center justify-center gap-2 px-5 py-2"
      style={{ backgroundColor: "var(--store-surface)" }}
    >
      {active.map(({ key, label, icon: Icon }) => (
        <a
          key={key}
          href={socialLinks[key]}
          target="_blank"
          rel="noopener noreferrer"
          aria-label={label}
          title={label}
          className="flex h-8 w-8 items-center justify-center rounded-full transition hover:opacity-80"
          style={{ backgroundColor: "var(--store-accent)" }}
        >
          <Icon className="h-4 w-4 text-white" />
        </a>
      ))}
    </div>
  );
}
