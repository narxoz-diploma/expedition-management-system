import { cache } from "react";

import { api, currentOrgSlug, orgPath } from "@/lib/api/server";
import type { GearItem, GearOwnership, MyGearItem } from "@/lib/gear-readiness";
import { getCurrentProfile } from "@/lib/profile";

export type { GearItem, GearOwnership, MyGearItem };
export {
  gearReadyUpTo,
  missingForCategory,
  promisedForCategory,
} from "@/lib/gear-readiness";

/** Список снаряжения текущей организации, по порядку. */
export const listGear = cache(async function listGear(): Promise<GearItem[]> {
  const org = await currentOrgSlug();
  if (!org) return [];
  const items = await api<(GearItem & { minHikeCategory: number | null })[]>(orgPath(org, "/gear"), {
    auth: false,
  });
  return items.map((item) => ({ ...item, minHikeCategory: item.minHikeCategory ?? 1 }));
});

/** Свои отметки по списку организации. Не отмеченное - «нет», а не «неизвестно». */
export const listMyGear = cache(async function listMyGear(): Promise<MyGearItem[]> {
  if (!(await getCurrentProfile())) return [];
  const [items, mine] = await Promise.all([
    listGear(),
    api<{ gearId: string; ownership: GearOwnership }[]>("/me/gear"),
  ]);
  const owned = new Map(mine.map((row) => [row.gearId, row.ownership]));
  return items.map((item) => ({ ...item, ownership: owned.get(item.id) ?? "none" }));
});
