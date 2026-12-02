import type { Metadata } from "next";
import { redirect } from "next/navigation";

import { getDictionary } from "@/lib/i18n/dictionary";
import { localizeHref } from "@/lib/i18n/locales";
import { getLocale } from "@/lib/i18n/server";
import { getCurrentProfile } from "@/lib/profile";

import { LoginForm } from "./login-form";

export async function generateMetadata(): Promise<Metadata> {
  const t = getDictionary(await getLocale()).login;
  return { title: t.metaTitle, robots: { index: false } };
}

export default async function LoginPage({
  searchParams,
}: {
  searchParams: Promise<{ next?: string; mode?: string }>;
}) {
  const [profile, locale] = await Promise.all([getCurrentProfile(), getLocale()]);
  if (profile) redirect(localizeHref("/", locale));

  const params = await searchParams;
  const dictionary = getDictionary(locale);
  const next = params.next?.startsWith("/") && !params.next.startsWith("//") ? params.next : "/";

  return (
    <LoginForm
      mode={params.mode === "register" ? "register" : "login"}
      next={next}
      t={dictionary.auth}
      locale={locale}
      languageLabel={dictionary.header.language}
    />
  );
}
