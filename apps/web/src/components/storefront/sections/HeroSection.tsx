import type { SectionProps } from "./types";

export function HeroSection({ store, displayFontFamily, size }: SectionProps) {
  const { config } = store;
  const compact = size === "compact";
  const large = size === "large";

  return (
    <>
      <section
        className={`relative px-5 text-center bg-cover bg-center ${
          compact ? "pt-2.5 pb-6" : large ? "pt-5 pb-16" : "pt-3 pb-12"
        }`}
        style={{
          backgroundColor: "var(--store-primary)",
          backgroundImage: config.hero.banner_url
            ? `linear-gradient(rgba(0,0,0,0.35), rgba(0,0,0,0.35)), url(${config.hero.banner_url})`
            : undefined,
        }}
      >
        <p className="text-[11px] font-semibold uppercase tracking-widest opacity-80">
          {config.hero.kicker}
        </p>
        <h1
          className={`mt-2 font-bold tracking-tight ${
            compact ? "text-2xl" : large ? "text-4xl sm:text-5xl" : "text-3xl sm:text-4xl"
          }`}
          style={{ color: "var(--store-accent)", fontFamily: displayFontFamily }}
        >
          {config.hero.headline}
        </h1>
        <p className="mt-1.5 text-sm opacity-90">{config.hero.subheadline}</p>
      </section>

      {config.hero.divider_style === "wave" && (
        <svg viewBox="0 0 1440 80" className="-mt-7 block w-full" preserveAspectRatio="none">
          <path d="M0,40 C360,90 1080,-10 1440,45 L1440,80 L0,80 Z" fill={config.colors.bg} />
        </svg>
      )}
    </>
  );
}
