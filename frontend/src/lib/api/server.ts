import { cookies } from "next/headers";

import { ACCESS_COOKIE, ORG_COOKIE, apiBaseUrl } from "./session";

/**
 * Ошибка API. message - машинный код (`ALREADY_REGISTERED`): так её
 * понимает `dbErrorCode()` и переводит словарями, как раньше ошибки функций
 * базы.
 */
export class ApiError extends Error {
  constructor(
    public readonly code: string,
    public readonly status: number,
    public readonly detail: string,
    public readonly fields: Record<string, string> = {},
  ) {
    super(code);
    this.name = "ApiError";
  }
}

type Options = {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  form?: FormData;
  /** false - запрос без токена: публичные данные, которые можно кэшировать. */
  auth?: boolean;
  next?: { revalidate?: number | false; tags?: string[] };
};

/**
 * Запрос к бэкэнду с сервера Next. Токен берётся из куки, поэтому вызывать
 * только из server components, server actions и route handlers.
 */
export async function api<T>(path: string, options: Options = {}): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json" };
  if (options.auth !== false) {
    const token = (await cookies()).get(ACCESS_COOKIE)?.value;
    if (token) headers.Authorization = `Bearer ${token}`;
  }

  let body: BodyInit | undefined;
  if (options.form) {
    body = options.form;
  } else if (options.body !== undefined) {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(options.body);
  }

  const response = await fetch(`${apiBaseUrl()}/api/v1${path}`, {
    method: options.method ?? "GET",
    headers,
    body,
    ...(options.auth === false && options.next ? { next: options.next } : { cache: "no-store" as const }),
  });

  if (!response.ok) {
    throw await toApiError(response);
  }
  if (response.status === 204) return undefined as T;
  return (await response.json()) as T;
}

/** То же, но «не найдено» превращается в null, а остальные ошибки летят дальше. */
export async function apiOrNull<T>(path: string, options: Options = {}): Promise<T | null> {
  try {
    return await api<T>(path, options);
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) return null;
    throw error;
  }
}

async function toApiError(response: Response): Promise<ApiError> {
  try {
    const data = (await response.json()) as {
      error?: { code?: string; message?: string; fields?: Record<string, string> };
    };
    return new ApiError(
      data.error?.code ?? "UNKNOWN",
      response.status,
      data.error?.message ?? response.statusText,
      data.error?.fields ?? {},
    );
  } catch {
    return new ApiError("UNKNOWN", response.status, response.statusText);
  }
}

/** Адрес текущей организации из куки или null, если её ещё не выбрали. */
export async function currentOrgSlug(): Promise<string | null> {
  return (await cookies()).get(ORG_COOKIE)?.value ?? null;
}

export function orgPath(slug: string, rest = ""): string {
  return `/orgs/${encodeURIComponent(slug)}${rest}`;
}
