import { apiBaseUrl } from "@/lib/api/session";

/**
 * Файлы с бэкэнда под своим доменом: браузер ходит только на сайт, а адрес
 * бэкэнда и хранилища наружу не торчит. Ответ отдаётся потоком, как пришёл,
 * вместе с заголовками кэша.
 */
export async function GET(_request: Request, { params }: { params: Promise<{ key: string[] }> }) {
  const { key } = await params;
  const path = key.map(encodeURIComponent).join("/");
  const upstream = await fetch(`${apiBaseUrl()}/api/v1/media/${path}`, { cache: "no-store" });

  const headers = new Headers();
  for (const name of ["content-type", "content-length", "cache-control", "x-content-type-options"]) {
    const value = upstream.headers.get(name);
    if (value) headers.set(name, value);
  }
  return new Response(upstream.body, { status: upstream.status, headers });
}
