import { cache } from "react";

import { api, currentOrgSlug, orgPath } from "@/lib/api/server";

export type HikePhoto = {
  id: string;
  url: string;
  thumbUrl: string;
  featured: boolean;
};

/** Альбом события по порядку. Первый снимок - обложка. */
export const listHikePhotos = cache(async function listHikePhotos(hikeId: string): Promise<HikePhoto[]> {
  return api<HikePhoto[]>(`/events/${hikeId}/photos`);
});

/**
 * Обложки для карточек списка: первый снимок каждого события. API уже
 * кладёт обложку в само событие, здесь она собирается одним запросом на все
 * карточки, а не по запросу на каждую.
 */
export const listHikeCovers = cache(async function listHikeCovers(
  hikeIds: string[],
): Promise<Map<string, HikePhoto>> {
  const covers = new Map<string, HikePhoto>();
  if (hikeIds.length === 0) return covers;

  const query = new URLSearchParams();
  for (const id of hikeIds) query.append("id", id);
  const hikes = await api<{ id: string; coverUrl: string | null; coverThumbUrl: string | null }[]>(
    `/events/batch?${query}`,
    { auth: false },
  );
  for (const hike of hikes) {
    if (hike.coverUrl && hike.coverThumbUrl) {
      covers.set(hike.id, { id: hike.id, url: hike.coverUrl, thumbUrl: hike.coverThumbUrl, featured: false });
    }
  }
  return covers;
});

/** Снимки для шапки главной: отмеченные лидерами, а если таких нет - последний. */
export const listHeroPhotos = cache(async function listHeroPhotos(): Promise<HikePhoto[]> {
  const org = await currentOrgSlug();
  if (!org) return [];
  return api<HikePhoto[]>(orgPath(org, "/photos/hero"), { auth: false });
});

/** Последние снимки прошедших событий организации - галерея на главной. */
export const listRecentPhotos = cache(async function listRecentPhotos(): Promise<HikePhoto[]> {
  const org = await currentOrgSlug();
  if (!org) return [];
  return api<HikePhoto[]>(orgPath(org, "/photos/recent"), { auth: false });
});
