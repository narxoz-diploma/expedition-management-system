import type { Metadata } from "next";
import Link from "@/components/link";
import { redirect } from "next/navigation";

import { buttonClass, calloutClass, cardClass } from "@/components/ui";
import { requireStaffPage } from "@/lib/auth-guards";
import { pluralize } from "@/lib/hikes/format";
import { getDictionary } from "@/lib/i18n/dictionary";
import { listApplicants } from "@/lib/members";
import { getLocale, localized } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: getDictionary(await getLocale()).admin.dashboard.title, robots: { index: false } };
}

/**
 * Сводка админки.
 *
 * Главная её задача сейчас — показывать очередь заявок. Статус pending прав
 * не даёт, вся его польза в том, что кто-то регулярно на него смотрит. Если
 * счётчик спрятать внутрь отдельного экрана, человек будет считать, что его
 * заявку рассматривают, а она просто висит — и это хуже, чем если бы заявок
 * не было вовсе.
 */
export default async function AdminPage() {
  const profile = await requireStaffPage("/admin");
  // Лидеру сводка не нужна: всё, что на ней есть для него, — плитка
  // «Походы», а работает он именно там (решение автора, 14 сентября 2026).
  // Плитки «Бланки» и «Срок хранения» — дела админа.
  if (profile.role !== "admin") redirect(await localized("/admin/hikes"));

  const [{ pending }, locale] = await Promise.all([listApplicants(), getLocale()]);
  const admin = getDictionary(locale).admin;
  const t = admin.dashboard;

  return (
    <main className="mx-auto w-full max-w-3xl px-6 py-10">
      <h1 className="text-2xl font-bold">{t.title}</h1>

      {/* Заявки ведут в «Приём в клуб»: всё про членство теперь там, а
          «Участники» — справочник (решение автора, 14 сентября 2026). */}
      {pending.length > 0 && (
        <div className={calloutClass({ tone: "accent", className: "mt-6" })}>
          <p className="font-medium text-fg">{pluralize(pending.length, t.pending, locale)}</p>
          <Link
            href="/admin/members/admission"
            className={buttonClass({ variant: "primary", className: "mt-3" })}
          >
            {t.review}
          </Link>
        </div>
      )}

      <nav className="mt-8 flex flex-col gap-3">
        <Card
          href="/admin/hikes"
          title={t.hikesTitle}
          description={t.hikesText}
        />
        <Card href="/admin/stats" title={admin.stats.title} description={admin.stats.navCard} />
        <Card
          href="/admin/members"
          title={t.membersTitle}
          description={t.membersText}
        />
        <Card
          href="/admin/members/admission"
          title={t.admissionTitle}
          description={pending.length > 0 ? pluralize(pending.length, t.admissionPending, locale) : t.admissionText}
        />
        <Card
          href="/admin/waivers"
          title={t.waiversTitle}
          description={t.waiversText}
        />
        <Card
          href="/admin/data"
          title={t.dataTitle}
          description={t.dataText}
        />
      </nav>
    </main>
  );
}

/**
 * Плитка раздела — строкой со стрелкой. До 14 сентября 2026 плитки выглядели
 * информационными карточками: ни стрелки, ни отклика, и нажимаемость
 * угадывалась.
 */
function Card({
  href,
  title,
  description,
}: {
  href: string;
  title: string;
  description: string;
}) {
  return (
    <Link
      href={href}
      className={cardClass({
        className: "flex items-center gap-4 transition-colors hover:bg-surface-raised",
      })}
    >
      <span className="min-w-0 flex-1">
        <span className="block font-bold text-fg">{title}</span>
        <span className="mt-1 block text-sm text-fg-muted">{description}</span>
      </span>
      <svg
        aria-hidden
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2.2"
        strokeLinecap="round"
        strokeLinejoin="round"
        className="size-5 shrink-0 text-fg-muted"
      >
        <path d="m9 6 6 6-6 6" />
      </svg>
    </Link>
  );
}
