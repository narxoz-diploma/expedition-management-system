import { cache } from "react";

import { api, apiOrNull, currentOrgSlug, orgPath } from "@/lib/api/server";

import type { Hike } from "./types.ts";

/**
 * События текущей организации. Без выбранной организации списков нет:
 * страницы внутри неё сами уводят в каталог через requireOrg().
 */
async function listForOrg(scope: "upcoming" | "past" | "all"): Promise<Hike[]> {
  const org = await currentOrgSlug();
  if (!org) return [];
  return api<Hike[]>(orgPath(org, `/events?scope=${scope}`));
}

/** Ближайшие опубликованные события. */
export const listUpcomingHikes = cache(async function listUpcomingHikes(): Promise<Hike[]> {
  return listForOrg("upcoming");
});

/** Прошедшие события - они работают как портфолио организации. */
export const listPastHikes = cache(async function listPastHikes(): Promise<Hike[]> {
  return listForOrg("past");
});

/**
 * Событие по адресу. `null` - события нет; упавший запрос кидает
 * исключение.
 *
 * Разница не формальная: если обе беды возвращают `null`, страница на
 * `null` зовёт `notFound()`, и во время сбоя живое событие показывает
 * «Такого похода нет». Ошибка доходит до `error.tsx`, где написано «что-то
 * сломалось» и есть кнопка «Попробовать снова».
 */
export const getHikeBySlug = cache(async function getHikeBySlug(slug: string): Promise<Hike | null> {
  return apiOrNull<Hike>(`/events/${encodeURIComponent(slug)}`);
});

/**
 * Событие для картинки превью - без токена. За превью приходит краулер
 * мессенджера, черновик ему показывать нечего, а запрос без куки можно
 * кэшировать.
 */
export const getPublicHikeBySlug = cache(async function getPublicHikeBySlug(slug: string): Promise<Hike | null> {
  return apiOrNull<Hike>(`/events/${encodeURIComponent(slug)}`, { auth: false, next: { revalidate: 300 } });
});

/** То же, что getHikeBySlug, и с тем же разделением ошибки и отсутствия. */
export const getHikeById = cache(async function getHikeById(id: string): Promise<Hike | null> {
  return apiOrNull<Hike>(`/events/${encodeURIComponent(id)}`);
});

/**
 * Адрес события для сброса кэша - молча, без исключений.
 *
 * Нужен там, где мутация уже прошла. Если на этом шаге упасть, человек
 * увидит «не сохранилось» про то, что сохранено, и нажмёт ещё раз - а это
 * хуже, чем устаревшая на минуту страница.
 */
export async function hikeSlugForRevalidate(id: string): Promise<string | null> {
  try {
    return (await getHikeById(id))?.slug ?? null;
  } catch (e) {
    console.error("Не удалось узнать адрес события для сброса кэша", e);
    return null;
  }
}

/** Все события организации, включая черновики: список админки. */
export const listAllHikes = cache(async function listAllHikes(): Promise<Hike[]> {
  return listForOrg("all");
});

export type HikeSearch = {
  items: Hike[];
  total: number;
  limit: number;
  offset: number;
};

/** Поиск по всем организациям: фильтры, сортировка по дате, страницы. */
export async function searchHikes(params: {
  q?: string;
  org?: string;
  category?: number;
  type?: string;
  scope?: "upcoming" | "past";
  limit: number;
  offset: number;
}): Promise<HikeSearch> {
  const query = new URLSearchParams({ limit: String(params.limit), offset: String(params.offset) });
  for (const key of ["q", "org", "type", "scope"] as const) {
    const value = params[key];
    if (value) query.set(key, value);
  }
  if (params.category) query.set("category", String(params.category));
  return api<HikeSearch>(`/events?${query}`, { auth: false, next: { revalidate: 30 } });
}
