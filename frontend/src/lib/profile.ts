import { cache } from "react";

import { ACCESS_COOKIE } from "@/lib/api/session";
import { ApiError, api, currentOrgSlug } from "@/lib/api/server";
import type { Occupation } from "@/lib/occupation";
import { fullNameProblem } from "@/lib/full-name";
import { cookies } from "next/headers";

export type UserRole = "participant" | "leader" | "admin";

export type MembershipStatus = "guest" | "pending" | "member";

export type PlatformRole = "user" | "admin";

export type EmergencyContact = {
  id: string;
  fullName: string;
  phone: string;
  relation: string | null;
  isParent: boolean;
};

/**
 * Профиль вошедшего вместе с его местом в текущей организации. Роль и статус
 * теперь не у человека, а у членства: админ одного клуба бывает гостем в
 * другом. Для экранов Step Up это прозрачно - они видят роль в той
 * организации, где человек сейчас находится.
 */
export type CurrentProfile = {
  id: string;
  email: string;
  fullName: string;
  avatarUrl: string | null;
  platformRole: PlatformRole;
  role: UserRole;
  membershipStatus: MembershipStatus;

  phone: string | null;
  birthDate: string | null;
  occupation: Occupation | null;
  institution: string | null;
  studyYear: number | null;
  consentAt: string | null;

  /**
   * Где человек уже был - своими словами, про опыт до клуба. Пройденное с
   * клубом сайт знает и так; этого он не знает ниоткуда.
   */
  visitedPlaces: string | null;

  /**
   * Самооценка формы, 1-3. Информационное, не допуск: подписи в
   * `lib/fitness.ts`, там же довод про три ступени.
   */
  fitnessLevel: number | null;

  bio: string | null;
  instagram: string | null;

  /** Запись на события организации закрыта. Причину сюда не тянем: она не для показа. */
  banned: boolean;
};

type MeResponse = {
  id: string;
  email: string;
  fullName: string;
  platformRole: PlatformRole;
  avatarUrl: string | null;
  phone: string | null;
  birthDate: string | null;
  occupation: Occupation | null;
  institution: string | null;
  studyYear: number | null;
  visitedPlaces: string | null;
  fitnessLevel: number | null;
  consentAt: string | null;
  bio: string | null;
  instagram: string | null;
  emergencyContacts: EmergencyContact[];
  membership: { role: UserRole; status: MembershipStatus; banned: boolean } | null;
};

/**
 * Один запрос на рендер: профиль спрашивают и шапка, и страница, а это один
 * и тот же рендер. Без cache() - по походу в API на каждый компонент.
 */
const loadMe = cache(async function loadMe(): Promise<MeResponse | null> {
  if (!(await cookies()).get(ACCESS_COOKIE)) return null;
  const org = await currentOrgSlug();
  try {
    return await api<MeResponse>(org ? `/me?org=${encodeURIComponent(org)}` : "/me");
  } catch (error) {
    // Просроченный токен, который прокси не смог обновить, - это «не вошёл»,
    // а не поломка: человек увидит кнопку входа, а не экран ошибки.
    if (error instanceof ApiError && error.status === 401) return null;
    throw error;
  }
});

export const getCurrentProfile = cache(async function getCurrentProfile(): Promise<CurrentProfile | null> {
  const me = await loadMe();
  if (!me) return null;
  return {
    id: me.id,
    email: me.email,
    fullName: me.fullName,
    avatarUrl: me.avatarUrl,
    platformRole: me.platformRole,
    role: me.membership?.role ?? "participant",
    membershipStatus: me.membership?.status ?? "guest",
    phone: me.phone,
    birthDate: me.birthDate,
    occupation: me.occupation,
    institution: me.institution,
    studyYear: me.studyYear,
    consentAt: me.consentAt,
    visitedPlaces: me.visitedPlaces,
    fitnessLevel: me.fitnessLevel,
    bio: me.bio,
    instagram: me.instagram,
    banned: me.membership?.banned ?? false,
  };
});

/** Свои экстренные контакты - их отдаёт /me, чужие туда не попадают. */
export const getEmergencyContacts = cache(async function getEmergencyContacts(): Promise<EmergencyContact[]> {
  return (await loadMe())?.emergencyContacts ?? [];
});

/**
 * Чего не хватает профилю для записи в поход.
 *
 * Повторяет условие функции profile_is_complete() в базе. Дублирование
 * намеренное: база отвечает «нельзя» кодом PROFILE_INCOMPLETE, а человеку надо
 * показать, какое именно поле открыть. Проверка здесь — для подсказки,
 * решение всё равно за базой.
 */
export type MissingField =
  | "signIn"
  | "fullName"
  | "phone"
  | "birthDate"
  | "fitness"
  | "emergencyContact"
  | "consent";

/**
 * То же, но ключами, а не словами: подпись к полю берётся из словаря языка
 * (`profileFields`). Слова здесь были бы русскими на любом языке.
 */
export function missingFieldKeys(
  profile: CurrentProfile | null,
  contacts: EmergencyContact[],
): MissingField[] {
  if (!profile) return ["signIn"];

  const missing: MissingField[] = [];
  // Первым: ник из Google вместо имени — то, что лидер увидит в списке
  // группы раньше всего остального. База этого не проверяет
  // (profile_is_complete), поэтому уже заведённые профили просим поправить
  // здесь, при записи, а не ломаем им вход.
  if (fullNameProblem(profile.fullName)) missing.push("fullName");
  if (!profile.phone) missing.push("phone");
  if (!profile.birthDate) missing.push("birthDate");
  if (!profile.fitnessLevel) missing.push("fitness");
  // Свой же номер в контакте — всё равно что пустой: с маршрута лидер
  // позвонит тому, с кем беда. База считает так же (profile_is_complete,
  // миграция 20260923130000), здесь — чтобы сказать до нажатия.
  if (!contacts.some((contact) => contact.phone !== profile.phone)) {
    missing.push("emergencyContact");
  }
  if (!profile.consentAt) missing.push("consent");
  return missing;
}

const RU_FIELD_LABELS: Record<MissingField, string> = {
  signIn: "вход",
  fullName: "имя и фамилию",
  phone: "телефон",
  birthDate: "дату рождения",
  fitness: "физическую форму",
  emergencyContact: "контакт близкого человека",
  consent: "согласие на обработку данных",
};

/** Русскими словами — для мест, которые ещё не переведены на другие языки. */
export function missingForRegistration(
  profile: CurrentProfile | null,
  contacts: EmergencyContact[],
): string[] {
  return missingFieldKeys(profile, contacts).map((key) => RU_FIELD_LABELS[key]);
}

/**
 * Возраст на дату похода — по нему определяется и согласие родителя, и бланк
 * расписки. Живёт в `profile-age.ts`: там нет импортов приложения, и модуль
 * берут тесты. Здесь — реэкспорт, чтобы места вызова не переучивать.
 */
export { ageOn } from "@/lib/profile-age";
