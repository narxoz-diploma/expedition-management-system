export type HikeStatus = "draft" | "published" | "cancelled" | "completed";

/** Категория сложности: 1 — прогулка, 5 — серьёзный маршрут с ночёвкой. */
export type HikeCategory = 1 | 2 | 3 | 4 | 5;

/**
 * Событие в том виде, в каком его отдаёт API. Названия полей совпадают с
 * ответом бэкэнда, поэтому отдельного маппинга строк больше нет.
 */
export type Hike = {
  id: string;
  slug: string;
  organizationId: string;
  organizationSlug: string;
  organizationName: string;
  type: "hike" | "tour" | "training" | "trip";
  title: string;
  routeName: string | null;
  summary: string | null;
  description: string | null;

  category: HikeCategory;
  distanceKm: number | null;
  elevationGainM: number | null;
  durationHours: number | null;

  startsAt: string;
  registrationOpensAt: string | null;
  registrationClosesAt: string | null;

  /**
   * Точка маршрута для прогноза — не точка сбора: та в городе, на 800 м.
   * Высота задаётся отдельно, из набора её не вывести (набор — это разница,
   * а стартовая высота нигде не хранится).
   */
  routeLat: number | null;
  routeLon: number | null;
  routeAltitudeM: number | null;

  capacity: number;
  openToNewcomers: boolean;
  confirmedCount: number;
  waitlistCount: number;
  /** Сколько лидеров идёт. Мест участников не занимают. */
  leaderCount: number;

  costAmount: number | null;
  costNote: string | null;

  coverUrl: string | null;
  coverThumbUrl: string | null;
  status: HikeStatus;
  leaderId: string;
  cancelledReason: string | null;
};

/** Свободные места. Не бывает отрицательным: лидер может урезать вместимость. */
export function spotsLeft(hike: Hike): number {
  return Math.max(hike.capacity - hike.confirmedCount, 0);
}

/**
 * Поход уже состоялся.
 *
 * Прошедшие походы работают как портфолио клуба, и говорить про них надо в
 * прошедшем времени. Без этой проверки поход двухлетней давности показывал
 * «Осталось 25 из 25» и метку «Можно новичкам» — то есть приглашал
 * записаться туда, куда сходили позапрошлой осенью.
 */
export function isPastHike(hike: Hike, now: Date): boolean {
  return new Date(hike.startsAt) < now;
}

/** Сколько человек было на маршруте: участники плюс лидеры. */
export function totalOnTrail(hike: Hike): number {
  return hike.confirmedCount + hike.leaderCount;
}

/**
 * С какого числа свободных мест счётчик считается «последними местами».
 *
 * Доля, а не фиксированное число: пять оставшихся из двадцати пяти — это
 * действительно почти всё разобрано, а пять из десяти — половина группы
 * свободна. С абсолютным порогом маленький поход загорался «поторопись»
 * ровно посередине набора.
 *
 * Нижняя граница в три места нужна для совсем маленьких групп: без неё поход
 * на восьмерых предупреждал бы только на последних двух, когда торопиться
 * уже поздно.
 */
export function runningOutThreshold(capacity: number): number {
  return Math.max(3, Math.ceil(capacity / 4));
}
