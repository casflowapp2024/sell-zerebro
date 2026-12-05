import { NextRequest, NextResponse } from "next/server";

const ROOT_DOMAIN = (process.env.NEXT_PUBLIC_ROOT_DOMAIN ?? "zerebro.com").toLowerCase();
const API_URL = process.env.API_URL ?? "http://localhost:8080";
const INTERNAL_SECRET = process.env.INTERNAL_API_SECRET ?? "";
const RESERVED_SUBDOMAINS = new Set(["www", "app", "api", "cdn", "shops"]);

// Simple 60s in-memory cache for custom domain -> store slug resolution
const domainCache = new Map<string, { slug: string | null; expiresAt: number }>();

function stripPort(host: string): string {
  return host.split(":")[0].toLowerCase().trim();
}

async function resolveCustomDomainSlug(host: string): Promise<string | null> {
  const now = Date.now();
  const cached = domainCache.get(host);
  if (cached && cached.expiresAt > now) {
    return cached.slug;
  }

  try {
    const res = await fetch(
      `${API_URL}/internal/domains/resolve?host=${encodeURIComponent(host)}`,
      {
        headers: { "X-Internal-Secret": INTERNAL_SECRET },
        cache: "no-store",
      }
    );
    if (!res.ok) {
      domainCache.set(host, { slug: null, expiresAt: now + 30_000 });
      return null;
    }
    const body = (await res.json()) as { success?: boolean; data?: { slug?: string } };
    const slug = body.success && body.data?.slug ? body.data.slug : null;
    domainCache.set(host, { slug, expiresAt: now + 60_000 });
    return slug;
  } catch {
    return null;
  }
}

export async function proxy(request: NextRequest) {
  const { pathname } = request.nextUrl;

  if (
    pathname.startsWith("/_next") ||
    pathname.startsWith("/api") ||
    pathname.startsWith("/favicon.ico") ||
    pathname.includes(".")
  ) {
    return NextResponse.next();
  }

  const rawHost =
    request.headers.get("x-forwarded-host") ?? request.headers.get("host") ?? "";
  const host = stripPort(rawHost);

  if (
    host === "localhost" ||
    host === "127.0.0.1" ||
    host === ROOT_DOMAIN ||
    host === `www.${ROOT_DOMAIN}` ||
    host === `app.${ROOT_DOMAIN}`
  ) {
    return NextResponse.next();
  }

  // Subdomain storefront: {slug}.zerebro.com -> /store/{slug}{pathname}
  if (host.endsWith(`.${ROOT_DOMAIN}`)) {
    const subdomain = host.slice(0, -(ROOT_DOMAIN.length + 1));
    if (subdomain && !RESERVED_SUBDOMAINS.has(subdomain)) {
      const url = request.nextUrl.clone();
      url.pathname = `/store/${subdomain}${pathname === "/" ? "" : pathname}`;
      return NextResponse.rewrite(url);
    }
    return NextResponse.next();
  }

  // Custom domain storefront: resolve host -> slug via internal API
  const resolvedSlug = await resolveCustomDomainSlug(host);
  if (resolvedSlug) {
    const url = request.nextUrl.clone();
    url.pathname = `/store/${resolvedSlug}${pathname === "/" ? "" : pathname}`;
    return NextResponse.rewrite(url);
  }

  return NextResponse.next();
}

export const config = {
  matcher: ["/((?!_next/static|_next/image|favicon.ico).*)"],
};
