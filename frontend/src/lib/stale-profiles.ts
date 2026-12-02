import { api, currentOrgSlug, orgPath } from "@/lib/api/server";

export type StaleProfile = {
  id: string;
  fullName: string;
  membershipStatus: string;
  createdAt: string;
  lastHikeAt: string | null;
  hasEmergencyContact: boolean;
};

/**
 * Участники без записей больше года. Срок хранения данных: им пора
 * напомнить о себе или удалить данные.
 */
export async function listStaleProfiles(): Promise<StaleProfile[]> {
  const org = await currentOrgSlug();
  if (!org) return [];
  return api<StaleProfile[]>(orgPath(org, "/members/stale"));
}
