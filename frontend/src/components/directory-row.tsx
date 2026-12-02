"use client";

import { useState, useTransition } from "react";

import { setClubChatStatus } from "@/app/actions/club-chat";
import { setMemberRole } from "@/app/actions/orgs";
import { Chip } from "@/components/chip";
import { buttonClass, cardClass } from "@/components/ui";
import { copyText } from "@/lib/copy";
import type { ChatStatus } from "@/lib/hikes/chat-roster";
import type { DirectoryPerson } from "@/lib/directory";
import { formatDate } from "@/lib/hikes/format";
import type { Dictionary } from "@/lib/i18n/dictionary";
import { fill } from "@/lib/i18n/fill";
import type { Locale } from "@/lib/i18n/locales";
import { describeOccupation, type OccupationLabels } from "@/lib/occupation";
import { formatPhone } from "@/lib/phone";
import { waInviteUrl } from "@/lib/wa-greeting";

/**
 * Человек в справочнике клуба.
 *
 * Кнопки те же, что на сборке чата похода, и по той же причине: механика
 * WhatsApp не меняется от того, какой это чат — добавлять по одному, а кого
 * не дали добавить, тому ссылку в личку. Отметка здесь одна на человека
 * навсегда: в общий чат клуба вступают один раз.
 */

export function DirectoryRow({
  person,
  canManageRoles,
  t,
  common,
  personText,
  occupationLabels,
  orgName,
  locale,
}: {
  person: DirectoryPerson;
  locale: Locale;
  /** От чьего имени приглашение в WhatsApp. */
  orgName: string;
  canManageRoles: boolean;
  t: Dictionary["admin"]["directory"];
  common: Dictionary["admin"]["common"];
  personText: Dictionary["admin"]["person"];
  occupationLabels: OccupationLabels;
}) {
  const [value, setValue] = useState<ChatStatus | null>(person.chatStatus);
  const [copied, setCopied] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();
  const occupation = describeOccupation(person, occupationLabels);
  const fitness = person.fitnessLevel ? personText.fitness[String(person.fitnessLevel) as "1" | "2" | "3"] : null;

  function mark(next: ChatStatus | null) {
    const previous = value;
    setValue(next);
    setError(null);

    startTransition(async () => {
      const r = await setClubChatStatus(person.id, next);
      if (!r.ok) {
        setValue(previous);
        setError(r.message ?? common.notSaved);
      }
    });
  }

  async function copyPhone() {
    if (!person.phone) return;
    setError(null);
    try {
      await copyText(person.phone);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      setError(personText.copyFailed);
    }
    mark("added");
  }

  return (
    /* Плотнее, чем была: карточка в пять строк с двумя рядами кнопок
       занимала полэкрана, и 279 человек — сотня экранов прокрутки. Имя,
       статус и походы — одной строкой, кнопки и «Подробнее» — второй. */
    <li className={cardClass({ dense: true })}>
      <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
        <p className="font-medium text-fg">{person.fullName}</p>
        <Chip>{personText.status[person.membershipStatus]}</Chip>
        {person.role !== "participant" && <Chip tone="accent">{personText.role[person.role]}</Chip>}
        {value === "added" && <Chip tone="success">{t.inChat}</Chip>}
        {value === "invited" && <Chip tone="warning">{t.waiting}</Chip>}
        {/* Самая полезная строка при наборе группы: «не ходил с марта»
            говорит больше, чем счётчик походов. */}
        <span className="text-sm text-fg-muted">
          {person.hikesCompleted > 0
            ? fill(t.hikes, { n: person.hikesCompleted }) +
              (person.hikesLed > 0 ? fill(t.led, { n: person.hikesLed }) : "")
            : t.noHikes}
          {person.lastHikeAt ? fill(t.lastHike, { date: formatDate(person.lastHikeAt, locale) }) : ""}
        </span>
      </div>

      {person.phone && (
        <div className="mt-2 flex flex-wrap items-center gap-2">
          <button
            type="button"
            disabled={pending}
            onClick={copyPhone}
            className={buttonClass({ size: "sm" })}
          >
            {copied ? common.copied : formatPhone(person.phone)}
          </button>
          {/* Текст с именем и ссылкой предзаполнен — см. lib/wa-greeting.ts:
              после набора это десятки новых номеров подряд, а одинаковый
              текст всем WhatsApp распознаёт как рассылку так же, как
              массовое добавление в группу. Ссылка одна на общий чат клуба,
              не меняется на каждого человека — в отличие от чата похода. */}
          <a
            href={waInviteUrl(person.phone, person.fullName, orgName)}
            target="_blank"
            rel="noopener noreferrer"
            onClick={() => mark("invited")}
            className={buttonClass({ size: "sm" })}
          >
            {t.message}
          </a>
          {value !== null && (
            <button
              type="button"
              disabled={pending}
              onClick={() => mark(null)}
              className={buttonClass({ variant: "ghost", size: "sm" })}
            >
              {t.unmark}
            </button>
          )}
        </div>
      )}

      {error && (
        <p role="alert" className="mt-2 text-sm text-danger">
          {error}
        </p>
      )}

      <details className="mt-1">
        <summary className="inline-flex h-tap cursor-pointer items-center text-sm text-fg-muted underline underline-offset-4">
          {common.more}
        </summary>
        <div className="flex flex-col gap-2 pb-2 text-sm text-fg-muted">
          <p className="flex flex-wrap gap-x-3">
            {occupation && <span>{occupation}</span>}
            {person.noShowCount > 0 && <span>{fill(personText.noShows, { n: person.noShowCount })}</span>}
            {person.strikes.total > 0 && (
              <span className={person.strikes.restricted ? "font-medium text-warning" : undefined}>
                {fill(person.strikes.restricted ? personText.queueOnly : personText.strikes, { n: person.strikes.total })}
              </span>
            )}
          </p>
          <p>{fill(personText.fitnessLabel, { value: fitness ?? personText.notSpecified })}</p>
          <p>{fill(personText.visitedLabel, { value: person.visitedPlaces || personText.notFilled })}</p>
          {canManageRoles && (
            <RoleControl userId={person.id} role={person.role} title={t.roleTitle} labels={personText.role} notSaved={common.notSaved} />
          )}
        </div>
      </details>
    </li>
  );
}

/** Роль в организации: лидер водит события, админ ещё и управляет людьми. */
function RoleControl({
  userId,
  role,
  title,
  labels,
  notSaved,
}: {
  userId: string;
  role: DirectoryPerson["role"];
  title: string;
  labels: Record<DirectoryPerson["role"], string>;
  notSaved: string;
}) {
  const [current, setCurrent] = useState(role);
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();

  function change(next: DirectoryPerson["role"]) {
    const previous = current;
    setCurrent(next);
    setError(null);
    startTransition(async () => {
      const result = await setMemberRole(userId, next);
      if (!result.ok) {
        setCurrent(previous);
        setError(result.message ?? notSaved);
      }
    });
  }

  return (
    <div className="mt-2">
      <p className="text-fg">{title}</p>
      <div role="radiogroup" aria-label={title} className="mt-2 flex flex-wrap gap-2">
        {(["participant", "leader", "admin"] as const).map((option) => (
          <button
            key={option}
            type="button"
            role="radio"
            aria-checked={current === option}
            disabled={pending}
            onClick={() => change(option)}
            className={buttonClass({ size: "sm", selected: current === option })}
          >
            {labels[option]}
          </button>
        ))}
      </div>
      {error && (
        <p role="alert" className="mt-2 text-sm text-danger">
          {error}
        </p>
      )}
    </div>
  );
}
