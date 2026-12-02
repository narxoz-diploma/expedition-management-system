"use client";

import { useMemo, useState } from "react";

import { DirectoryRow } from "@/components/directory-row";
import { buttonClass, calloutClass, fieldClass } from "@/components/ui";
import {
  filterDirectory,
  type MembershipFilter,
} from "@/lib/directory-filter";
import type { DirectoryPerson } from "@/lib/directory";
import type { Dictionary } from "@/lib/i18n/dictionary";
import { fill } from "@/lib/i18n/fill";
import type { Locale } from "@/lib/i18n/locales";
import type { OccupationLabels } from "@/lib/occupation";

// Не «Участники»: так называется вся страница, где и гости, и заявки, и одно
// слово означало два разных списка.
const FILTERS: MembershipFilter[] = ["all", "member", "guest"];

/**
 * Справочник: поиск и фильтры.
 *
 * Всё на клиенте, и это не лень, а исправление. Сперва здесь стояла форма с
 * GET: запрос жил в адресе, его можно было переслать. Переслать список клуба
 * оказалось некому, а платил за это лидер — нажатием кнопки и перезагрузкой
 * страницы на каждый запрос, включая «стереть и посмотреть всех снова».
 * Строки и так все на странице, фильтровать их надо на месте.
 *
 * Отметка «в общем чате» у строки своя, и фильтр её не видит: человек,
 * отмеченный только что, остаётся на месте до перезагрузки. Иначе в режиме
 * «Не в общем чате» строка исчезала бы из-под пальца, который её нажал.
 */
export function Directory({
  people,
  truncatedAt,
  canManageRoles,
  t,
  common,
  personText,
  occupationLabels,
  orgName,
  locale,
}: {
  people: DirectoryPerson[];
  t: Dictionary["admin"]["directory"];
  common: Dictionary["admin"]["common"];
  personText: Dictionary["admin"]["person"];
  occupationLabels: OccupationLabels;
  orgName: string;
  locale: Locale;
  /** Админ организации назначает лидеров и админов. */
  canManageRoles: boolean;
  /** Потолок выборки, если она в него упёрлась; иначе клуб пришёл целиком.
      Числом, а не флагом: сам потолок живёт в lib/directory рядом с
      запросом, а тот тянет за собой next/headers и в клиент не ходит. */
  truncatedAt: number | null;
}) {
  const [query, setQuery] = useState("");
  const [status, setStatus] = useState<MembershipFilter>("all");
  const [notInChat, setNotInChat] = useState(false);

  const found = useMemo(
    () => filterDirectory(people, { query, status, notInChat }),
    [people, query, status, notInChat],
  );

  return (
    <>
      <div className="mt-8">
        <input
          type="search"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder={t.searchPlaceholder}
          aria-label={t.searchLabel}
          className={fieldClass()}
        />
      </div>

      {/* Подсветка через selected у buttonClass(), а не классами поверх:
          дописанное сверху дважды проигрывало базовым классам кнопки — см.
          комментарий к SELECTED в components/ui.ts. */}
      <div className="mt-4 flex flex-wrap gap-2">
        {FILTERS.map((filter) => (
          <button
            key={filter}
            type="button"
            aria-pressed={filter === status}
            onClick={() => setStatus(filter)}
            className={buttonClass({
              size: "sm",
              selected: filter === status,
            })}
          >
            {t.filters[filter]}
          </button>
        ))}
        {/* Режим сборки общего чата: остаются те, кого туда ещё не добавили. */}
        <button
          type="button"
          aria-pressed={notInChat}
          onClick={() => setNotInChat((on) => !on)}
          className={buttonClass({ size: "sm", selected: notInChat })}
        >
          {t.notInChat}
        </button>
      </div>

      <section className="mt-8">
        <h2 className="text-xl font-bold">
          {/* «Найдено» — только когда что-то искали: «Найдено — 279» без
              всякого поиска читалось как ответ на вопрос, которого не было. */}
          {found.length === 0
            ? t.nobody
            : fill(query || status !== "all" || notInChat ? t.found : t.everyone, { n: found.length })}
        </h2>

        {/* Обрезанная выборка обязана говорить об этом вслух: молчащий лимит
            неотличим от «человека нет в клубе» — поиск идёт по загруженным
            строкам, а не по базе. */}
        {truncatedAt !== null && (
          <p className={calloutClass({ tone: "accent", className: "mt-4 text-sm" })}>
            {fill(t.truncated, { n: truncatedAt })}
          </p>
        )}

        {found.length === 0 ? (
          <p className="mt-4 text-fg-muted">
            {query ? t.noMatch : t.emptyGroup}
          </p>
        ) : (
          <ul className="mt-4 flex flex-col gap-3">
            {found.map((person) => (
              <DirectoryRow
                key={person.id}
                person={person}
                canManageRoles={canManageRoles}
                t={t}
                common={common}
                personText={personText}
                occupationLabels={occupationLabels}
                orgName={orgName}
                locale={locale}
              />
            ))}
          </ul>
        )}
      </section>
    </>
  );
}
