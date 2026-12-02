import type { Metadata } from "next";
import Link from "@/components/link";

import { Directory } from "@/components/directory";
import { buttonClass } from "@/components/ui";
import { requireStaffPage } from "@/lib/auth-guards";
import { DIRECTORY_LIMIT, listDirectory } from "@/lib/directory";
import { pluralize } from "@/lib/hikes/format";
import { getDictionary } from "@/lib/i18n/dictionary";
import { getLocale } from "@/lib/i18n/server";
import { listApplicants } from "@/lib/members";
import { getCurrentOrg } from "@/lib/org";

export async function generateMetadata(): Promise<Metadata> {
  return { title: getDictionary(await getLocale()).admin.membersPage.title, robots: { index: false } };
}

/**
 * Справочник клуба.
 *
 * До него увидеть клуб целиком не мог никто, кроме админа: лидеру политика
 * отдавала гостей, заявки и людей со своих походов. Границу двигает не эта
 * страница, а вьюха `club_directory` — там явный список колонок, и чего в
 * нём нет (дата рождения, экстренные контакты), того через эту дверь не
 * достать.
 *
 * Отметка «в общем чате» живёт здесь же, а не отдельным экраном: список
 * людей для неё нужен ровно этот, и два одинаковых экрана были бы просто
 * двумя одинаковыми экранами.
 *
 * Заявок здесь больше нет: до 14 сентября 2026 они стояли и тут, и в
 * «Приёме в клуб». Всё про членство — в одном месте, здесь только ссылка
 * туда со счётчиком (решение автора).
 */
export default async function AdminMembersPage() {
  // Гард именно здесь, а не только в layout: страницы рендерятся параллельно
  // с ним, и его редирект странице не помеха.
  const profile = await requireStaffPage("/admin/members");

  const [{ pending }, directory, locale, org] = await Promise.all([
    listApplicants(),
    listDirectory(),
    getLocale(),
    getCurrentOrg(),
  ]);
  const dict = getDictionary(locale).admin;
  const t = dict.membersPage;

  return (
    <main className="mx-auto w-full max-w-3xl px-6 py-10">
      <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-3">
        <h1 className="text-2xl font-bold">{t.title}</h1>
        <Link
          href="/admin/members/admission"
          className={buttonClass({ size: "sm" })}
        >
          {t.admission}
          {pending.length > 0 && pluralize(pending.length, t.requests, locale)}
        </Link>
      </div>

      <Directory
        people={directory.people}
        truncatedAt={directory.truncated ? DIRECTORY_LIMIT : null}
        canManageRoles={profile.role === "admin"}
        t={dict.directory}
        common={dict.common}
        personText={dict.person}
        occupationLabels={getDictionary(locale).occupation}
        orgName={org?.name ?? "Expeditions"}
        locale={locale}
      />
    </main>
  );
}
