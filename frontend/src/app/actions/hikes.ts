"use server";

import { updateTag } from "next/cache";
import { redirect } from "next/navigation";

import { ForbiddenError, requireStaff } from "@/lib/auth-guards";
import { LANDING_STATS_TAG } from "@/lib/cache-tags";
import { dbErrorMessage } from "@/lib/db-errors";
import { clubLocalToUtcIso } from "@/lib/hikes/datetime";
import { hikeSlugForRevalidate } from "@/lib/hikes/queries";
import {
  collectFieldErrors,
  hikeInputSchemaFor,
  type FieldErrors,
} from "@/lib/hikes/validation";
import { ApiError, api, currentOrgSlug, orgPath } from "@/lib/api/server";
import { parseRoutePoint } from "@/lib/weather/coords";
import { actionText, getLocale, localized, revalidateLocalized } from "@/lib/i18n/server";

export type HikeFormState = {
  errors?: FieldErrors;
  message?: string;
};

function refreshHikeViews(slug?: string) {
  revalidateLocalized("/hikes");
  revalidateLocalized("/admin/hikes");
  if (slug) revalidateLocalized(`/hikes/${slug}`);
  // Публикация, отмена и правка набора высоты меняют цифры на лендинге, а они
  // живут в своём кэше, общем на всех гостей разом.
  updateTag(LANDING_STATS_TAG);
}

/**
 * Создание и редактирование похода.
 *
 * Одно действие на оба случая: поля и проверки совпадают полностью, а два
 * почти одинаковых обработчика разъезжаются при первой же правке формы.
 */
export async function saveHike(
  hikeId: string | null,
  _prevState: HikeFormState,
  formData: FormData,
): Promise<HikeFormState> {
  try {
    await requireStaff();
  } catch (error) {
    if (error instanceof ForbiddenError) return { message: error.message };
    throw error;
  }

  const parsed = hikeInputSchemaFor(await getLocale()).safeParse(Object.fromEntries(formData));
  if (!parsed.success) {
    return {
      errors: collectFieldErrors(parsed.error),
      message: (await actionText()).checkFields,
    };
  }
  const input = parsed.data;

  const startsAt = clubLocalToUtcIso(input.startsAtLocal);
  // Разбор второй раз: схема уже проверила, что строка разбирается, но
  // отдала её сырой — так ошибка достаётся форме привязанной к полю.
  const routePoint = input.routePoint ? parseRoutePoint(input.routePoint) : null;

  const body = {
    title: input.title,
    type: "hike",
    routeName: input.routeName,
    summary: input.summary,
    description: input.description,
    category: input.category,
    distanceKm: input.distanceKm,
    elevationGainM: input.elevationGainM,
    durationHours: input.durationHours,
    startsAt,
    meetingPoint: input.meetingPoint,
    meetingPointUrl: input.meetingPointUrl,
    registrationOpensAt: input.registrationOpensAtLocal
      ? clubLocalToUtcIso(input.registrationOpensAtLocal)
      : null,
    registrationClosesAt: input.registrationClosesAtLocal
      ? clubLocalToUtcIso(input.registrationClosesAtLocal)
      : null,
    routeLat: routePoint?.lat ?? null,
    routeLon: routePoint?.lon ?? null,
    routeAltitudeM: routePoint ? input.routeAltitudeM : null,
    capacity: input.capacity,
    openToNewcomers: input.openToNewcomers,
    costAmount: input.costAmount,
    costNote: input.costNote,
  };

  let saved: { id: string; slug: string };
  try {
    if (hikeId) {
      saved = await api(`/events/${hikeId}`, { method: "PUT", body });
    } else {
      const org = await currentOrgSlug();
      if (!org) return { message: (await actionText()).chooseOrg };
      saved = await api(orgPath(org, "/events"), { method: "POST", body });
    }
  } catch (error) {
    if (error instanceof ApiError && error.code === "VALIDATION_ERROR") {
      return { errors: error.fields, message: (await actionText()).checkFields };
    }
    console.error("Не удалось сохранить поход", error);
    return { message: dbErrorMessage(error, await getLocale()) };
  }

  refreshHikeViews(saved.slug);
  revalidateLocalized(`/admin/hikes/${saved.id}`);
  redirect(await localized(`/admin/hikes/${saved.id}`));
}

async function setStatus(
  hikeId: string,
  action: "publish" | "unpublish" | "cancel",
  body?: unknown,
): Promise<{ message?: string }> {
  try {
    await api(`/events/${hikeId}/${action}`, { method: "POST", body: body ?? {} });
  } catch (error) {
    if (error instanceof ApiError && error.code === "STATUS_CHANGED") {
      return { message: (await actionText()).statusChanged };
    }
    return { message: dbErrorMessage(error, await getLocale()) };
  }

  const slug = await hikeSlugForRevalidate(hikeId);
  refreshHikeViews(slug ?? undefined);
  revalidateLocalized(`/admin/hikes/${hikeId}`);
  return {};
}

export async function publishHike(hikeId: string) {
  return setStatus(hikeId, "publish");
}

export async function unpublishHike(hikeId: string) {
  return setStatus(hikeId, "unpublish");
}

export async function cancelHike(hikeId: string, reason: string) {
  return setStatus(hikeId, "cancel", { reason: reason.trim() });
}

/**
 * Удалить черновик. Только черновик без записей и снимков: на
 * опубликованное могли записаться, и стереть чужую запись молча нельзя.
 */
export async function deleteDraftHike(hikeId: string): Promise<{ message?: string }> {
  try {
    await api(`/events/${hikeId}`, { method: "DELETE" });
  } catch (error) {
    console.error("Не удалось удалить черновик", error);
    return { message: dbErrorMessage(error, await getLocale()) };
  }

  refreshHikeViews();
  redirect(await localized("/admin/hikes"));
}
