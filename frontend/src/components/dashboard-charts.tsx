import { cardClass } from "@/components/ui";
import type { AttendanceOutcome, Dashboard } from "@/lib/dashboard";
import { formatInteger, formatMonth } from "@/lib/hikes/format";
import { fill, type Dictionary } from "@/lib/i18n/dictionary";
import type { Locale } from "@/lib/i18n/locales";

type Texts = Dictionary["admin"]["stats"];

export function StatTile({ label, value, note }: { label: string; value: string; note?: string }) {
  return (
    <div className={cardClass({ dense: true })}>
      <p className="text-sm text-fg-muted">{label}</p>
      <p className="mt-1 text-3xl font-semibold text-fg">{value}</p>
      {note && <p className="mt-1 text-sm text-fg-muted">{note}</p>}
    </div>
  );
}

export function ChartCard({ title, note, children }: { title: string; note?: string; children: React.ReactNode }) {
  return (
    <section className={cardClass()}>
      <h2 className="text-lg font-bold">{title}</h2>
      {note && <p className="mt-1 text-sm text-fg-muted">{note}</p>}
      {children}
    </section>
  );
}

/** Столбцы участников по месяцам: одна серия, одна ось, значение на верхушке. */
export function MonthColumns({ rows, t, locale }: { rows: Dashboard["byMonth"]; t: Texts; locale: Locale }) {
  const max = Math.max(1, ...rows.map((row) => row.participants));
  // На узком экране двенадцать подписей месяцев не помещаются: показываем через одну.
  const sparse = rows.length > 8;
  const tooltip = (row: Dashboard["byMonth"][number]) =>
    fill(t.monthTooltip, {
      month: formatMonth(row.month, "long", locale),
      participants: row.participants,
      events: row.events,
    });

  return (
    <>
      <div
        role="img"
        aria-label={rows.map(tooltip).join("; ")}
        className="mt-6 flex h-48 items-end gap-1 border-b border-line"
      >
        {rows.map((row) => (
          <div key={row.month} title={tooltip(row)} className="group flex h-full min-w-0 flex-1 flex-col items-center justify-end">
            {row.participants > 0 && (
              <span className="mb-1 text-xs text-fg-muted tabular-nums">{formatInteger(row.participants, locale)}</span>
            )}
            <div
              className="w-full max-w-6 rounded-t bg-fg-muted transition-colors group-hover:bg-fg"
              style={{ height: `${(row.participants / max) * 80}%` }}
            />
          </div>
        ))}
      </div>
      <div aria-hidden className="mt-2 flex gap-1">
        {rows.map((row, i) => (
          <span key={row.month} className="min-w-0 flex-1 text-center text-xs whitespace-nowrap text-fg-muted">
            {!sparse || (rows.length - 1 - i) % 2 === 0 ? formatMonth(row.month, "short", locale) : ""}
          </span>
        ))}
      </div>

      <details className="mt-4">
        <summary className="inline-flex h-tap cursor-pointer items-center text-sm text-fg-muted underline underline-offset-4">
          {t.showTable}
        </summary>
        <table className="w-full text-sm">
          <thead>
            <tr className="text-left text-fg-muted">
              <th className="py-1 font-medium">{t.month}</th>
              <th className="py-1 text-right font-medium">{t.hikes}</th>
              <th className="py-1 text-right font-medium">{t.participants}</th>
            </tr>
          </thead>
          <tbody className="tabular-nums">
            {rows.map((row) => (
              <tr key={row.month} className="border-t border-line">
                <td className="py-1">{formatMonth(row.month, "long", locale)}</td>
                <td className="py-1 text-right">{row.events}</td>
                <td className="py-1 text-right">{row.participants}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </details>
    </>
  );
}

const OUTCOME_ORDER: AttendanceOutcome[] = ["completed", "turned_back", "no_show", "arrived", "unmarked"];

const OUTCOME_COLORS: Record<AttendanceOutcome, string> = {
  completed: "bg-success",
  turned_back: "bg-warning",
  no_show: "bg-danger",
  arrived: "bg-fg-muted",
  unmarked: "bg-fg-subtle",
};

/** Целое, разбитое на части: один сегментный бар и легенда с числами. */
export function OutcomeBar({ outcomes, t, locale }: { outcomes: Dashboard["outcomes"]; t: Texts; locale: Locale }) {
  const counts = new Map(outcomes.map((o) => [o.result, o.count]));
  const parts = OUTCOME_ORDER.map((result) => ({ result, count: counts.get(result) ?? 0 })).filter((p) => p.count > 0);
  const total = parts.reduce((sum, p) => sum + p.count, 0);
  if (total === 0) return null;
  const share = (count: number) => Math.round((count / total) * 100);

  return (
    <>
      <div className="mt-6 flex h-7 gap-0.5" role="img" aria-label={parts.map((p) => `${t.outcome[p.result]}: ${p.count}`).join("; ")}>
        {parts.map((p) => (
          <div
            key={p.result}
            title={`${t.outcome[p.result]}: ${formatInteger(p.count, locale)} (${share(p.count)}%)`}
            className={`rounded ${OUTCOME_COLORS[p.result]} transition-opacity hover:opacity-80`}
            style={{ width: `${(p.count / total) * 100}%` }}
          />
        ))}
      </div>
      <ul className="mt-4 flex flex-col gap-2 text-sm">
        {parts.map((p) => (
          <li key={p.result} className="flex items-center gap-2">
            <span aria-hidden className={`size-2.5 shrink-0 rounded-full ${OUTCOME_COLORS[p.result]}`} />
            <span className="mr-auto text-fg">{t.outcome[p.result]}</span>
            <span className="tabular-nums text-fg">{formatInteger(p.count, locale)}</span>
            <span className="w-10 text-right tabular-nums text-fg-muted">{share(p.count)}%</span>
          </li>
        ))}
      </ul>
    </>
  );
}

export type BarRow = { key: string; label: string; value: number; title?: string; color?: string };

/** Ранжированные полосы: подпись над полосой, одно число на конце. */
export function BarList({ rows, locale }: { rows: BarRow[]; locale: Locale }) {
  const max = Math.max(1, ...rows.map((row) => row.value));
  return (
    <ul className="mt-4 flex flex-col gap-3">
      {rows.map((row) => (
        <li key={row.key} title={row.title}>
          <p className="truncate text-sm text-fg">{row.label}</p>
          <div className="mt-1 flex items-center gap-3">
            <div className="h-2 flex-1 rounded-full bg-surface-raised">
              <div
                className={`h-full rounded-full ${row.color ?? "bg-fg-muted"}`}
                style={{ width: `${(row.value / max) * 100}%` }}
              />
            </div>
            <span className="w-8 text-right text-sm tabular-nums text-fg">{formatInteger(row.value, locale)}</span>
          </div>
        </li>
      ))}
    </ul>
  );
}

export const CATEGORY_COLORS: Record<number, string> = {
  1: "bg-cat-1",
  2: "bg-cat-2",
  3: "bg-cat-3",
  4: "bg-cat-4",
  5: "bg-cat-5",
};
