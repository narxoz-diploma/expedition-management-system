import { getHikeBySlug } from "@/lib/hikes/queries";
import { isWaiverKind, WAIVER_FILE_NAMES } from "@/lib/hikes/waiver";
import { DEFAULT_LOCALE, isLocale, localizeHref } from "@/lib/i18n/locales";
import { fetchMedia } from "@/lib/media";
import { redirectTo } from "@/lib/redirect";
import { getWaiverForms } from "@/lib/waiver-forms";

/**
 * Бланк расписки со страницы события, сразу файлом. Бланк общий на
 * организацию, поэтому берётся у организации самого события.
 *
 * Запись в базе ещё не значит, что файл на месте: его могли убрать из
 * хранилища, а бэкэнд мог не ответить. Тогда человек возвращается к походу
 * с объяснением и контактами лидеров, а не получает битый документ.
 */
export async function GET(
  _request: Request,
  { params }: { params: Promise<{ lang: string; slug: string; kind: string }> },
) {
  const { lang, slug, kind } = await params;
  const locale = isLocale(lang) ? lang : DEFAULT_LOCALE;
  const missing = redirectTo(localizeHref(`/hikes/${slug}?waiver=missing#waiver`, locale));

  if (!isWaiverKind(kind)) return missing;
  const hike = await getHikeBySlug(slug);
  if (!hike) return redirectTo(localizeHref("/hikes", locale));

  const url = (await getWaiverForms(hike.organizationSlug))[kind];
  const file = url ? await fetchMedia(url, WAIVER_FILE_NAMES[kind]) : null;
  return file ?? missing;
}
