import { Fragment } from "react";
import type { LayoutSection } from "@/types/zerebro";
import { FULL_BLEED_SECTION_IDS, SECTION_REGISTRY, type SectionProps } from "./registry";

interface Props {
  /** Already filtered to visible sections with a registered component. */
  sections: LayoutSection[];
  sectionProps: Omit<SectionProps, "size" | "isFirstVisible">;
}

/**
 * Renders config.layout.sections in order. Shared by the live storefront and the
 * dashboard's phone preview so there is exactly one definition of how sections
 * compose — a preview that re-implemented this separately could drift from what
 * customers actually see.
 *
 * Full-bleed sections (hero, search) render edge to edge with their own background;
 * everything else shares one max-width, padded content column. Reordering can
 * interleave the two kinds, so consecutive boxed sections are grouped into a single
 * wrapper (to keep `space-y-8` working between them), and a new group starts after
 * every full-bleed section.
 */
export function SectionStack({ sections, sectionProps }: Props) {
  const firstVisibleId = sections[0]?.id;

  const groups: { fullBleed: boolean; sections: LayoutSection[] }[] = [];
  for (const section of sections) {
    const fullBleed = FULL_BLEED_SECTION_IDS.has(section.id);
    const last = groups[groups.length - 1];
    if (last && last.fullBleed === fullBleed && !fullBleed) {
      last.sections.push(section);
    } else {
      groups.push({ fullBleed, sections: [section] });
    }
  }

  return (
    <>
      {groups.map((group, i) =>
        group.fullBleed ? (
          <Fragment key={group.sections[0].id}>
            {group.sections.map((s) => {
              const Section = SECTION_REGISTRY[s.id]!;
              return (
                <Section key={s.id} {...sectionProps} size={s.size} isFirstVisible={s.id === firstVisibleId} />
              );
            })}
          </Fragment>
        ) : (
          <div key={`group-${i}`} className="max-w-3xl mx-auto px-4 sm:px-6 pt-4 space-y-8">
            {group.sections.map((s) => {
              const Section = SECTION_REGISTRY[s.id]!;
              return (
                <Section key={s.id} {...sectionProps} size={s.size} isFirstVisible={s.id === firstVisibleId} />
              );
            })}
          </div>
        )
      )}
    </>
  );
}
