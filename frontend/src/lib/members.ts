import { cache } from "react";

import { api, currentOrgSlug, orgPath } from "@/lib/api/server";
import type { Occupation } from "@/lib/occupation";
import type { MembershipStatus } from "@/lib/profile";

export type MemberApplicant = {
  id: string;
  fullName: string;
  phone: string | null;
  occupation: Occupation | null;
  institution: string | null;
  studyYear: number | null;
  membershipStatus: MembershipStatus;
  createdAt: string;
};

/**
 * Заявки и гости.
 *
 * Политики отдают лидеру профили только в статусах guest и pending — ровно те,
 * по которым он принимает решение. Подтверждённых участников с их телефонами
 * этот запрос не видит и видеть не должен.
 */
export const listApplicants = cache(async function listApplicants(): Promise<{
  pending: MemberApplicant[];
  guests: MemberApplicant[];
}> {
  const org = await currentOrgSlug();
  if (!org) return { pending: [], guests: [] };
  const rows = await api<MemberApplicant[]>(orgPath(org, "/members/applicants"));
  return {
    pending: rows.filter((m) => m.membershipStatus === "pending"),
    guests: rows.filter((m) => m.membershipStatus === "guest"),
  };
});

export type KnownPhone = {
  phone: string;
  note: string | null;
  matched: boolean;
  addedAt: string;
};

export const listKnownPhones = cache(async function listKnownPhones(): Promise<KnownPhone[]> {
  const org = await currentOrgSlug();
  if (!org) return [];
  return api<KnownPhone[]>(orgPath(org, "/known-phones"));
});

export type InviteCode = {
  id: string;
  code: string;
  label: string | null;
  expiresAt: string | null;
  maxUses: number | null;
  uses: number;
};

export const listInviteCodes = cache(async function listInviteCodes(): Promise<InviteCode[]> {
  const org = await currentOrgSlug();
  if (!org) return [];
  return api<InviteCode[]>(orgPath(org, "/invite-codes"));
});
