import { redirect } from "next/navigation";

import { BackLink } from "@/components/back-link";
import { DeleteProfileButton } from "@/components/delete-profile-button";
import { calloutClass, cardClass } from "@/components/ui";
import { requireStaffPage } from "@/lib/auth-guards";
import { formatDate } from "@/lib/hikes/format";
import { listStaleProfiles } from "@/lib/stale-profiles";
import { fill, getDictionary } from "@/lib/i18n/dictionary";
import { getLocale, localized } from "@/lib/i18n/server";

export async function generateMetadata() {
  return { title: getDictionary(await getLocale()).admin.retention.metaTitle };
}

/**
 * Кого пора стереть по сроку хранения.
 *
 * Без планировщика намеренно: автоматика потребовала бы pg_cron или задачи на
 * Vercel — нового движущегося куска, который некому чинить при передаче
 * проекта. Здесь как везде на сайте: считает сайт, нажимает человек.
 *
 * Только админ. Лидеру доступ к контактам своей группы дан для похода, а не
 * для распоряжения чужими данными.
 */
export default async function DataRetentionPage() {
  const profile = await requireStaffPage("/admin/data");
  if (profile.role !== "admin") redirect(await localized("/admin"));

  const [stale, locale] = await Promise.all([listStaleProfiles(), getLocale()]);
  const dict = getDictionary(locale).admin;
  const t = dict.retention;

  return (
    <main className="mx-auto w-full max-w-3xl px-6 py-10">
      <BackLink href="/admin">{t.back}</BackLink>

      <h1 className="mt-4 text-2xl font-bold">{t.title}</h1>
      <p className="mt-2 max-w-2xl text-fg-muted">{t.lead}</p>

      {/* Про чужие данные — отдельно и заметно: это единственное, что в базе
          принадлежит человеку, который сюда не заходил и согласия не давал. */}
      <p className={calloutClass({ tone: "warning", className: "mt-6 text-sm" })}>{t.foreign}</p>

      <section className="mt-10">
        <h2 className="text-xl font-bold">
          {stale.length === 0 ? t.nothing : fill(t.due, { n: stale.length })}
        </h2>

        {stale.length === 0 ? (
          <p className="mt-4 text-fg-muted">{t.allActive}</p>
        ) : (
          <ul className="mt-4 flex flex-col gap-3">
            {stale.map((person) => (
              <li key={person.id} className={cardClass({ dense: true })}>
                <p className="font-medium text-fg">{person.fullName}</p>
                <p className="mt-1 text-sm text-fg-muted">
                  {person.lastHikeAt
                    ? fill(t.lastHike, { date: formatDate(person.lastHikeAt, locale) })
                    : fill(t.noHikes, { date: formatDate(person.createdAt, locale) })}
                  {person.hasEmergencyContact && t.hasContact}
                </p>
                <div className="mt-3">
                  <DeleteProfileButton
                    userId={person.id}
                    name={person.fullName}
                    scope={profile.platformRole === "admin" ? "account" : "organization"}
                    t={dict.people}
                    common={dict.common}
                  />
                </div>
              </li>
            ))}
          </ul>
        )}
      </section>
    </main>
  );
}
