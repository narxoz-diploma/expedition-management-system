import { z } from "zod";

import type { Locale } from "@/lib/i18n/locales";
import { isShortMapLink, parseRoutePoint } from "@/lib/weather/coords";

const MESSAGES = {
  ru: {
    number: "Нужно число",
    negative: "Не может быть отрицательным",
    titleShort: "Слишком короткое название",
    titleLong: "Слишком длинное название",
    category: "Категория от 1 до 5",
    startsAt: "Укажи дату и время",
    url: "Нужна ссылка целиком, вместе с https://",
    date: "Неверная дата",
    shortLink: "В короткой ссылке нет координат. Открой её, задержи палец на точке и скопируй числа сверху",
    coords: "Нужны координаты вида 43.12345, 76.98765",
    capacityMin: "Хотя бы одно место",
    capacityMax: "Слишком много для группы",
    closesAfterStart: "Запись не может закрываться после выхода",
    opensAfterClose: "Запись открывается позже, чем закрывается",
    altitude: "Без высоты прогноз бесполезен — укажи её",
  },
  en: {
    number: "A number is needed",
    negative: "Cannot be negative",
    titleShort: "The title is too short",
    titleLong: "The title is too long",
    category: "Category from 1 to 5",
    startsAt: "Enter the date and time",
    url: "The full link is needed, with https://",
    date: "Invalid date",
    shortLink: "A short link has no coordinates. Open it, long-press the point and copy the numbers at the top",
    coords: "Coordinates like 43.12345, 76.98765 are needed",
    capacityMin: "At least one spot",
    capacityMax: "Too many for one group",
    closesAfterStart: "Sign-up can't close after the start",
    opensAfterClose: "Sign-up opens later than it closes",
    altitude: "The forecast is useless without the altitude, add it",
  },
  kk: {
    number: "Сан керек",
    negative: "Теріс болмауы керек",
    titleShort: "Атауы тым қысқа",
    titleLong: "Атауы тым ұзын",
    category: "Санат 1-ден 5-ке дейін",
    startsAt: "Күні мен уақытын көрсет",
    url: "https:// қоса толық сілтеме керек",
    date: "Күні қате",
    shortLink: "Қысқа сілтемеде координат жоқ. Оны ашып, нүктені басып тұр да, жоғарыдағы сандарды көшір",
    coords: "43.12345, 76.98765 түріндегі координаттар керек",
    capacityMin: "Кемінде бір орын",
    capacityMax: "Бір топқа тым көп",
    closesAfterStart: "Жазылу шығудан кейін жабыла алмайды",
    opensAfterClose: "Жазылу жабылғаннан кейін ашылады",
    altitude: "Биіктіксіз болжам пайдасыз, оны көрсет",
  },
} satisfies Record<Locale, Record<string, string>>;

type Messages = (typeof MESSAGES)["ru"];

/**
 * Пустое поле формы приходит пустой строкой, а в базе должно стать NULL.
 * Иначе «не заполнено» и «заполнено пустотой» — два разных состояния,
 * и вёрстка начинает показывать пустые строки вместо того, чтобы скрывать блок.
 */
const emptyToNull = (value: unknown) =>
  typeof value === "string" && value.trim() === "" ? null : value;

const optionalText = (max: number) =>
  z.preprocess(emptyToNull, z.string().trim().max(max).nullable());

const optionalNumber = (max: number, t: Messages) =>
  z.preprocess(
    (value) => (emptyToNull(value) === null ? null : Number(value)),
    z
      .number({ error: t.number })
      .nonnegative(t.negative)
      .max(max)
      .nullable(),
  );

/** Схема похода с сообщениями на языке лидера. */
export function hikeInputSchemaFor(locale: Locale) {
  const t = MESSAGES[locale];
  return z
  .object({
    title: z
      .string()
      .trim()
      .min(3, t.titleShort)
      .max(120, t.titleLong),
    routeName: optionalText(120),
    summary: optionalText(300),
    description: optionalText(5000),

    category: z.coerce
      .number()
      .int()
      .min(1, t.category)
      .max(5, t.category),
    distanceKm: optionalNumber(500, t),
    elevationGainM: optionalNumber(10000, t),
    durationHours: optionalNumber(240, t),

    // Время приходит из datetime-local: «2026-09-14T06:30», местное.
    startsAtLocal: z
      .string()
      .regex(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/, t.startsAt),
    meetingPoint: optionalText(200),
    meetingPointUrl: z.preprocess(
      emptyToNull,
      z.url(t.url).nullable(),
    ),
    registrationOpensAtLocal: z.preprocess(
      emptyToNull,
      z
        .string()
        .regex(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/, t.date)
        .nullable(),
    ),
    registrationClosesAtLocal: z.preprocess(
      emptyToNull,
      z
        .string()
        .regex(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/, t.date)
        .nullable(),
    ),

    // Точка маршрута для прогноза. Хранится разобранной, но проверяется
    // здесь, чтобы лидер увидел ошибку под своим полем, а не общим сообщением.
    routePoint: z.preprocess(
      emptyToNull,
      z
        .string()
        .nullable()
        .superRefine((value, ctx) => {
          if (value === null || parseRoutePoint(value) !== null) return;
          ctx.addIssue({
            code: "custom",
            // Короткую ссылку «Поделиться» узнаём отдельно: общее «не похоже
            // на координаты» тут бесполезно — лидер вставил именно то, что
            // даёт кнопка в приложении, и не догадается, чего от него хотят.
            message: isShortMapLink(value)
              ? t.shortLink
              : t.coords,
          });
        }),
    ),
    routeAltitudeM: optionalNumber(9000, t),

    capacity: z.coerce
      .number()
      .int()
      .min(1, t.capacityMin)
      .max(200, t.capacityMax),
    openToNewcomers: z.preprocess((v) => v === "on" || v === true, z.boolean()),

    costAmount: optionalNumber(1_000_000, t),
    costNote: optionalText(200),
  })
  .refine(
    (data) =>
      data.registrationClosesAtLocal === null ||
      data.registrationClosesAtLocal <= data.startsAtLocal,
    {
      path: ["registrationClosesAtLocal"],
      error: t.closesAfterStart,
    },
  )
  .refine(
    (data) =>
      data.registrationOpensAtLocal === null ||
      data.registrationClosesAtLocal === null ||
      data.registrationOpensAtLocal <= data.registrationClosesAtLocal,
    {
      path: ["registrationOpensAtLocal"],
      error: t.opensAfterClose,
    },
  )
  .refine(
    (data) => data.routePoint === null || data.routeAltitudeM !== null,
    {
      path: ["routeAltitudeM"],
      // То же правило стоит констрейнтом в базе: без высоты прогноз нечем
      // подписать, а подпись с высотой — весь смысл блока.
      error: t.altitude,
    },
  );
}

export type HikeInput = z.infer<ReturnType<typeof hikeInputSchemaFor>>;

/** Ошибки по полям — форма показывает их рядом с полем, а не списком сверху. */
export type FieldErrors = Partial<Record<string, string>>;

export function collectFieldErrors(error: z.ZodError): FieldErrors {
  const result: FieldErrors = {};
  for (const issue of error.issues) {
    const key = String(issue.path[0] ?? "form");
    result[key] ??= issue.message;
  }
  return result;
}
