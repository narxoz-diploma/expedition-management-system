"use server";

import { cookies } from "next/headers";
import { redirect } from "next/navigation";

import { ApiError, api, currentOrgSlug, orgPath } from "@/lib/api/server";
import { orgCookie } from "@/lib/api/session";
import { dbErrorMessage } from "@/lib/db-errors";
import { getDictionary } from "@/lib/i18n/dictionary";
import { actionText, getLocale, localized, revalidateLocalized } from "@/lib/i18n/server";
import { orgInputSchemaFor } from "@/lib/org-validation";

export type OrgFormState = {
  errors?: Partial<Record<"name" | "city" | "address" | "description", string>>;
  message?: string;
};

/** Сделать организацию текущей: страницы Step Up дальше работают внутри неё. */
export async function selectOrganization(slug: string) {
  const exists = await api<{ slug: string }>(orgPath(slug), { auth: false }).catch(() => null);
  if (!exists) redirect(await localized("/orgs"));

  const cookie = orgCookie(exists.slug);
  (await cookies()).set(cookie.name, cookie.value, cookie.options);
  revalidateLocalized("/", "layout");
  redirect(await localized("/"));
}

/**
 * Создать организацию. Создатель становится её админом, и она сразу
 * становится текущей - следующий шаг после создания всегда «завести событие».
 */
export async function createOrganization(_prev: OrgFormState, formData: FormData): Promise<OrgFormState> {
  const locale = await getLocale();
  const t = getDictionary(locale).orgs;

  const parsed = orgInputSchemaFor(locale).safeParse(Object.fromEntries(formData));
  if (!parsed.success) {
    const errors: OrgFormState["errors"] = {};
    for (const issue of parsed.error.issues) {
      const key = issue.path[0] as keyof NonNullable<OrgFormState["errors"]>;
      errors[key] ??= issue.message;
    }
    return { errors, message: t.checkFields };
  }

  let created: { slug: string };
  try {
    created = await api("/orgs", { method: "POST", body: parsed.data });
  } catch (error) {
    if (error instanceof ApiError && error.code === "VALIDATION_ERROR") {
      const errors: OrgFormState["errors"] = {};
      if (error.fields.name) errors.name = error.fields.name;
      if (error.fields.address) errors.address = error.fields.address;
      return { errors, message: t.checkFields };
    }
    if (error instanceof ApiError && error.status === 401) return { message: t.signInFirst };
    console.error("Не удалось создать организацию", error);
    return { message: dbErrorMessage(error, locale) };
  }

  const cookie = orgCookie(created.slug);
  (await cookies()).set(cookie.name, cookie.value, cookie.options);
  revalidateLocalized("/", "layout");
  redirect(await localized("/admin"));
}

export type MemberRoleResult = { ok: boolean; message?: string };

/** Роль человека в текущей организации. Назначает только админ - проверяет бэкэнд. */
export async function setMemberRole(userId: string, role: "participant" | "leader" | "admin"): Promise<MemberRoleResult> {
  const org = await currentOrgSlug();
  if (!org) return { ok: false, message: (await actionText()).chooseOrg };
  try {
    await api(orgPath(org, `/members/${userId}/role`), { method: "PUT", body: { role } });
  } catch (error) {
    if (error instanceof ApiError && error.code === "LAST_ADMIN") {
      return { ok: false, message: (await actionText()).lastOrgAdmin };
    }
    return { ok: false, message: dbErrorMessage(error, await getLocale()) };
  }
  revalidateLocalized("/admin/members");
  revalidateLocalized("/team");
  return { ok: true };
}

/** Админ платформы меняет роль пользователя на платформе. */
export async function setPlatformRole(userId: string, role: "user" | "admin"): Promise<MemberRoleResult> {
  try {
    await api(`/admin/users/${userId}/role`, { method: "PUT", body: { role } });
  } catch (error) {
    if (error instanceof ApiError && error.code === "LAST_ADMIN") {
      return { ok: false, message: (await actionText()).lastPlatformAdmin };
    }
    return { ok: false, message: dbErrorMessage(error, await getLocale()) };
  }
  revalidateLocalized("/admin/users");
  return { ok: true };
}

/** Убрать человека из текущей организации. Последнего админа нельзя - проверяет бэкэнд. */
export async function removeMember(userId: string): Promise<MemberRoleResult> {
  const org = await currentOrgSlug();
  if (!org) return { ok: false, message: (await actionText()).chooseOrg };
  try {
    await api(orgPath(org, `/members/${userId}`), { method: "DELETE" });
  } catch (error) {
    if (error instanceof ApiError && error.code === "LAST_ADMIN") {
      return { ok: false, message: (await actionText()).lastOrgAdmin };
    }
    return { ok: false, message: dbErrorMessage(error, await getLocale()) };
  }
  revalidateLocalized("/admin/data");
  revalidateLocalized("/admin/members");
  return { ok: true };
}
