import { redirect } from "next/navigation";
import { cache } from "react";

import { api, apiOrNull, currentOrgSlug } from "@/lib/api/server";
import { localized } from "@/lib/i18n/server";

export type Organization = {
  id: string;
  slug: string;
  name: string;
  description: string | null;
  city: string | null;
  address: string | null;
  timezone: string;
  membersCount: number;
  upcomingEvents: number;
  createdAt: string;
};

export type OrganizationPage = {
  items: Organization[];
  total: number;
  limit: number;
  offset: number;
};

/**
 * Текущая организация. Страницы Step Up (`/hikes`, `/team`, `/admin`)
 * работают внутри неё, а выбирают её в каталоге `/orgs`. Удалённая
 * организация в куке - то же, что невыбранная.
 */
export const getCurrentOrg = cache(async function getCurrentOrg(): Promise<Organization | null> {
  const slug = await currentOrgSlug();
  if (!slug) return null;
  return apiOrNull<Organization>(`/orgs/${encodeURIComponent(slug)}`, { auth: false });
});

/** Для страниц внутри организации: не выбрана - в каталог. */
export async function requireOrg(): Promise<Organization> {
  const org = await getCurrentOrg();
  if (!org) redirect(await localized("/orgs"));
  return org;
}

export async function listOrganizations(query: string, limit: number, offset: number): Promise<OrganizationPage> {
  const params = new URLSearchParams({ limit: String(limit), offset: String(offset) });
  if (query) params.set("q", query);
  return api<OrganizationPage>(`/orgs?${params}`, { auth: false });
}

export async function listMyOrganizations(): Promise<Organization[]> {
  return api<Organization[]>("/me/organizations");
}
