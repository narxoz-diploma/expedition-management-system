import { apiBaseUrl } from "@/lib/api/session";

const PASSED_HEADERS = ["content-type", "content-length", "cache-control", "x-content-type-options"];

/**
 * Файл с бэкэнда под своим доменом: браузер ходит только на сайт, а адрес
 * бэкэнда и хранилища наружу не торчит. Ответ отдаётся потоком, как пришёл.
 *
 * null, если файла нет или бэкэнд не ответил: вызывающий сам решает, что
 * показать вместо него. С `download` файл приходит вложением и сохраняется,
 * а не открывается поверх сайта.
 */
export async function fetchMedia(url: string, download?: string): Promise<Response | null> {
  const key = url.replace(/^\/?media\//, "");
  const path = key.split("/").map(encodeURIComponent).join("/");
  const upstream = await fetch(`${apiBaseUrl()}/api/v1/media/${path}`, { cache: "no-store" });
  if (!upstream.ok || !upstream.body) return null;

  const headers = new Headers();
  for (const name of PASSED_HEADERS) {
    const value = upstream.headers.get(name);
    if (value) headers.set(name, value);
  }
  if (download) {
    const ext = key.match(/\.[a-z0-9]+$/i)?.[0] ?? "";
    const name = `${download}${ext}`;
    // Латинский запасной вариант для старых клиентов, настоящее имя - в filename*.
    headers.set(
      "content-disposition",
      `attachment; filename="waiver${ext}"; filename*=UTF-8''${encodeURIComponent(name)}`,
    );
    headers.set("cache-control", "private, no-store");
  }
  return new Response(upstream.body, { status: 200, headers });
}
