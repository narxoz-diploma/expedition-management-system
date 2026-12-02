import { z } from "zod";

import type { Locale } from "./i18n/locales";

/**
 * Проверка формы организации. Те же правила, что у бэкэнда
 * (service/organization.go): здесь - чтобы ответить сразу и на языке
 * человека, там - потому что защищает только сервер.
 *
 * Модуль без импортов приложения: его берут тесты node --test.
 */

const MESSAGES: Record<Locale, { name: string; slug: string; description: string }> = {
  ru: {
    name: "Название от 2 до 120 символов",
    slug: "Адрес: латиница, цифры и дефис, от 3 до 50 символов",
    description: "Описание не длиннее 2000 символов",
  },
  en: {
    name: "Name must be 2 to 120 characters",
    slug: "Address: latin letters, digits and hyphens, 3 to 50 characters",
    description: "Description must be at most 2000 characters",
  },
  kk: {
    name: "Атауы 2-ден 120 таңбаға дейін",
    slug: "Мекенжай: латын әріптері, сандар және сызықша, 3-тен 50 таңбаға дейін",
    description: "Сипаттама 2000 таңбадан аспауы керек",
  },
};

/** Адреса, на которых живут страницы самой платформы. */
const RESERVED = new Set(["admin", "api", "new", "orgs", "login", "media"]);

export const ORG_SLUG = /^[a-z0-9][a-z0-9-]{1,48}[a-z0-9]$/;

const optional = (max: number, message: string) =>
  z.preprocess(
    (value) => (typeof value === "string" && value.trim() !== "" ? value.trim() : undefined),
    z.string().max(max, message).optional(),
  );

export function orgInputSchemaFor(locale: Locale) {
  const t = MESSAGES[locale];
  return z.object({
    name: z
      .string()
      .transform((value) => value.trim().split(/\s+/).filter(Boolean).join(" "))
      .pipe(z.string().min(2, t.name).max(120, t.name)),
    slug: z.preprocess(
      (value) => (typeof value === "string" ? value.trim().toLowerCase() : value),
      z
        .string()
        .refine((value) => value === "" || (ORG_SLUG.test(value) && !RESERVED.has(value)), t.slug)
        .optional(),
    ),
    city: optional(80, t.name),
    description: optional(2000, t.description),
  });
}
