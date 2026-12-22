import { FaFacebook, FaInstagram, FaTiktok, FaWhatsapp } from "react-icons/fa6";
import type { IconType } from "react-icons";
import type { SocialLinks } from "@/types/zerebro";

/** Shared between the public storefront's social section and the maintenance page,
 * so there is one definition of which platforms are supported and how they're shown.
 * Real brand marks (not lucide-react, which deliberately excludes logos) so they're
 * instantly recognizable rather than generic placeholder icons. */
export const SOCIAL_PLATFORMS: {
  key: keyof SocialLinks;
  label: string;
  icon: IconType;
}[] = [
  { key: "whatsapp", label: "WhatsApp", icon: FaWhatsapp },
  { key: "instagram", label: "Instagram", icon: FaInstagram },
  { key: "facebook", label: "Facebook", icon: FaFacebook },
  { key: "tiktok", label: "TikTok", icon: FaTiktok },
];
