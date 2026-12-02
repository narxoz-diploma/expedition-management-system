import { notFound } from "next/navigation";

import { BackLink } from "@/components/back-link";
import { ChatParticipantRow } from "@/components/chat-participant-row";
import { CollapseDoneButton } from "@/components/collapse-done-button";
import { NoHikeAccess } from "@/components/no-hike-access";
import { calloutClass } from "@/components/ui";
import { canEditHike, requireStaffPage } from "@/lib/auth-guards";
import {
  formatDateTime,
  formatDateWithWeekday,
  pluralize,
} from "@/lib/hikes/format";
import { fill, getDictionary } from "@/lib/i18n/dictionary";
import { getLocale } from "@/lib/i18n/server";
import { getChatRoster } from "@/lib/hikes/chat";
import { listHikeLeaders } from "@/lib/hikes/leaders";
import { getHikeById } from "@/lib/hikes/queries";
import type { Hike } from "@/lib/hikes/types";
import { getCurrentOrg } from "@/lib/org";
import { formatPhone } from "@/lib/phone";

/**
 * Сборка чата похода в WhatsApp.
 *
 * Отдельной страницей, а не блоком в ростере: лидер уходит в WhatsApp и
 * возвращается на каждого человека, и проматывать снаряжение, отметки явки и
 * экстренные контакты двадцать пять раз — это ровно та работа, ради экономии
 * которой экран и сделан.
 *
 * Ссылки на чат здесь нет и не будет. Ссылка-приглашение уходит по рукам, и
 * в чате оказывается кто угодно; добавление по номеру из ростера личность
 * подтверждает само — номер взят из профиля того, кто записался.
 */
export async function generateMetadata() {
  return { title: getDictionary(await getLocale()).admin.chat.title, robots: { index: false } };
}

export default async function HikeChatPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  const profile = await requireStaffPage(`/admin/hikes/${id}/chat`);

  const hike = await getHikeById(id);
  if (!hike) notFound();

  const [leaders, locale] = await Promise.all([listHikeLeaders(hike.id), getLocale()]);
  const dict = getDictionary(locale).admin;
  const t = dict.chat;

  // До чтения состава, как и на ростере: постороннему лидеру политика отдаёт
  // только его собственную запись, и страница показала бы обрезок как правду.
  if (!canEditHike(profile, hike.leaderId, leaders.map((l) => l.id))) {
    return (
      <NoHikeAccess
        what="chat"
        leaderNames={leaders.map((l) => l.fullName)}
      />
    );
  }

  const [roster, org] = await Promise.all([getChatRoster(hike.id, profile.id), getCurrentOrg()]);
  const orgName = org?.name ?? "Expeditions";
  const now = new Date();
  const stillOpen = registrationOpen(hike, now);
  const past = now > new Date(hike.startsAt);

  return (
    <main className="mx-auto w-full max-w-3xl px-6 py-10">
      <BackLink href={`/admin/hikes/${hike.id}`}>{dict.common.hikeGroup}</BackLink>

      <h1 className="mt-6 text-2xl font-bold">{t.title}</h1>
      <p className="mt-2 text-fg-muted">
        {hike.routeName ?? hike.title}, {formatDateWithWeekday(hike.startsAt, false, locale)}
      </p>

      {/* Свёрнуто: инструкция нужна при первой сборке, а дальше пять строк
          над списком мешали каждый раз. */}
      <details className="mt-4 max-w-2xl rounded-2xl bg-surface px-4 py-2">
        <summary className="flex min-h-tap cursor-pointer items-center font-semibold text-fg">
          {t.howTo}
        </summary>
        <p className="pb-3 text-fg-muted">{t.howToText}</p>
      </details>

      {stillOpen && (
        <p className={calloutClass({ tone: "warning", className: "mt-6 text-sm" })}>
          {hike.registrationClosesAt
            ? fill(t.stillOpenUntil, { date: formatDateTime(hike.registrationClosesAt, locale) })
            : t.stillOpen}
        </p>
      )}

      {/* Только до выхода: после похода чат отработал, и красный блок
          «убрать» тревожил ни о чём. */}
      {roster.toRemove.length > 0 && !past && (
        <section className={calloutClass({ tone: "danger", className: "mt-6" })}>
          <h2 className="font-medium text-fg">
            {fill(t.toRemove, { people: pluralize(roster.toRemove.length, t.people, locale) })}
          </h2>
          {/* Сайт из WhatsApp никого не удалит — он может только сказать
              кого. Номер здесь затем, что в группе людей ищут по нему:
              имя в WhatsApp человек пишет какое хочет. */}
          <p className="mt-2 text-sm text-fg-muted">{t.toRemoveNote}</p>
          <ul className="mt-4 flex flex-col gap-2">
            {roster.toRemove.map((person) => (
              <li key={person.userId} className="text-sm text-fg">
                {person.fullName}
                {person.phone && (
                  <span className="whitespace-nowrap text-fg-muted"> · {formatPhone(person.phone)}</span>
                )}
              </li>
            ))}
          </ul>
        </section>
      )}

      {/* Прогресс, а не строчка текста: «18 из 25» — единственное число,
          ради которого на экран возвращаются, и набранное тем же серым, что
          и всё остальное, оно терялось. */}
      <section className="mt-8">
        <div className="flex flex-wrap items-baseline justify-between gap-x-3">
          <p className="font-medium text-fg">
            {fill(t.inChat, { done: roster.done.length, total: roster.total })}
          </p>
          {roster.active.length > 0 && (
            <p className="text-sm text-fg-muted">
              {fill(t.left, { n: roster.active.length })}
            </p>
          )}
        </div>
        <div
          role="progressbar"
          aria-valuenow={roster.done.length}
          aria-valuemin={0}
          aria-valuemax={roster.total}
          aria-label={t.progressLabel}
          className="mt-2 h-1.5 overflow-hidden rounded-full bg-surface-muted"
        >
          <div
            className="h-full bg-success"
            style={{
              width: `${roster.total === 0 ? 0 : Math.round((roster.done.length / roster.total) * 100)}%`,
            }}
          />
        </div>
        {roster.waiting.length > 0 && (
          <p className="mt-2 text-sm text-warning">
            {fill(t.waiting, { people: pluralize(roster.waiting.length, t.waitingPeople, locale) })}
          </p>
        )}
      </section>

      <section className="mt-10">
        {/* Заголовок не называет состояние людей в списке.
            «Ещё не в чате» врал ровно с той секунды, как лидер кого-то
            отмечал: отмеченная строка остаётся здесь до обновления, и
            подпись под заголовком говорит об этом прямо, вместо того чтобы
            выдавать это за порядок вещей. */}
        <h2 className="text-xl font-bold">
          {roster.active.length === 0 ? t.allIn : t.building}
        </h2>
        {roster.active.length > 0 && (
          <p className="mt-1 flex flex-wrap items-baseline gap-x-2 text-sm text-fg-muted">
            <span>{t.staysNote}</span>
            <CollapseDoneButton label={dict.hikeActions.collapseDone} pendingLabel={dict.hikeActions.refreshing} />
          </p>
        )}
        {/* «Все в чате» уже сказано заголовком и счётчиком — третьей строки
            «Добавлять больше некого» не нужно. */}
        {roster.active.length === 0 ? (
          roster.total === 0 && (
            <p className="mt-4 text-fg-muted">{t.nobody}</p>
          )
        ) : (
          <ul className="mt-4 flex flex-col gap-4">
            {roster.active.map((person) => (
              <ChatParticipantRow
                key={person.userId}
                hikeId={hike.id}
                userId={person.userId}
                name={person.fullName}
                phone={person.phone}
                current={person.chatStatus}
                since={person.chatStatusAt}
                unaware={person.unaware}
                isLeader={person.asLeader}
                t={t}
                locale={locale}
                orgName={orgName}
              />
            ))}
          </ul>
        )}
      </section>

      {/* Свёрнуто нативным details: раскрытие без единой строчки JS, и оно
          работает, пока страница ещё не ожила. Разбивка считается при
          загрузке — отмеченная сейчас строка остаётся на месте до следующего
          захода, иначе она уезжала бы из-под пальца в момент нажатия. */}
      {roster.done.length > 0 && (
        <details className="mt-10 rounded-2xl bg-surface px-4 py-2">
          <summary className="flex min-h-tap cursor-pointer items-center font-semibold text-fg">
            {fill(t.done, { n: roster.done.length })}
          </summary>
          <ul className="mt-3 flex flex-col gap-2">
            {roster.done.map((person) => (
              <ChatParticipantRow
                key={person.userId}
                hikeId={hike.id}
                userId={person.userId}
                name={person.fullName}
                phone={person.phone}
                current={person.chatStatus}
                since={person.chatStatusAt}
                unaware={person.unaware}
                isLeader={person.asLeader}
                t={t}
                locale={locale}
                orgName={orgName}
              />
            ))}
          </ul>
        </details>
      )}

      {/* Лист ожидания в чат не идёт вовсе: там те, кто идёт. Стоящий в
          очереди попадёт сюда, если место освободится, — уже с пометкой
          «ещё не знает». */}
    </main>
  );
}

/**
 * Запись ещё идёт — значит состав будет меняться.
 *
 * Повторяет проверки register_for_hike(), как и closedReason() на карточке
 * похода: решает всё равно база, но лидеру надо сказать заранее, что
 * собранный сейчас чат придётся дополнять.
 */
function registrationOpen(hike: Hike, now: Date): boolean {
  if (hike.status !== "published") return false;
  if (now > new Date(hike.startsAt)) return false;
  if (hike.registrationClosesAt && now > new Date(hike.registrationClosesAt)) {
    return false;
  }
  return true;
}
