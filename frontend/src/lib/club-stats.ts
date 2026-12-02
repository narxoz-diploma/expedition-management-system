import { cache } from "react";

import { api, currentOrgSlug, orgPath } from "@/lib/api/server";

export type ClubStats = {
  hikesCompleted: number;
  membersCount: number;
  totalElevationM: number;
  routesCount: number;
};

const EMPTY: ClubStats = { hikesCompleted: 0, membersCount: 0, totalElevationM: 0, routesCount: 0 };

/**
 * Цифры текущей организации для лендинга. Без кэша Next: данные меняются с
 * каждой отметкой явки, а кэш с ручным сбросом здесь уже однажды показывал
 * «в базе одно, на экране другое».
 */
export const getClubStats = cache(async function getClubStats(): Promise<ClubStats> {
  const org = await currentOrgSlug();
  if (!org) return EMPTY;
  return api<ClubStats>(orgPath(org, "/stats"), { auth: false });
});

export type PublicLeader = {
  id: string;
  fullName: string;
  avatarUrl: string | null;
  bio: string | null;
  clubTitle: string | null;
  instagram: string | null;
};

/** Лидеры и админы организации с событиями, которые они ведут. */
export const loadTeam = cache(async function loadTeam(): Promise<(PublicLeader & { eventIds: string[] })[]> {
  const org = await currentOrgSlug();
  if (!org) return [];
  return api<(PublicLeader & { eventIds: string[] })[]>(orgPath(org, "/team"), { auth: false });
});

export const listPublicLeaders = cache(async function listPublicLeaders(): Promise<PublicLeader[]> {
  return loadTeam();
});
