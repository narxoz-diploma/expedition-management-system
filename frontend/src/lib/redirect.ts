/**
 * Редирект из route handler относительным адресом.
 *
 * `new URL(path, request.url)` в собранном Next за Docker даёт адрес, на
 * котором слушает сервер (`0.0.0.0:3000`), а не тот, что в браузере, и
 * человека уводило в никуда. Относительный Location браузер достраивает сам
 * от адреса страницы.
 */
export function redirectTo(path: string): Response {
  return new Response(null, { status: 307, headers: { Location: path } });
}
