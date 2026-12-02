"use server";

import { updateTag } from "next/cache";

import { ApiError, api } from "@/lib/api/server";
import { LANDING_PHOTOS_TAG } from "@/lib/cache-tags";
import { dbErrorMessage } from "@/lib/db-errors";
import { hikeSlugForRevalidate } from "@/lib/hikes/queries";
import { actionText, getLocale, revalidateLocalized } from "@/lib/i18n/server";

/**
 * Снимки событий. Права проверяет бэкэнд: снимки добавляет и убирает лидер
 * события, файл проверяется по содержимому, а не по имени.
 */

export type PhotoActionState = { message?: string; ok?: boolean };

async function message(error: unknown): Promise<string> {
  return error instanceof ApiError ? dbErrorMessage(error, await getLocale()) : (await actionText()).tryAgain;
}

/** Один снимок с превью. Строку в альбоме бэкэнд пишет сам вместе с файлом. */
export async function uploadHikePhotoFile(
  hikeId: string,
  form: FormData,
): Promise<{ id?: string; message?: string }> {
  try {
    const photo = await api<{ id: string }>(`/events/${hikeId}/photos`, { method: "POST", form });
    return { id: photo.id };
  } catch (error) {
    console.error("Не удалось загрузить снимок", error);
    return { message: await message(error) };
  }
}

/**
 * Снимки уже записаны при загрузке - здесь остаётся обновить страницы.
 * Имя и сигнатура прежние, чтобы редактор альбома не менялся.
 */
export async function addHikePhotos(hikeId: string, photos: { id: string }[]): Promise<PhotoActionState> {
  if (photos.length === 0) return { ok: true };
  await refreshPhotoViews(hikeId);
  return { ok: true };
}

export async function deleteHikePhoto(photoId: string, hikeId?: string): Promise<PhotoActionState> {
  try {
    await api(`/photos/${photoId}`, { method: "DELETE" });
  } catch (error) {
    return { message: await message(error) };
  }
  await refreshPhotoViews(hikeId);
  return { ok: true };
}

export async function reorderHikePhotos(hikeId: string, photoIds: string[]): Promise<PhotoActionState> {
  try {
    await api(`/events/${hikeId}/photos/order`, { method: "PUT", body: { ids: photoIds } });
  } catch (error) {
    return { message: await message(error) };
  }
  await refreshPhotoViews(hikeId);
  return { ok: true };
}

export async function setPhotoFeatured(photoId: string, featured: boolean, hikeId?: string): Promise<PhotoActionState> {
  try {
    await api(`/photos/${photoId}/featured`, { method: "PUT", body: { featured } });
  } catch (error) {
    return { message: await message(error) };
  }
  await refreshPhotoViews(hikeId);
  return { ok: true };
}

/** Аватар уходит на бэкэнд целиком, старый файл тот удаляет сам. */
export async function uploadAvatarFile(form: FormData): Promise<{ url?: string; message?: string }> {
  try {
    const result = await api<{ avatarUrl: string }>("/me/avatar", { method: "PUT", form });
    revalidateLocalized("/profile");
    revalidateLocalized("/");
    return { url: result.avatarUrl };
  } catch (error) {
    console.error("Не удалось загрузить аватар", error);
    return { message: await message(error) };
  }
}

async function refreshPhotoViews(hikeId?: string) {
  const slug = hikeId ? await hikeSlugForRevalidate(hikeId) : null;
  if (slug) revalidateLocalized(`/hikes/${slug}`);
  if (hikeId) revalidateLocalized(`/admin/hikes/${hikeId}`);
  revalidateLocalized("/hikes");
  revalidateLocalized("/");
  updateTag(LANDING_PHOTOS_TAG);
}
