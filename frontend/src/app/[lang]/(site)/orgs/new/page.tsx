import type { Metadata } from "next";
import { redirect } from "next/navigation";

import { getDictionary } from "@/lib/i18n/dictionary";
import { getLocale, localized } from "@/lib/i18n/server";
import { getCurrentProfile } from "@/lib/profile";

import { NewOrgForm } from "./new-org-form";

export async function generateMetadata(): Promise<Metadata> {
  const t = getDictionary(await getLocale()).orgs;
  return { title: t.newTitle };
}

export default async function NewOrganizationPage() {
  const [profile, locale] = await Promise.all([getCurrentProfile(), getLocale()]);
  if (!profile) redirect(await localized("/login?next=/orgs/new"));
  const t = getDictionary(locale).orgs;

  return (
    <main className="mx-auto w-full max-w-xl px-6 py-10">
      <h1 className="text-3xl font-bold">{t.newTitle}</h1>
      <p className="mt-3 text-fg-muted">{t.newLead}</p>
      <NewOrgForm t={t} />
    </main>
  );
}
