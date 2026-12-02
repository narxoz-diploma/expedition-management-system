import type { Metadata } from "next";

import { BackLink } from "@/components/back-link";
import { CopyButton } from "@/components/copy-button";
import {
  ApplicantRow,
  InviteCodeForm,
  PhoneImportForm,
} from "@/components/members-admin";
import { buttonClass, cardClass } from "@/components/ui";
import { requireStaffPage } from "@/lib/auth-guards";
import { formatDate, pluralize } from "@/lib/hikes/format";
import { fill, getDictionary } from "@/lib/i18n/dictionary";
import { getLocale } from "@/lib/i18n/server";
import { listApplicants, listInviteCodes, listKnownPhones } from "@/lib/members";
import { formatPhone } from "@/lib/phone";

export async function generateMetadata(): Promise<Metadata> {
  return { title: getDictionary(await getLocale()).admin.admission.title, robots: { index: false } };
}

/**
 * Всё про членство: заявки, список номеров, коды семестра, гости.
 *
 * Отдельно от справочника намеренно. Раньше всё это жило на одной странице
 * с заявками, и она отвечала сразу на два разных вопроса — «как принять
 * человека» и «кто у нас есть». С 14 сентября 2026 сюда переехали и заявки:
 * они стояли в двух местах сразу (решение автора — в одном).
 */
export default async function AdmissionPage() {
  await requireStaffPage("/admin/members/admission");

  const [{ pending, guests }, phones, codes, locale] = await Promise.all([
    listApplicants(),
    listKnownPhones(),
    listInviteCodes(),
    getLocale(),
  ]);
  const dict = getDictionary(locale);
  const t = dict.admin.admission;
  const failed = dict.admin.common.failed;
  const row = (applicant: (typeof pending)[number]) => (
    <ApplicantRow key={applicant.id} applicant={applicant} t={t} failed={failed} occupationLabels={dict.occupation} />
  );

  // Есть в группе, но профиль ещё не завёл — готовый список, кому напомнить.
  const notRegistered = phones.filter((p) => !p.matched);

  return (
    <main className="mx-auto w-full max-w-3xl px-6 py-10">
      <BackLink href="/admin/members">{t.back}</BackLink>

      <h1 className="mt-4 text-2xl font-bold">{t.title}</h1>

      {/* Заявки первыми: это единственное здесь, что ждёт ответа. */}
      <Section title={fill(t.requests, { n: pending.length })}>
        {pending.length === 0 ? (
          <p className="text-fg-muted">{t.noRequests}</p>
        ) : (
          <ul className="flex flex-col gap-3">{pending.map(row)}</ul>
        )}
      </Section>

      <Section
        title={t.phonesTitle}
        hint={t.phonesHint}
      >
        <PhoneImportForm t={t} locale={locale} />

        {notRegistered.length > 0 && (
          <div className={cardClass({ dense: true, className: "mt-6" })}>
            <p className="font-medium text-fg">
              {fill(t.notRegistered, { people: pluralize(notRegistered.length, t.people, locale) })}
            </p>
            <p className="mt-1 text-sm text-fg-muted">{t.remindList}</p>
            <ul className="mt-3 flex flex-wrap gap-x-4 gap-y-1 text-sm text-fg-muted">
              {notRegistered.slice(0, 40).map((phone) => (
                <li key={phone.phone} className="whitespace-nowrap">
                  {formatPhone(phone.phone)}
                </li>
              ))}
            </ul>
            {notRegistered.length > 40 && (
              <p className="mt-2 text-sm text-fg-muted">{fill(t.andMore, { n: notRegistered.length - 40 })}</p>
            )}
            {/* Все номера, а не видимые сорок: список нужен, чтобы вставить
                его в рассылку, а переписывать номера с экрана никто не будет. */}
            <CopyButton
              text={notRegistered.map((phone) => phone.phone).join("\n")}
              label={t.copyAll}
              copiedLabel={dict.admin.common.copied}
              failedLabel={dict.admin.person.copyFailed}
              className={buttonClass({ size: "sm", className: "mt-4" })}
            />
          </div>
        )}
      </Section>

      <Section title={t.codesTitle} hint={t.codesHint}>
        <InviteCodeForm t={t} failed={failed} />

        {codes.length > 0 && (
          <ul className="mt-6 flex flex-col gap-2">
            {codes.map((code) => (
              <li
                key={code.id}
                className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1 border-b border-line pb-2"
              >
                <span className="font-mono font-medium text-fg">{code.code}</span>
                <span className="text-sm text-fg-muted">
                  {code.label && `${code.label} · `}
                  {fill(t.used, { times: pluralize(code.uses, t.times, locale) })}
                  {code.expiresAt && fill(t.until, { date: formatDate(code.expiresAt, locale) })}
                </span>
              </li>
            ))}
          </ul>
        )}
      </Section>

      {/* Свёрнуто и без главных кнопок: до 14 сентября 2026 здесь стояло 243
          оранжевых «Подтвердить» под текстом «вмешиваться обычно не нужно».
          Гость подтверждается сам после первого похода. */}
      <section className="mt-10">
        <h2 className="text-xl font-bold">{fill(t.guests, { n: guests.length })}</h2>
        <p className="mt-1 text-sm text-fg-muted">{t.guestsNote}</p>
        {guests.length > 0 && (
          <details className="mt-4 rounded-2xl bg-surface px-4 py-2">
            <summary className="flex min-h-tap cursor-pointer items-center font-semibold text-fg">
              {t.showList}
            </summary>
            <ul className="flex flex-col gap-3 pt-2 pb-3">{guests.map(row)}</ul>
          </details>
        )}
      </section>
    </main>
  );
}

function Section({
  title,
  hint,
  children,
}: {
  title: string;
  hint?: string;
  children: React.ReactNode;
}) {
  return (
    <section className="mt-10">
      <h2 className="text-xl font-bold">{title}</h2>
      {hint && <p className="mt-1 text-sm text-fg-muted">{hint}</p>}
      <div className="mt-4">{children}</div>
    </section>
  );
}
