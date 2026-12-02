import { cache } from "react";

import { listGear } from "@/lib/gear";
import {
  gearGapForCategory,
  gearReadyUpTo,
  type GearGap,
  type GearOwnership,
} from "@/lib/gear-readiness";
import { ageOn } from "@/lib/profile";
import { api } from "@/lib/api/server";
import { getStaffStrikes } from "@/lib/strikes-queries";

import { bucketRoster } from "./roster-buckets.ts";
import type { Occupation } from "../occupation.ts";
import { summarizeStrikes, type StrikeSummary } from "../strikes.ts";

import type { AttendanceResult } from "./attendance-progress.ts";

import type { RegistrationStatus } from "./registration.ts";

/** Определение живёт в attendance-progress.ts — там же, где фазы и сводка. */
export type { AttendanceResult };

/**
 * Снаряжение человека для строки состава.
 *
 * Пробел к категории похода — то, ради чего строка и нужна лидеру. Но одного
 * пробела мало: у собранного человека не появлялось ничего, и лидер не
 * отличал «всё есть» от «строка не отрисовалась». Поэтому рядом лежит и
 * положительный факт (до какой категории снаряжён), и полный набор — он
 * раскрывается по «Подробнее», а не висит стеной на двадцать человек.
 */
export type RosterGear = GearGap & {
  readyUpTo: number;
  items: { name: string; ownership: GearOwnership }[];
};

export type RosterEntry = {
  userId: string;
  fullName: string;
  phone: string | null;
  occupation: Occupation | null;
  institution: string | null;
  studyYear: number | null;
  /** Возраст на дату похода, а не на сегодня: по нему определяется, нужен ли родитель. */
  ageOnHike: number | null;
  isMinor: boolean;
  status: RegistrationStatus;
  waitlistPos: number | null;
  manualOverride: boolean;
  /** Идёт лидером: места участника не занимает. */
  asLeader: boolean;
  /**
   * Действующие отметки. Вместо счётчика поздних отмен: тот копился по
   * правилу «12 часов», которое ловило не то (см. миграцию
   * 20260921120000_late_cancel_after_close.sql), и расходился с правилом.
   */
  strikes: StrikeSummary;
  /** Неявки за всё время — история, а не наказание: её копит отметка явки. */
  noShowCount: number;
  /** Самооценка формы, 1–3. Подписи — в `lib/fitness.ts`. */
  fitnessLevel: number | null;
  /** Когда отменил запись; null — не отменял. */
  cancelledAt: string | null;
  /**
   * Сам отказался от места после закрытия записи, а место было за ним ещё
   * до неё, — группа осталась без человека, на которого рассчитывала.
   */
  wasLateCancel: boolean;
  /** Запись снял лидер. Поздней такая отмена не бывает. */
  cancelledByLeader: boolean;
  /**
   * Где человек был до клуба, своими словами. Пройденное с клубом видно по
   * его записям, а это — единственный источник про всё остальное.
   */
  visitedPlaces: string | null;
  attendance: AttendanceResult | null;
  emergencyContacts: { fullName: string; phone: string; isParent: boolean }[];
  /**
   * Чего не хватает к категории этого похода.
   *
   * `null` — человек анкету снаряжения не открывал, и это **не** то же самое,
   * что «ничего нет». Для него самого разницы нет, и в `listMyGear` эти два
   * состояния слиты намеренно. Лидеру они дают разные действия: «ответил, что
   * нет ботинок» — напомнить купить, «не отвечал» — сперва спросить.
   */
  gear: RosterGear | null;
};

export type Roster = {
  /** Лидеры отдельно: они не из вместимости и снимать их с похода нельзя. */
  leaders: RosterEntry[];
  confirmed: RosterEntry[];
  waitlist: RosterEntry[];
  /**
   * Отменившиеся, свежие сверху.
   *
   * Лидеру они нужны дважды: понять, кто выпал перед выходом, и вычистить
   * группу в WhatsApp — оттуда сайт не удалит никого, он может только
   * сказать кого.
   */
  cancelled: RosterEntry[];
};

/**
 * Список группы для лидера: кто идёт, их телефоны, отметки явки и контакты
 * на случай ЧП.
 *
 * Всё это отдают политики RLS только лидеру этого похода. Никакой проверки
 * прав здесь нет намеренно: если её забыть, запрос вернёт пустоту, а не чужие
 * данные — база не отдаст того, чего не должна.
 */
export const getRoster = cache(async function getRoster(
  hikeId: string,
  startsAt: string,
  category: number,
): Promise<Roster> {
  const data = await api<{ entries: ApiRosterEntry[]; gear: GearMark[] }>(`/events/${hikeId}/roster`);

  const [catalogue, strikes] = await Promise.all([
    listGear(),
    getStaffStrikes(data.entries.map((entry) => entry.userId)),
  ]);
  const gaps = gearGaps(data.gear, catalogue, category);

  return bucketRoster(
    data.entries.map((entry) =>
      toEntry(
        entry,
        startsAt,
        gaps.get(entry.userId) ?? null,
        summarizeStrikes(strikes.get(entry.userId) ?? []),
      ),
    ),
  );
});

type GearMark = { userId: string; gearId: string; ownership: GearOwnership };

type ApiRosterEntry = {
  userId: string;
  fullName: string;
  phone: string | null;
  birthDate: string | null;
  occupation: Occupation | null;
  institution: string | null;
  studyYear: number | null;
  status: RegistrationStatus;
  waitlistPos: number | null;
  manualOverride: boolean;
  asLeader: boolean;
  noShowCount: number;
  fitnessLevel: number | null;
  visitedPlaces: string | null;
  cancelledAt: string | null;
  wasLateCancel: boolean;
  cancelledByLeader: boolean;
  attendance: AttendanceResult | null;
  emergencyContacts: { fullName: string; phone: string; isParent: boolean }[];
};

/**
 * Готовность снаряжения каждого к этой категории. Считается здесь, а не на
 * бэкэнде: правила готовности живут в gear-readiness.ts и держатся его
 * тестами.
 */
function gearGaps(
  marks: GearMark[],
  catalogue: Awaited<ReturnType<typeof listGear>>,
  category: number,
): Map<string, RosterGear> {
  const result = new Map<string, RosterGear>();
  if (catalogue.length === 0) return result;

  const byUser = new Map<string, Map<string, GearOwnership>>();
  for (const mark of marks) {
    const own = byUser.get(mark.userId) ?? new Map<string, GearOwnership>();
    own.set(mark.gearId, mark.ownership);
    byUser.set(mark.userId, own);
  }
  for (const [userId, own] of byUser) {
    result.set(userId, gearFor(catalogue, own, category));
  }
  return result;
}

function gearFor(
  catalogue: Awaited<ReturnType<typeof listGear>>,
  own: Map<string, GearOwnership>,
  category: number,
): RosterGear {
  const items = catalogue.map((item) => ({
    ...item,
    ownership: own.get(item.id) ?? ("none" as GearOwnership),
  }));
  return {
    ...gearGapForCategory(items, category),
    readyUpTo: gearReadyUpTo(items),
    items: items.map((item) => ({ name: item.name, ownership: item.ownership })),
  };
}

function toEntry(
  row: ApiRosterEntry,
  startsAt: string,
  gear: RosterGear | null,
  strikes: StrikeSummary,
): RosterEntry {
  const age = row.birthDate ? ageOn(row.birthDate, startsAt) : null;

  return {
    userId: row.userId,
    fullName: row.fullName,
    phone: row.phone,
    occupation: row.occupation,
    institution: row.institution,
    studyYear: row.studyYear,
    ageOnHike: age,
    isMinor: age !== null && age < 18,
    status: row.status,
    asLeader: row.asLeader,
    waitlistPos: row.waitlistPos,
    manualOverride: row.manualOverride,
    strikes,
    noShowCount: row.noShowCount,
    fitnessLevel: row.fitnessLevel,
    cancelledAt: row.cancelledAt,
    wasLateCancel: row.wasLateCancel,
    cancelledByLeader: row.cancelledByLeader,
    visitedPlaces: row.visitedPlaces,
    attendance: row.attendance,
    gear,
    emergencyContacts: row.emergencyContacts.map((contact) => ({
      fullName: contact.fullName,
      phone: contact.phone,
      isParent: contact.isParent,
    })),
  };
}
