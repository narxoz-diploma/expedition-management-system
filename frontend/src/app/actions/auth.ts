"use server";

import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { z } from "zod";

import { ApiError, api } from "@/lib/api/server";
import {
  REFRESH_COOKIE,
  clearedSessionCookies,
  sessionCookies,
  type TokensPayload,
} from "@/lib/api/session";
import { getDictionary } from "@/lib/i18n/dictionary";
import { localizeHref } from "@/lib/i18n/locales";
import { getLocale, localized, revalidateLocalized } from "@/lib/i18n/server";

export type AuthFormState = {
  errors?: Partial<Record<"email" | "password" | "fullName", string>>;
  message?: string;
  values?: { email: string; fullName?: string };
};

async function storeSession(tokens: TokensPayload) {
  const jar = await cookies();
  for (const cookie of sessionCookies(tokens)) jar.set(cookie.name, cookie.value, cookie.options);
}

/** Куда вернуть после входа - только свой адрес, не чужой сайт из ссылки. */
function safeNext(raw: FormDataEntryValue | null): string {
  const next = typeof raw === "string" ? raw : "/";
  return next.startsWith("/") && !next.startsWith("//") ? next : "/";
}

export async function login(_prev: AuthFormState, formData: FormData): Promise<AuthFormState> {
  const locale = await getLocale();
  const t = getDictionary(locale).auth;
  const email = String(formData.get("email") ?? "").trim();
  const password = String(formData.get("password") ?? "");

  const errors: AuthFormState["errors"] = {};
  if (!z.email().safeParse(email).success) errors.email = t.emailInvalid;
  if (!password) errors.password = t.passwordRequired;
  if (Object.keys(errors).length > 0) return { errors, values: { email } };

  try {
    await storeSession(await api<TokensPayload>("/auth/login", {
      method: "POST",
      auth: false,
      body: { email, password },
    }));
  } catch (error) {
    if (error instanceof ApiError && error.code === "INVALID_CREDENTIALS") {
      return { message: t.wrongCredentials, values: { email } };
    }
    console.error("Вход не удался", error);
    return { message: t.failed, values: { email } };
  }

  revalidateLocalized("/", "layout");
  redirect(localizeHref(safeNext(formData.get("next")), locale));
}

export async function register(_prev: AuthFormState, formData: FormData): Promise<AuthFormState> {
  const locale = await getLocale();
  const t = getDictionary(locale).auth;
  const email = String(formData.get("email") ?? "").trim();
  const fullName = String(formData.get("fullName") ?? "").trim();
  const password = String(formData.get("password") ?? "");
  const values = { email, fullName };

  // Те же правила, что на бэкэнде: здесь - чтобы ответить словами
  // нужного языка до запроса, там - потому что только бэкэнд и защищает.
  const errors: AuthFormState["errors"] = {};
  if (!z.email().safeParse(email).success) errors.email = t.emailInvalid;
  if (fullName.length < 2 || fullName.length > 120) errors.fullName = t.nameInvalid;
  if (password.length < 8) errors.password = t.passwordShort;
  if (Object.keys(errors).length > 0) return { errors, values };

  try {
    await storeSession(await api<TokensPayload>("/auth/register", {
      method: "POST",
      auth: false,
      body: { email, password, fullName },
    }));
  } catch (error) {
    if (error instanceof ApiError && error.code === "EMAIL_TAKEN") {
      return { errors: { email: t.emailTaken }, values };
    }
    if (error instanceof ApiError && error.code === "VALIDATION_ERROR") {
      return { errors: error.fields, values };
    }
    console.error("Регистрация не удалась", error);
    return { message: t.failed, values };
  }

  revalidateLocalized("/", "layout");
  redirect(localizeHref(safeNext(formData.get("next")), locale));
}

/**
 * Выход: refresh-токен отзывается на бэкэнде, куки стираются. Если бэкэнд
 * не ответил, куки всё равно стираем - выйти человек должен в любом случае.
 */
export async function signOut() {
  const jar = await cookies();
  const refresh = jar.get(REFRESH_COOKIE)?.value;
  if (refresh) {
    try {
      await api("/auth/logout", { method: "POST", auth: false, body: { refreshToken: refresh } });
    } catch (error) {
      console.error("Не удалось отозвать сессию", error);
    }
  }
  for (const cookie of clearedSessionCookies()) jar.set(cookie.name, cookie.value, cookie.options);

  revalidateLocalized("/", "layout");
  redirect(await localized("/"));
}
