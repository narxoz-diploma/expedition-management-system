"use server";

import { updateTag } from "next/cache";

import { api, currentOrgSlug, orgPath } from "@/lib/api/server";
import { WAIVER_FORMS_TAG } from "@/lib/cache-tags";
import { dbErrorMessage } from "@/lib/db-errors";
import type { WaiverKind } from "@/lib/hikes/waiver";
import { actionText, getLocale, revalidateLocalized } from "@/lib/i18n/server";

export type WaiverActionState = { message?: string; ok?: boolean };

/**
 * Бланк расписки организации. Файл уходит на бэкэнд, тот проверяет его по
 * содержимому, кладёт в хранилище и убирает прежний бланк этого вида.
 */
export async function uploadWaiverForm(kind: WaiverKind, form: FormData): Promise<WaiverActionState> {
  const org = await currentOrgSlug();
  if (!org) return { message: (await actionText()).chooseOrg };
  try {
    await api(orgPath(org, `/waivers/${kind}`), { method: "PUT", form });
  } catch (error) {
    console.error("Не удалось загрузить бланк расписки", error);
    return { message: dbErrorMessage(error, await getLocale()) };
  }
  refresh();
  return { ok: true };
}

export async function removeWaiverForm(kind: WaiverKind): Promise<WaiverActionState> {
  const org = await currentOrgSlug();
  if (!org) return { message: (await actionText()).chooseOrg };
  try {
    await api(orgPath(org, `/waivers/${kind}`), { method: "DELETE" });
  } catch (error) {
    console.error("Не удалось убрать бланк расписки", error);
    return { message: (await actionText()).waiverRemoveFailed };
  }
  refresh();
  return { ok: true };
}

function refresh() {
  updateTag(WAIVER_FORMS_TAG);
  revalidateLocalized("/admin/waivers");
}
