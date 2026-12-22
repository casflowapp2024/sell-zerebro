import { Link2, MessageCircle, Music2 } from "lucide-react";
import type { SocialLinks } from "@/types/zerebro";

/** Shared between the public storefront's social section and the maintenance page,
 * so there is one definition of which platforms are supported and how they're shown. */
export const SOCIAL_PLATFORMS: {
  key: keyof SocialLinks;
  label: string;
  icon: typeof MessageCircle;
}[] = [
  { key: "whatsapp", label: "WhatsApp", icon: MessageCircle },
  { key: "instagram", label: "Instagram", icon: Link2 },
  { key: "facebook", label: "Facebook", icon: Link2 },
  { key: "tiktok", label: "TikTok", icon: Music2 },
];
