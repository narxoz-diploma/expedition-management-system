import { cache } from "react";

import { api, currentOrgSlug, orgPath } from "@/lib/api/server";
import { WAIVER_KINDS, type WaiverKind } from "@/lib/hikes/waiver";

/** Адрес файла бланка по виду, или null, если бланк ещё не загружен. */
export type WaiverForms = Record<WaiverKind, string | null>;

/**
 * Бланки расписки текущей организации - по одному на взрослых и на
 * несовершеннолетних, общие на все её события.
 */
export const getWaiverForms = cache(async function getWaiverForms(orgSlug?: string): Promise<WaiverForms> {
  const forms: WaiverForms = { adult: null, minor: null };
  const org = orgSlug ?? (await currentOrgSlug());
  if (!org) return forms;
  const rows = await api<{ kind: WaiverKind; url: string }[]>(orgPath(org, "/waivers"), { auth: false });
  for (const row of rows) {
    if (WAIVER_KINDS.includes(row.kind)) forms[row.kind] = row.url;
  }
  return forms;
});
