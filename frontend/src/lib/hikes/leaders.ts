import { cache } from "react";

import { api, currentOrgSlug, orgPath } from "@/lib/api/server";

export type HikeLeader = {
  id: string;
  fullName: string;
  /** Есть только у лидеров события и участников с местом, остальным не приходит. */
  phone?: string;
  avatarUrl: string | null;
  /**
   * Ответственный за поход — тот, с кого спрос. Сначала автор, дальше — тот,
   * кому её передали: создатель и ответственный могут разойтись.
   */
  responsible: boolean;
};

/**
 * Кто ведёт поход.
 *
 * Имена берутся из витрины public_leaders, а не из profiles: карточку похода
 * читает и аноним, а таблица профилей закрыта политиками целиком.
 */
export const listHikeLeaders = cache(async function listHikeLeaders(
  hikeId: string,
): Promise<HikeLeader[]> {
  const leaders = await api<HikeLeader[]>(`/events/${hikeId}/leaders`);
  return leaders.sort((a, b) => Number(b.responsible) - Number(a.responsible));
});

/** Лидеры и админы текущей организации: из них выбирают состав события. */
export const listAvailableLeaders = cache(
  async function listAvailableLeaders(): Promise<{ id: string; fullName: string }[]> {
    const org = await currentOrgSlug();
    if (!org) return [];
    const staff = await api<{ id: string; fullName: string }[]>(orgPath(org, "/members/staff"), { auth: false });
    return staff.map((person) => ({ id: person.id, fullName: person.fullName }));
  },
);
