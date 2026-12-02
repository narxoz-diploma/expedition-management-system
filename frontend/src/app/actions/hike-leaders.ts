"use server";


import { requireStaff } from "@/lib/auth-guards";
import { dbErrorMessage } from "@/lib/db-errors";
import { hikeSlugForRevalidate } from "@/lib/hikes/queries";
import { api } from "@/lib/api/server";
import { actionText, getLocale, revalidateLocalized } from "@/lib/i18n/server";

export type LeaderActionResult = { ok: boolean; message?: string };

async function message(error: unknown): Promise<string> {
  const texts: Record<string, string> = (await actionText()).leaders;
  const raw = String(
    typeof error === "object" && error && "message" in error
      ? (error as { message: unknown }).message
      : error,
  );
  for (const [code, text] of Object.entries(texts)) {
    if (raw.includes(code)) return text;
  }
  return dbErrorMessage(error, await getLocale());
}

export async function addHikeLeader(
  hikeId: string,
  userId: string,
): Promise<LeaderActionResult> {
  await requireStaff();

  try {
    await api(`/events/${hikeId}/leaders`, { method: "POST", body: { userId } });
  } catch (error) {
    return { ok: false, message: await message(error) };
  }

  await refresh(hikeId);
  return { ok: true };
}

export async function removeHikeLeader(
  hikeId: string,
  userId: string,
): Promise<LeaderActionResult> {
  await requireStaff();

  try {
    await api(`/events/${hikeId}/leaders/${userId}`, { method: "DELETE" });
  } catch (error) {
    return { ok: false, message: await message(error) };
  }

  await refresh(hikeId);
  return { ok: true };
}

/**
 * Передача ответственности за поход.
 *
 * Отдельно от смены состава: состав — это кто идёт, ответственность — с кого
 * спрос. Проверку прав делает сама функция БД, и не только она: смену
 * `leader_id` стережёт триггер, потому что править поход вправе любой из
 * состава, а anon key лежит в клиентском бандле.
 */
export async function transferHikeResponsibility(
  hikeId: string,
  userId: string,
): Promise<LeaderActionResult> {
  await requireStaff();

  try {
    await api(`/events/${hikeId}/transfer`, { method: "POST", body: { userId } });
  } catch (error) {
    return { ok: false, message: await message(error) };
  }

  await refresh(hikeId);
  // Список походов показывает ответственного — он там тоже устарел.
  revalidateLocalized("/admin/hikes");
  return { ok: true };
}

async function refresh(hikeId: string) {
  const slug = await hikeSlugForRevalidate(hikeId);
  if (slug) revalidateLocalized(`/hikes/${slug}`);
  revalidateLocalized(`/admin/hikes/${hikeId}/edit`);
}
