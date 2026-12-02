import { api, currentOrgSlug, orgPath } from "@/lib/api/server";

import { getStaffStrikes } from "@/lib/strikes-queries";

import type { ChatStatus } from "./hikes/chat-roster.ts";
import type { Occupation } from "./occupation.ts";
import { summarizeStrikes, type StrikeSummary } from "./strikes.ts";

export type DirectoryPerson = {
  id: string;
  fullName: string;
  /** Роль в организации: её меняет админ прямо из справочника. */
  role: "participant" | "leader" | "admin";
  membershipStatus: "guest" | "pending" | "member";
  occupation: Occupation | null;
  institution: string | null;
  studyYear: number | null;
  phone: string | null;
  fitnessLevel: number | null;
  visitedPlaces: string | null;
  /** Действующие отметки — вместо счётчика поздних отмен по старому правилу. */
  strikes: StrikeSummary;
  noShowCount: number;
  chatStatus: ChatStatus | null;
  /** Все походы: пройденные участником и проведённые лидером. */
  hikesCompleted: number;
  /**
   * Сколько из них вёл. Лидеру итог «Пройден» никто не ставит — без этого
   * счётчик лидера застывал на походах, куда он ходил участником.
   */
  hikesLed: number;
  /** Последний прошедший поход, на который человек был записан. */
  lastHikeAt: string | null;
};

/**
 * Потолок выборки справочника.
 *
 * Стоял 200 — и клуб его перерос молча: страница писала «Найдено — 200», то
 * есть ровно свой же лимит, а люди дальше по алфавиту не приезжали вовсе.
 * Поиском их было не найти, и выглядело это как «человека нет в клубе».
 * Выше 1000 без настройки проекта всё равно не прыгнуть: у PostgREST свой
 * потолок `max-rows`, в Supabase он по умолчанию тысяча.
 */
export const DIRECTORY_LIMIT = 1000;

export type DirectoryList = {
  people: DirectoryPerson[];
  /** Список упёрся в потолок выборки - обрезание неотличимо от пустоты, если о нём молчать. */
  truncated: boolean;
};

export async function listDirectory(): Promise<DirectoryList> {
  const org = await currentOrgSlug();
  if (!org) return { people: [], truncated: false };

  const [data, strikes] = await Promise.all([
    api<{ people: Omit<DirectoryPerson, "strikes">[]; truncated: boolean }>(
      orgPath(org, "/members/directory"),
    ),
    getStaffStrikes(null),
  ]);

  return {
    people: data.people.map((person) => ({
      ...person,
      strikes: summarizeStrikes(strikes.get(person.id) ?? []),
    })),
    truncated: data.truncated,
  };
}
