import { cache } from "react";

import { api } from "@/lib/api/server";
import { getCurrentProfile } from "@/lib/profile";

import type { Hike } from "./types.ts";

export type RegistrationStatus = "confirmed" | "waitlist" | "cancelled";

export type MyRegistration = {
  status: RegistrationStatus;
  waitlistPos: number | null;
  /** Лидер в составе: записан, но места участника не занимает. */
  asLeader: boolean;
  /**
   * С какого момента у человека место: время записи или подъёма из очереди.
   * По нему решается, будет ли отмена поздней.
   */
  spotSince: string;
};

/** Действующая запись текущего пользователя на событие, или null. */
export const getMyRegistration = cache(async function getMyRegistration(
  hikeId: string,
): Promise<MyRegistration | null> {
  if (!(await getCurrentProfile())) return null;
  return api<MyRegistration | null>(`/events/${hikeId}/registration`);
});

export type MyHike = {
  status: RegistrationStatus;
  waitlistPos: number | null;
  hike: Hike;
};

/**
 * Свои события во всех организациях: ближайшие и прошедшие. Отменённые
 * записи не показываются, отменённые события - только в ближайших.
 */
export const listMyHikes = cache(async function listMyHikes(): Promise<{
  upcoming: MyHike[];
  past: MyHike[];
}> {
  if (!(await getCurrentProfile())) return { upcoming: [], past: [] };
  const all = await api<MyHike[]>("/me/events");

  const now = Date.now();
  const time = (item: MyHike) => new Date(item.hike.startsAt).getTime();
  return {
    upcoming: all.filter((item) => time(item) >= now).sort((a, b) => time(a) - time(b)),
    past: all
      .filter((item) => time(item) < now && item.hike.status !== "cancelled")
      .sort((a, b) => time(b) - time(a)),
  };
});
