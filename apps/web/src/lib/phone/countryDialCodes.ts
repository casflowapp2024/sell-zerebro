export interface CountryDialOption {
  iso: string;
  name: string;
  dialCode: string; // digits without "+"
}

export const COUNTRY_DIAL_OPTIONS: CountryDialOption[] = [
  { iso: "CO", name: "Colombia", dialCode: "57" },
  { iso: "MX", name: "México", dialCode: "52" },
  { iso: "US", name: "Estados Unidos", dialCode: "1" },
  { iso: "ES", name: "España", dialCode: "34" },
  { iso: "AR", name: "Argentina", dialCode: "54" },
  { iso: "CL", name: "Chile", dialCode: "56" },
  { iso: "PE", name: "Perú", dialCode: "51" },
  { iso: "EC", name: "Ecuador", dialCode: "593" },
  { iso: "VE", name: "Venezuela", dialCode: "58" },
  { iso: "PA", name: "Panamá", dialCode: "507" },
  { iso: "CR", name: "Costa Rica", dialCode: "506" },
  { iso: "GT", name: "Guatemala", dialCode: "502" },
  { iso: "SV", name: "El Salvador", dialCode: "503" },
  { iso: "HN", name: "Honduras", dialCode: "504" },
  { iso: "NI", name: "Nicaragua", dialCode: "505" },
  { iso: "BO", name: "Bolivia", dialCode: "591" },
  { iso: "PY", name: "Paraguay", dialCode: "595" },
  { iso: "UY", name: "Uruguay", dialCode: "598" },
  { iso: "BR", name: "Brasil", dialCode: "55" },
  { iso: "DO", name: "Rep. Dominicana", dialCode: "1" },
];

const TIMEZONE_TO_ISO: Record<string, string> = {
  "America/Bogota": "CO",
  "America/Mexico_City": "MX",
  "America/Monterrey": "MX",
  "America/Cancun": "MX",
  "America/Tijuana": "MX",
  "America/New_York": "US",
  "America/Chicago": "US",
  "America/Denver": "US",
  "America/Los_Angeles": "US",
  "Europe/Madrid": "ES",
  "America/Argentina/Buenos_Aires": "AR",
  "America/Buenos_Aires": "AR",
  "America/Santiago": "CL",
  "America/Lima": "PE",
  "America/Guayaquil": "EC",
  "America/Caracas": "VE",
  "America/Panama": "PA",
  "America/Costa_Rica": "CR",
  "America/Guatemala": "GT",
  "America/El_Salvador": "SV",
  "America/Tegucigalpa": "HN",
  "America/Managua": "NI",
  "America/La_Paz": "BO",
  "America/Asuncion": "PY",
  "America/Montevideo": "UY",
  "America/Sao_Paulo": "BR",
  "America/Santo_Domingo": "DO",
};

export function detectDefaultCountryISO(fallbackTimezone?: string): string {
  try {
    const browserTz = Intl.DateTimeFormat().resolvedOptions().timeZone;
    if (browserTz && TIMEZONE_TO_ISO[browserTz]) {
      return TIMEZONE_TO_ISO[browserTz];
    }
  } catch {
    // ignore Intl errors
  }
  if (fallbackTimezone && TIMEZONE_TO_ISO[fallbackTimezone]) {
    return TIMEZONE_TO_ISO[fallbackTimezone];
  }
  return "CO";
}

export function getDialCodeForISO(iso: string): string {
  return COUNTRY_DIAL_OPTIONS.find((c) => c.iso === iso)?.dialCode ?? "57";
}

/** Splits an existing E.164 phone (e.g. "+573114917158") into country ISO and local digits. */
export function splitPhoneWithDialCode(
  rawPhone: string,
  defaultISO: string
): { iso: string; localNumber: string } {
  const trimmed = rawPhone.trim();
  if (!trimmed) {
    return { iso: defaultISO, localNumber: "" };
  }
  if (trimmed.startsWith("+")) {
    const digits = trimmed.replace(/\D/g, "");
    // Sort by longest dialCode first so "593" matches before "5".
    const sorted = [...COUNTRY_DIAL_OPTIONS].sort(
      (a, b) => b.dialCode.length - a.dialCode.length
    );
    for (const opt of sorted) {
      if (digits.startsWith(opt.dialCode)) {
        return {
          iso: opt.iso,
          localNumber: digits.slice(opt.dialCode.length),
        };
      }
    }
  }
  return { iso: defaultISO, localNumber: trimmed.replace(/\D/g, "") };
}

export function buildE164Phone(iso: string, localInput: string): string {
  const localDigits = localInput.replace(/\D/g, "");
  if (!localDigits) return "";
  const dialCode = getDialCodeForISO(iso);
  return `+${dialCode}${localDigits}`;
}
