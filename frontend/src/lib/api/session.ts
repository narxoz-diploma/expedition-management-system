/**
 * Куки сессии. Токены живут только в httpOnly-куках: браузерный JS их не
 * видит, а значит и скрипт на странице не унесёт.
 *
 * Модуль без импортов приложения: его берёт proxy.ts, где лишний импорт
 * тянет за собой всё дерево зависимостей.
 */

export const ACCESS_COOKIE = "ems_access";
export const REFRESH_COOKIE = "ems_refresh";
export const ORG_COOKIE = "ems_org";

/** Обновлять токен заранее: запрос, начатый на последней секунде, не должен упасть посередине. */
const REFRESH_MARGIN_SECONDS = 30;

export type TokensPayload = {
  accessToken: string;
  accessExpiresAt: string;
  refreshToken: string;
  refreshExpiresAt: string;
};

export type CookieSpec = {
  name: string;
  value: string;
  options: {
    httpOnly: boolean;
    secure: boolean;
    sameSite: "lax";
    path: string;
    expires?: Date;
    maxAge?: number;
  };
};

function secure(): boolean {
  return process.env.COOKIE_SECURE === "true";
}

export function sessionCookies(tokens: TokensPayload): CookieSpec[] {
  const base = { httpOnly: true, secure: secure(), sameSite: "lax" as const, path: "/" };
  return [
    { name: ACCESS_COOKIE, value: tokens.accessToken, options: { ...base, expires: new Date(tokens.accessExpiresAt) } },
    { name: REFRESH_COOKIE, value: tokens.refreshToken, options: { ...base, expires: new Date(tokens.refreshExpiresAt) } },
  ];
}

export function clearedSessionCookies(): CookieSpec[] {
  const base = { httpOnly: true, secure: secure(), sameSite: "lax" as const, path: "/", maxAge: 0 };
  return [
    { name: ACCESS_COOKIE, value: "", options: base },
    { name: REFRESH_COOKIE, value: "", options: base },
  ];
}

export function orgCookie(slug: string): CookieSpec {
  return {
    name: ORG_COOKIE,
    value: slug,
    options: { httpOnly: true, secure: secure(), sameSite: "lax", path: "/", maxAge: 60 * 60 * 24 * 365 },
  };
}

/**
 * Пора ли обновлять токен. Подпись здесь не проверяется и не нужна: решение
 * «обновить» безвредно, а доверять содержимому токена будет бэкэнд.
 */
export function accessNeedsRefresh(token: string | undefined, nowSeconds = Date.now() / 1000): boolean {
  if (!token) return true;
  const payload = token.split(".")[1];
  if (!payload) return true;
  try {
    const json = JSON.parse(Buffer.from(payload, "base64url").toString("utf8")) as { exp?: number };
    return typeof json.exp !== "number" || json.exp - REFRESH_MARGIN_SECONDS <= nowSeconds;
  } catch {
    return true;
  }
}

export function apiBaseUrl(): string {
  return (process.env.API_URL ?? "http://localhost:8080").replace(/\/+$/, "");
}
