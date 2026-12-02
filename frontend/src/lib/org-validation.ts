import { z } from "zod";

import type { Locale } from "./i18n/locales";

/**
 * Проверка формы организации. Те же правила, что у бэкэнда
 * (service/organization.go): здесь - чтобы ответить сразу и на языке
 * человека, там - потому что защищает только сервер.
 *
 * Модуль без импортов приложения: его берут тесты node --test.
 */

const MESSAGES: Record<Locale, { name: string; city: string; address: string; description: string }> = {
  ru: {
    name: "Название от 2 до 120 символов",
    city: "Город не длиннее 80 символов",
    address: "Адрес не длиннее 200 символов",
    description: "Описание не длиннее 2000 символов",
  },
  en: {
    name: "Name must be 2 to 120 characters",
    city: "City must be at most 80 characters",
    address: "Address must be at most 200 characters",
    description: "Description must be at most 2000 characters",
  },
  kk: {
    name: "Атауы 2-ден 120 таңбаға дейін",
    city: "Қала 80 таңбадан аспауы керек",
    address: "Мекенжай 200 таңбадан аспауы керек",
    description: "Сипаттама 2000 таңбадан аспауы керек",
  },
};

const optional = (max: number, message: string) =>
  z.preprocess(
    (value) => (typeof value === "string" && value.trim() !== "" ? value.trim() : undefined),
    z.string().max(max, message).optional(),
  );

/**
 * Адрес страницы (slug) в форме не спрашиваем: его собирает бэкэнд из
 * названия. Поле «Адрес» здесь - улица и дом свободным текстом, с кириллицей,
 * слешем и чем угодно, как его пишут люди.
 */
export function orgInputSchemaFor(locale: Locale) {
  const t = MESSAGES[locale];
  return z.object({
    name: z
      .string()
      .transform((value) => value.trim().split(/\s+/).filter(Boolean).join(" "))
      .pipe(z.string().min(2, t.name).max(120, t.name)),
    city: optional(80, t.city),
    address: optional(200, t.address),
    description: optional(2000, t.description),
  });
}
