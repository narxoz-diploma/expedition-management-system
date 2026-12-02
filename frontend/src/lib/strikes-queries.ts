import { api, currentOrgSlug, orgPath } from "@/lib/api/server";

import type { Strike } from "./strikes";

type StrikeRow = Strike & { userId: string };

/** Свои действующие отметки в текущей организации. */
export async function getMyStrikes(): Promise<Strike[]> {
  const org = await currentOrgSlug();
  if (!org) return [];
  return api<Strike[]>(orgPath(org, "/me/strikes"));
}

/**
 * Отметки людей для лидера: по списку или, с null, по всей организации.
 * Возвращает по человеку - так их раскладывают строки состава и справочника.
 */
export async function getStaffStrikes(userIds: string[] | null): Promise<Map<string, Strike[]>> {
  const byUser = new Map<string, Strike[]>();
  if (userIds !== null && userIds.length === 0) return byUser;
  const org = await currentOrgSlug();
  if (!org) return byUser;

  const query = new URLSearchParams();
  for (const id of userIds ?? []) query.append("userId", id);
  const rows = await api<StrikeRow[]>(orgPath(org, `/strikes?${query}`));
  for (const row of rows) {
    const list = byUser.get(row.userId) ?? [];
    list.push(row);
    byUser.set(row.userId, list);
  }
  return byUser;
}

export type StrikeSettings = {
  lateCancelWeight: number;
  noShowWeight: number;
  threshold: number;
  lifetimeHikes: number;
  active: boolean;
};

/** Числа правил отметок организации: страница правил читает их отсюда. */
export async function getStrikeSettings(): Promise<StrikeSettings | null> {
  const org = await currentOrgSlug();
  if (!org) return null;
  const row = await api<{
    lateCancelWeight: number;
    noShowWeight: number;
    restrictionThreshold: number;
    strikeLifetimeHikes: number;
    active: boolean;
  }>(orgPath(org, "/strike-settings"), { auth: false });
  return {
    lateCancelWeight: row.lateCancelWeight,
    noShowWeight: row.noShowWeight,
    threshold: row.restrictionThreshold,
    lifetimeHikes: row.strikeLifetimeHikes,
    active: row.active,
  };
}

/** Снятые отметки события, ключом «человек:вид». */
export async function getHikeExcuses(hikeId: string): Promise<Set<string>> {
  const rows = await api<{ userId: string; kind: string }[]>(`/events/${hikeId}/excuses`);
  return new Set(rows.map((row) => `${row.userId}:${row.kind}`));
}
