import { NextResponse, type NextRequest } from "next/server";

import {
  decideMaintenance,
  MAINTENANCE_BYPASS_COOKIE,
  MAINTENANCE_HTML,
} from "@/lib/maintenance";
import { LOCALE_HEADER, resolveLocaleRoute } from "@/lib/i18n/locales";
import {
  ACCESS_COOKIE,
  REFRESH_COOKIE,
  accessNeedsRefresh,
  apiBaseUrl,
  clearedSessionCookies,
  sessionCookies,
  type CookieSpec,
  type TokensPayload,
} from "@/lib/api/session";

/**
 * Обновление сессии перед каждым рендером.
 *
 * В Next 16 это файл `proxy.ts`, а не `middleware.ts`: конвенцию переименовали,
 * старое имя объявлено устаревшим. Функция обязана называться `proxy`.
 *
 * Access-токен живёт 15 минут. Здесь он меняется на свежий по refresh-токену
 * до того, как страница сходит в API: иначе человека молча выкидывало бы
 * посреди работы. Обновлённые куки кладутся и в ответ, и в сам запрос -
 * чтобы рендер этого же запроса уже видел новый токен.
 */
export async function proxy(request: NextRequest) {
  // Рубильник — до похода в API, а не после: он обязан работать, даже
  // если причина работ — сама база не отвечает. Второй случай — тестирование
  // опубликованного похода и запись видео-инструкции без того, чтобы это
  // увидели текущие пользователи (см. lib/maintenance.ts).
  const decision = decideMaintenance(
    process.env.MAINTENANCE_MODE,
    process.env.MAINTENANCE_BYPASS_TOKEN,
    request.cookies.get(MAINTENANCE_BYPASS_COOKIE)?.value,
    request.nextUrl.searchParams.get("bypass"),
  );

  if (decision.action === "block") {
    return new NextResponse(MAINTENANCE_HTML, {
      status: 503,
      headers: { "content-type": "text/html; charset=utf-8" },
    });
  }

  if (decision.action === "grant-bypass") {
    // Редирект, а не пропуск сразу: токен не должен оставаться в адресной
    // строке, особенно на записи экрана, ради которой рубильник и заводится.
    const url = request.nextUrl.clone();
    url.searchParams.delete("bypass");
    const redirect = NextResponse.redirect(url);
    redirect.cookies.set(MAINTENANCE_BYPASS_COOKIE, decision.token, {
      httpOnly: true,
      secure: true,
      sameSite: "lax",
      maxAge: 60 * 60 * 24 * 30,
      path: "/",
    });
    return redirect;
  }

  // Язык в адресе. После рубильника: заглушке техработ язык не нужен, а
  // обходной токен должен срабатывать на любом адресе.
  const route = resolveLocaleRoute(request.nextUrl.pathname);

  if (route.action === "redirect") {
    const url = request.nextUrl.clone();
    url.pathname = route.pathname;
    return NextResponse.redirect(url);
  }

  const rewriteUrl =
    route.action === "rewrite"
      ? Object.assign(request.nextUrl.clone(), { pathname: route.pathname })
      : null;

  // Заголовки собираются заново на каждый ответ, а не один раз: ниже в
  // запрос могут дописаться свежие куки, и скопированные заранее заголовки
  // их бы не увидели.
  const respond = () => {
    const requestHeaders = new Headers(request.headers);
    requestHeaders.set(LOCALE_HEADER, route.locale);
    const init = { request: { headers: requestHeaders } };
    return rewriteUrl ? NextResponse.rewrite(rewriteUrl, init) : NextResponse.next(init);
  };

  const refresh = request.cookies.get(REFRESH_COOKIE)?.value;
  if (!refresh || !accessNeedsRefresh(request.cookies.get(ACCESS_COOKIE)?.value)) {
    return respond();
  }

  const cookies = await refreshSession(refresh);
  for (const { name, value } of cookies) request.cookies.set(name, value);
  const response = respond();
  for (const { name, value, options } of cookies) response.cookies.set(name, value, options);
  return response;
}

/**
 * Новая пара токенов или стёртые куки, если refresh больше не годится.
 * Сбой сети - не повод выкидывать человека: куки остаются, следующая
 * попытка будет на следующем переходе.
 */
async function refreshSession(refreshToken: string): Promise<CookieSpec[]> {
  try {
    const response = await fetch(`${apiBaseUrl()}/api/v1/auth/refresh`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ refreshToken }),
      cache: "no-store",
    });
    if (response.ok) return sessionCookies((await response.json()) as TokensPayload);
    if (response.status === 401) return clearedSessionCookies();
  } catch (error) {
    console.error("Не удалось обновить сессию", error);
  }
  return [];
}

export const config = {
  matcher: [
    // Всё, кроме статики и картинок. Без этого исключения обновление сессии
    // запускалось бы на каждый css и шрифт. /media - файлы с бэкэнда, им
    // ни язык, ни сессия не нужны.
    //
    // opengraph-image вынесен отдельно, потому что расширения у него нет и под
    // правило с точкой он не подпадает. За картинкой превью приходит краулер
    // мессенджера - без сессии и без кук, обновлять ему нечего.
    "/((?!_next/static|_next/image|media/|favicon.ico|.*opengraph-image|.*\\.(?:svg|png|jpg|jpeg|gif|webp|ico)$).*)",
  ],
};
