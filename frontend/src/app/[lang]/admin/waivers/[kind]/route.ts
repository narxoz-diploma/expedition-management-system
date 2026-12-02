import { isWaiverKind, WAIVER_FILE_NAMES } from "@/lib/hikes/waiver";
import { DEFAULT_LOCALE, isLocale, localizeHref } from "@/lib/i18n/locales";
import { fetchMedia } from "@/lib/media";
import { getCurrentProfile } from "@/lib/profile";
import { redirectTo } from "@/lib/redirect";
import { getWaiverForms } from "@/lib/waiver-forms";

/** Загруженный бланк из админки, файлом. Нет файла - обратно к бланкам. */
export async function GET(_request: Request, { params }: { params: Promise<{ lang: string; kind: string }> }) {
  const { lang, kind } = await params;
  const locale = isLocale(lang) ? lang : DEFAULT_LOCALE;
  const back = redirectTo(localizeHref("/admin/waivers", locale));

  const profile = await getCurrentProfile();
  if (profile?.role !== "leader" && profile?.role !== "admin") {
    return redirectTo(localizeHref("/login?next=/admin/waivers", locale));
  }
  if (!isWaiverKind(kind)) return back;

  const url = (await getWaiverForms())[kind];
  const file = url ? await fetchMedia(url, WAIVER_FILE_NAMES[kind]) : null;
  return file ?? back;
}
