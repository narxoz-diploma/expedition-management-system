"use server";


import { dbErrorCode, dbErrorMessage } from "@/lib/db-errors";
import { hikeSlugForRevalidate } from "@/lib/hikes/queries";
import type { RegistrationStatus } from "@/lib/hikes/registration";
import { api } from "@/lib/api/server";
import { getLocale, revalidateLocalized } from "@/lib/i18n/server";

export type RegistrationResult = {
  ok: boolean;
  status?: RegistrationStatus;
  waitlistPos?: number | null;
  message?: string;
  /** Профиль не заполнен — интерфейс должен отправить человека дозаполнять. */
  needsProfile?: boolean;
};

/**
 * Запись в поход.
 *
 * Только через register_for_hike(): функция блокирует строку похода и потому
 * переживает сто одновременных нажатий без перебора мест. Прямая вставка в
 * registrations закрыта политиками RLS намеренно — обходить нельзя.
 */
export async function registerForHike(hikeId: string): Promise<RegistrationResult> {
  let placement: { status: RegistrationStatus; waitlistPos: number | null };
  try {
    placement = await api(`/events/${hikeId}/registration`, { method: "POST" });
  } catch (error) {
    const code = dbErrorCode(error);
    if (code === "UNKNOWN") {
      console.error("Запись на событие вернула неизвестную ошибку", error);
    }
    return {
      ok: false,
      message: dbErrorMessage(error, await getLocale()),
      needsProfile: code === "PROFILE_INCOMPLETE",
    };
  }

  await refresh(hikeId);
  return { ok: true, status: placement.status, waitlistPos: placement.waitlistPos };
}

export async function cancelMyRegistration(hikeId: string): Promise<RegistrationResult> {
  try {
    await api(`/events/${hikeId}/registration`, { method: "DELETE" });
  } catch (error) {
    return { ok: false, message: dbErrorMessage(error, await getLocale()) };
  }

  await refresh(hikeId);
  return { ok: true };
}

async function refresh(hikeId: string) {
  const slug = await hikeSlugForRevalidate(hikeId);
  if (slug) revalidateLocalized(`/hikes/${slug}`);
  revalidateLocalized("/hikes");
  revalidateLocalized("/profile");
}
