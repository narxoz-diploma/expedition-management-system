import type { Metadata } from "next";

import Link from "@/components/link";
import {
  BarList,
  CATEGORY_COLORS,
  ChartCard,
  MonthColumns,
  OutcomeBar,
  StatTile,
} from "@/components/dashboard-charts";
import { buttonClass, cardClass } from "@/components/ui";
import { requireStaffPage } from "@/lib/auth-guards";
import { DASHBOARD_PERIODS, getDashboard, parsePeriod } from "@/lib/dashboard";
import { formatDate, formatInteger } from "@/lib/hikes/format";
import { fill, getDictionary } from "@/lib/i18n/dictionary";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata(): Promise<Metadata> {
  return { title: getDictionary(await getLocale()).admin.stats.title, robots: { index: false } };
}

/**
 * Статистика проведённых походов. Период - ссылками, а не формой: страница
 * серверная, и выбранный период живёт в адресе, его можно переслать.
 */
export default async function StatsPage({ searchParams }: { searchParams: Promise<{ months?: string }> }) {
  await requireStaffPage("/admin/stats");
  const months = parsePeriod((await searchParams).months);
  const [dashboard, locale] = await Promise.all([getDashboard(months), getLocale()]);
  const dict = getDictionary(locale);
  const t = dict.admin.stats;
  const n = (value: number) => formatInteger(Math.round(value), locale);

  return (
    <main className="mx-auto w-full max-w-3xl px-6 py-10">
      <h1 className="text-2xl font-bold">{t.title}</h1>
      <p className="mt-2 max-w-2xl text-fg-muted">{t.lead}</p>

      <nav aria-label={t.period} className="mt-6 flex flex-wrap gap-2">
        {DASHBOARD_PERIODS.map((period) => (
          <Link
            key={period}
            href={period === 12 ? "/admin/stats" : `/admin/stats?months=${period}`}
            aria-current={period === months ? "page" : undefined}
            className={buttonClass({ size: "sm", selected: period === months })}
          >
            {t.periods[String(period) as keyof typeof t.periods]}
          </Link>
        ))}
      </nav>

      {!dashboard || dashboard.totals.eventsHeld === 0 ? (
        <p className={cardClass({ className: "mt-6 text-fg-muted" })}>{t.empty}</p>
      ) : (
        <>
          <div className="mt-6 grid grid-cols-2 gap-4 sm:grid-cols-3">
            <StatTile
              label={t.eventsHeld}
              value={n(dashboard.totals.eventsHeld)}
              note={dashboard.totals.eventsCancelled > 0 ? fill(t.cancelled, { n: dashboard.totals.eventsCancelled }) : undefined}
            />
            <StatTile
              label={t.participations}
              value={n(dashboard.totals.participations)}
              note={fill(t.people, { n: dashboard.totals.uniqueParticipants })}
            />
            <StatTile label={t.personKm} value={n(dashboard.totals.personKm)} note={t.personKmNote} />
            <StatTile label={t.elevation} value={n(dashboard.totals.elevationM)} note={t.elevationNote} />
            <StatTile label={t.fill} value={`${dashboard.totals.fillPercent}%`} note={t.fillNote} />
            <StatTile
              label={t.newMembers}
              value={n(dashboard.totals.newMembers)}
              note={dashboard.totals.lateCancels > 0 ? fill(t.lateCancels, { n: dashboard.totals.lateCancels }) : undefined}
            />
          </div>

          <div className="mt-10 flex flex-col gap-4">
            <ChartCard title={t.byMonth} note={t.byMonthNote}>
              <MonthColumns rows={dashboard.byMonth} t={t} locale={locale} />
            </ChartCard>

            <div className="grid gap-4 sm:grid-cols-2">
              <ChartCard title={t.outcomes} note={t.outcomesNote}>
                <OutcomeBar outcomes={dashboard.outcomes} t={t} locale={locale} />
              </ChartCard>
              <ChartCard title={t.categories}>
                <BarList
                  locale={locale}
                  rows={[1, 2, 3, 4, 5].map((category) => ({
                    key: String(category),
                    label: `${fill(t.category, { n: category })} · ${dict.categories[category as 1 | 2 | 3 | 4 | 5]}`,
                    value: dashboard.categories.find((c) => c.category === category)?.events ?? 0,
                    color: CATEGORY_COLORS[category],
                  }))}
                />
              </ChartCard>
            </div>

            {dashboard.routes.length > 0 && (
              <ChartCard title={t.routes}>
                <BarList
                  locale={locale}
                  rows={dashboard.routes.map((route) => ({
                    key: route.route,
                    label: route.route,
                    value: route.events,
                    title: fill(t.routeTooltip, route),
                  }))}
                />
              </ChartCard>
            )}

            <div className="grid gap-4 sm:grid-cols-2">
              <ChartCard title={t.topParticipants} note={t.topParticipantsNote}>
                <BarList
                  locale={locale}
                  rows={dashboard.topParticipants.map((p, i) => ({ key: `${i}`, label: p.fullName, value: p.count }))}
                />
              </ChartCard>
              <ChartCard title={t.leaders} note={t.leadersNote}>
                <BarList
                  locale={locale}
                  rows={dashboard.leaders.map((p, i) => ({ key: `${i}`, label: p.fullName, value: p.count }))}
                />
              </ChartCard>
            </div>

            <ChartCard title={t.recent}>
              <div className="mt-4 overflow-x-auto">
                <table className="w-full min-w-md text-sm">
                  <thead>
                    <tr className="text-left text-fg-muted">
                      <th className="py-2 pr-3 font-medium">{t.date}</th>
                      <th className="py-2 pr-3 font-medium">{t.hike}</th>
                      <th className="py-2 pr-3 text-right font-medium">{t.group}</th>
                      <th className="py-2 pr-3 text-right font-medium">{t.completed}</th>
                      <th className="py-2 text-right font-medium">{t.noShows}</th>
                    </tr>
                  </thead>
                  <tbody className="tabular-nums">
                    {dashboard.recent.map((event) => (
                      <tr key={event.slug} className="border-t border-line">
                        <td className="py-2 pr-3 whitespace-nowrap text-fg-muted">{formatDate(event.startsAt, locale)}</td>
                        <td className="py-2 pr-3">
                          <Link href={`/hikes/${event.slug}`} className="underline decoration-fg-muted underline-offset-4 hover:text-accent-500">
                            {event.title}
                          </Link>
                        </td>
                        <td className="py-2 pr-3 text-right whitespace-nowrap">
                          {event.confirmed} / {event.capacity}
                        </td>
                        <td className="py-2 pr-3 text-right">{event.completed}</td>
                        <td className="py-2 text-right">{event.noShows}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </ChartCard>
          </div>
        </>
      )}
    </main>
  );
}
