"use server";

import { cookies } from "next/headers";

import { api } from "@/lib/api/server";
import { clearedSessionCookies } from "@/lib/api/session";
import { dbErrorCode, dbErrorMessage } from "@/lib/db-errors";
import { getDictionary } from "@/lib/i18n/dictionary";
import { getLocale, revalidateLocalized } from "@/lib/i18n/server";
import { getCurrentProfile } from "@/lib/profile";

export type DeleteResult = { ok: boolean; message?: string };

/**
 * Удалить свой аккаунт. Стираем, а не обезличиваем: профиль, контакты,
 * снаряжение, записи. Будущие места бэкэнд отдаёт очереди.
 */
export async function deleteMyAccount(): Promise<DeleteResult> {
  const locale = await getLocale();
  const t = getDictionary(locale).profileActions;
  if (!(await getCurrentProfile())) return { ok: false, message: t.needSignIn };

  try {
    await api("/me", { method: "DELETE" });
  } catch (error) {
    if (dbErrorCode(error) === "LEADS_FUTURE_HIKE") {
      return { ok: false, message: t.leadsFutureDelete };
    }
    return { ok: false, message: dbErrorMessage(error, locale) };
  }

  const jar = await cookies();
  for (const cookie of clearedSessionCookies()) jar.set(cookie.name, cookie.value, cookie.options);
  return { ok: true };
}

/** Удалить чужой аккаунт может только админ платформы - это проверяет бэкэнд. */
export async function deleteAccountByAdmin(userId: string): Promise<DeleteResult> {
  try {
    await api(`/admin/users/${userId}`, { method: "DELETE" });
  } catch (error) {
    return { ok: false, message: dbErrorMessage(error, await getLocale()) };
  }
  revalidateLocalized("/admin/data");
  revalidateLocalized("/admin/users");
  return { ok: true };
}

/** Отвечает ли человек за будущее событие: такого удалить нельзя, пока не передаст. */
export async function iLeadFutureHike(): Promise<boolean> {
  const profile = await getCurrentProfile();
  if (!profile) return false;
  const mine = await api<{ hike: { leaderId: string; startsAt: string; status: string } }[]>("/me/events");
  const now = Date.now();
  return mine.some(
    ({ hike }) => hike.leaderId === profile.id && hike.status !== "cancelled" && new Date(hike.startsAt).getTime() > now,
  );
}
