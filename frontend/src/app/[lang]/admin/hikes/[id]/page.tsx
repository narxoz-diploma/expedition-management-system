import Link from "@/components/link";
import { notFound } from "next/navigation";

import { BackLink } from "@/components/back-link";
import {
  ExcuseStrikeButton,
  RemoveParticipantButton,
  TakeFromWaitlistButton,
} from "@/components/attendance-control";
import { CancelHikeControl } from "@/components/cancel-hike-control";
import { Chip } from "@/components/chip";
import { CopyButton } from "@/components/copy-button";
import { HikePhotosEditor } from "@/components/hike-photos-editor";
import {
  DeleteDraftControl,
  PublishHikeButton,
  UnpublishHikeControl,
} from "@/components/hike-status-controls";
import { NoHikeAccess } from "@/components/no-hike-access";
import { buttonClass, calloutClass, cardClass, type ChipTone } from "@/components/ui";
import { canEditHike, requireStaffPage } from "@/lib/auth-guards";
import { buildAnnounce, buildCancellationAnnounce } from "@/lib/hikes/announce";
import {
  formatDateTime,
  formatDateWithWeekday,
  formatTime,
  pluralize,
} from "@/lib/hikes/format";
import {
  attendancePhase,
  attendanceProgress,
} from "@/lib/hikes/attendance-progress";
import { attendanceOpensAt, canMarkAttendance } from "@/lib/hikes/attendance-window";
import { hubPhase, type HubPhase } from "@/lib/hikes/hub-phase";
import { listHikeLeaders } from "@/lib/hikes/leaders";
import { getMeetingPoint } from "@/lib/hikes/meeting-point";
import { getHikeById } from "@/lib/hikes/queries";
import { getRoster, type RosterEntry } from "@/lib/hikes/roster";
import { cancellationCutoff } from "@/lib/hikes/cancel-cutoff";
import { spotsLeft, type Hike } from "@/lib/hikes/types";
import { waSpotOfferUrl } from "@/lib/wa-greeting";
import { getHikeExcuses, getStrikeSettings } from "@/lib/strikes-queries";
import { formatPhone } from "@/lib/phone";
import { listHikePhotos } from "@/lib/photos/queries";
import { getSiteUrl } from "@/lib/site";
import { getCurrentOrg } from "@/lib/org";
import { describeOccupation, type OccupationLabels } from "@/lib/occupation";
import { fill, getDictionary, type Dictionary } from "@/lib/i18n/dictionary";
import type { Locale } from "@/lib/i18n/locales";
import { getLocale } from "@/lib/i18n/server";

type GroupText = Dictionary["admin"]["group"];

export async function generateMetadata() {
  return { title: getDictionary(await getLocale()).admin.group.metaTitle, robots: { index: false } };
}

/**
 * Экран группы — по фазам похода.
 *
 * До 14 сентября 2026 он был одинаковым в любой момент жизни похода: анонс,
 * выгрузка, чат, явка, состав, фото и отмена — всегда все и в одном порядке.
 * У прошедшего оставались «Снять с похода» и плашка про согласие родителей, у
 * будущего — загрузка фотографий, у черновика не было кнопки публикации.
 * Решение автора — полностью по фазам (lib/hikes/hub-phase.ts): наверху дело
 * текущей фазы, остального в ней нет. Довод против — «кнопки переезжают,
 * лидер запомнил, где что» — автор снял сам.
 */
export default async function HikeRosterPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  const profile = await requireStaffPage(`/admin/hikes/${id}`);

  const hike = await getHikeById(id);
  if (!hike) notFound();

  const [leaders, locale, org] = await Promise.all([listHikeLeaders(hike.id), getLocale(), getCurrentOrg()]);
  const dict = getDictionary(locale);
  const t = dict.admin.group;
  const actionsText = dict.admin.hikeActions;
  const controls = dict.admin.attendanceControls;

  // Проверка нужна именно здесь, до чтения ростера.
  //
  // Политика registrations_read отдаёт постороннему лидеру только его
  // собственную запись — база в этом права. Но страница показывала длину
  // этого урезанного списка как «Идут — 1 из 10», то есть выдавала обрезок
  // за правду. Молча недосчитаться людей хуже, чем честно отказать.
  if (!canEditHike(profile, hike.leaderId, leaders.map((l) => l.id))) {
    return (
      <NoHikeAccess
        what="group"
        leaderNames={leaders.map((l) => l.fullName)}
      />
    );
  }

  const now = new Date();
  const hub = hubPhase(hike, now);
  // По часам, а не по фазе: день выхода длится ещё два часа после старта
  // (сбор с опоздавшими), но снимать с похода, отменять его и собирать чат
  // после старта уже незачем.
  const beforeStart =
    (hub === "recruiting" || hub === "departure") &&
    now.getTime() < new Date(hike.startsAt).getTime();
  const canMark = canMarkAttendance(hike.startsAt, now);
  const phase = attendancePhase(hike.startsAt, now);
  // После закрытия записи очередь сама не двигается: освободившееся место
  // стоит, пока лидер не возьмёт кого-то руками.
  const queueFrozen = now > new Date(cancellationCutoff(hike));
  const freeSpots = spotsLeft(hike);
  // Очередь нужна и в первые часы после выхода: человек из неё может прийти
  // на сбор, и взять его — тот же случай.
  const showWaitlist = beforeStart || hub === "departure";
  const offer = {
    title: hike.routeName ?? hike.title,
    dateLabel: formatDateWithWeekday(hike.startsAt),
  };
  // Общие для всех строк участника тексты и язык - одним пропсом.
  const rowText = {
    t,
    person: dict.admin.person,
    controls,
    common: dict.admin.common,
    occupation: dict.occupation,
    locale,
    orgName: org?.name ?? "Expeditions",
  };

  const [roster, strikeSettings, excuses] = await Promise.all([
    getRoster(hike.id, hike.startsAt, hike.category),
    getStrikeSettings(),
    getHikeExcuses(hike.id),
  ]);
  // Кто получил отметку на этом походе — лидеру снять её, если причина
  // уважительная. Снятые лидером записи и отмены из очереди сюда не попадают:
  // отметок за них не бывает (cancelled_by_leader, was_late_cancel).
  const offenders = [
    ...roster.cancelled
      .filter((entry) => entry.wasLateCancel && !entry.cancelledByLeader)
      .map((entry) => ({ entry, kind: "late_cancel" as const })),
    ...roster.confirmed
      .filter((entry) => entry.attendance === "no_show")
      .map((entry) => ({ entry, kind: "no_show" as const })),
  ];
  const photos = await listHikePhotos(hike.id);
  // Лидеру адрес отдаётся всегда — он же его и писал. Проверку делает база:
  // доступ определяется составом похода, а не тем, что мы на экране админки.
  const meeting = await getMeetingPoint(hike.id);
  const minors = roster.confirmed.filter((entry) => entry.isMinor);
  // Отметки живут на своём экране, а здесь — только их счёт: сколько
  // осталось, видно до перехода.
  const attendance = attendanceProgress(
    roster.confirmed.map((entry) => entry.attendance),
    phase,
  );
  const gearSummary = summarizeGear(roster.confirmed, t);
  // Участники в любом статусе, без лидеров: от них зависит, можно ли
  // удалить черновик (delete_draft_hike() считает так же).
  const participantsCount =
    roster.confirmed.length + roster.waitlist.length + roster.cancelled.length;
  const chip = hubChip(hub, hike.status, t, dict.admin.common);

  // Состояние явки одной строкой. Жёлтым — только то, к чему лидер обязан
  // вернуться.
  const attendanceHint: { text: string; warn: boolean } =
    roster.confirmed.length === 0
      ? { text: t.hintNobody, warn: false }
      : !canMark
        ? { text: fill(t.hintOpens, { date: formatDateTime(attendanceOpensAt(hike.startsAt), locale) }), warn: false }
        : attendance.unresolved > 0
          ? phase === "outcome" && attendance.arrived > 0
            ? { text: fill(t.hintOutcome, { n: attendance.unresolved }), warn: true }
            : { text: fill(t.hintMarked, { marked: attendance.marked, total: attendance.total }), warn: true }
          : { text: t.hintAll, warn: false };

  // Анонс — дело набора. У черновика ссылка ведёт в никуда для всех, кроме
  // лидеров; в день выхода звать уже поздно.
  const announce =
    hub === "recruiting"
      ? buildAnnounce(hike, `${await getSiteUrl()}/hikes/${hike.slug}`, meeting)
      : null;

  // Отменённый поход показывает не анонс, а объявление об отмене: это его
  // единственное оставшееся дело — сказать группе.
  const cancellation = hub === "cancelled" ? buildCancellationAnnounce(hike) : null;

  const outcomePending =
    hub === "outcome" && roster.confirmed.length > 0 && attendance.unresolved > 0;

  return (
    <main className="mx-auto w-full max-w-3xl px-6 py-10">
      <BackLink href="/admin/hikes">{t.back}</BackLink>

      {/* Статус и путь на публичную страницу — первой строкой: без статуса
          черновик, набор и прошедший поход выглядели одинаково, а с
          публичной страницы сюда и отсюда туда пройти было нельзя. */}
      <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
        <Chip tone={chip.tone}>{chip.label}</Chip>
        <Link
          href={`/hikes/${hike.slug}`}
          className="inline-flex min-h-tap items-center text-sm font-semibold text-fg-muted hover:text-fg"
        >
          {t.publicPage}
        </Link>
      </div>

      <h1 className="mt-3 text-2xl font-bold">{hike.routeName ?? hike.title}</h1>
      <p className="mt-2 text-fg-muted">
        {fill(t.startsLine, {
          date: formatDateWithWeekday(hike.startsAt, false, locale),
          time: formatTime(hike.startsAt, locale),
        })}
        {meeting.point && ` · ${meeting.point}`}
      </p>

      {hub !== "cancelled" && <PhaseSteps current={hub} t={t} />}

      {/* ---------- Главное дело фазы ---------- */}

      {hub === "draft" && (
        <section className={cardClass({ className: "mt-8" })}>
          <h2 className="text-lg font-bold">{t.draftTitle}</h2>
          <p className="mt-2 text-fg-muted">{t.draftText}</p>
          <div className="mt-4">
            <PublishHikeButton hikeId={hike.id} t={actionsText} />
          </div>
        </section>
      )}

      {/*
        Анонс — главное дело набора и единственная акцентная кнопка фазы.

        По PRD §9 именно эта кнопка решает, станут ли другие лидеры
        пользоваться сайтом: сообщение в группу лидер напишет в любом случае,
        и вопрос только в том, напишет он его руками или получит готовым.
        Текст цитирует живые числа — «свободно N мест из M», — и копировать
        его надо там, где эти числа видны.
      */}
      {announce && (
        <section className={cardClass({ className: "mt-8" })}>
          <h2 className="text-lg font-bold">{t.announceTitle}</h2>
          <p className="mt-2 text-fg-muted">{t.announceNote}</p>

          {/* Текст на виду, а не только в буфере. Во встроенном браузере
              мессенджера копирование может не сработать — там же, откуда
              лидер и копирует, — и тогда единственный выход выделить его
              руками. Заодно видно, что именно уйдёт в чат. */}
          {/* break-words обязателен: в анонс попадает ссылка на точку сбора,
              а это один длинный кусок без пробелов. Без переноса он уезжает
              за край и тянет за собой всю страницу — на 375px проверено,
              было 502px прокрутки вбок. */}
          <p className="mt-4 rounded-xl bg-surface-raised p-4 text-sm break-words whitespace-pre-line text-fg-muted">
            {announce}
          </p>

          <CopyButton
            text={announce}
            label={t.copyAnnounce}
            copiedLabel={t.copiedPaste}
            failedLabel={actionsText.copyFailed}
            className={buttonClass({
              variant: "primary",
              block: true,
              className: "mt-4",
            })}
          />
        </section>
      )}

      {hub === "departure" && (
        <section className={cardClass({ className: "mt-8" })}>
          <h2 className="text-lg font-bold">{t.departureTitle}</h2>
          {/* Свободное место при живой очереди — первое, что лидер должен
              увидеть: сайт его больше не заполнит, а до выхода считанные
              часы. */}
          {queueFrozen && freeSpots > 0 && roster.waitlist.length > 0 && (
            <p className={calloutClass({ tone: "warning", compact: true, className: "mt-3 text-sm" })}>
              {fill(t.frozenSpots, { free: freeSpots, queue: roster.waitlist.length })}{" "}
              <a href="#waitlist" className="underline underline-offset-4">
                {t.frozenLink}
              </a>
            </p>
          )}
          {canMark ? (
            <>
              <p className="mt-2 text-fg-muted">{fill(t.markPrompt, { hint: attendanceHint.text })}</p>
              <Link
                href={`/admin/hikes/${hike.id}/attendance`}
                className={buttonClass({ variant: "primary", block: true, className: "mt-4" })}
              >
                {t.markAttendance}
              </Link>
            </>
          ) : (
            /* До открытия отметок главное — список: на маршруте связи нет,
               и скачать его надо, пока она есть. */
            <>
              <p className="mt-2 text-fg-muted">
                {fill(t.downloadPrompt, { date: formatDateTime(attendanceOpensAt(hike.startsAt), locale) })}
              </p>
              <a
                href={`/admin/hikes/${hike.id}/export`}
                data-no-progress
                className={buttonClass({ variant: "primary", block: true, className: "mt-4" })}
              >
                {t.downloadXlsx}
              </a>
            </>
          )}
        </section>
      )}

      {hub === "outcome" && (
        <section className={cardClass({ className: "mt-8" })}>
          {outcomePending ? (
            <>
              <h2 className="text-lg font-bold">{t.outcomeTitle}</h2>
              <p className={`mt-2 ${attendanceHint.warn ? "text-warning" : "text-fg-muted"}`}>
                {sentence(attendanceHint.text)}. {t.outcomeNote}
              </p>
              <Link
                href={`/admin/hikes/${hike.id}/attendance`}
                className={buttonClass({ variant: "primary", block: true, className: "mt-4" })}
              >
                {t.markOutcome}
              </Link>
            </>
          ) : (
            <>
              <h2 className="text-lg font-bold">{t.doneTitle}</h2>
              <p className="mt-2 text-fg-muted">
                {roster.confirmed.length === 0 ? t.noParticipants : t.allDone}
                {photos.length === 0 && t.addPhotos}
              </p>
            </>
          )}
        </section>
      )}

      {cancellation && (
        <section className={calloutClass({ tone: "danger", className: "mt-8" })}>
          <h2 className="text-lg font-bold">{t.cancelledTitle}</h2>
          <p className="mt-2 text-fg-muted">{t.cancelledNote}</p>

          <p className="mt-4 rounded-xl bg-surface-raised p-4 text-sm break-words whitespace-pre-line text-fg-muted">
            {cancellation}
          </p>

          <CopyButton
            text={cancellation}
            label={t.copyCancellation}
            copiedLabel={t.copiedPaste}
            failedLabel={actionsText.copyFailed}
            className={buttonClass({
              variant: "primary",
              block: true,
              className: "mt-4",
            })}
          />
        </section>
      )}

      {/* ---------- Остальные дела фазы ---------- */}

      {hub !== "cancelled" && (
        <nav
          aria-label={t.actionsLabel}
          className="mt-4 divide-y divide-line rounded-2xl bg-surface px-4"
        >
          {/* Явка — отдельным экраном: её отмечают стоя на морозе, и
              снаряжение с контактами там только мешают. Строкой — когда она не
              главное дело фазы: до открытия отметок и после итога. */}
          {hub === "departure" && !canMark && (
            <ActionRow
              href={`/admin/hikes/${hike.id}/attendance`}
              title={t.attendance}
              hint={attendanceHint.text}
            />
          )}
          {hub === "outcome" && !outcomePending && roster.confirmed.length > 0 && (
            <ActionRow
              href={`/admin/hikes/${hike.id}/attendance`}
              title={t.attendance}
              hint={t.attendanceFix}
            />
          )}
          {/* Сборка чата — отдельным экраном: там лидер уходит в WhatsApp и
              возвращается на каждого человека. Нужна, пока поход впереди. */}
          {beforeStart && (
            <ActionRow
              href={`/admin/hikes/${hike.id}/chat`}
              title={t.chat}
              hint={t.chatHint}
            />
          )}
          {/* data-no-progress: ответ — файл, адрес страницы не меняется. */}
          {(hub === "recruiting" || (hub === "departure" && canMark)) && (
            <ActionRow
              href={`/admin/hikes/${hike.id}/export`}
              download
              title={t.downloadXlsx}
              hint={hub === "recruiting" ? t.xlsxBefore : t.xlsxHint}
            />
          )}
          <ActionRow
            href={`/admin/hikes/${hike.id}/edit`}
            title={t.edit}
            hint={t.editHint}
          />
        </nav>
      )}

      {/* Фотографии после похода — сразу за делами: за ними и приходят. */}
      {hub === "outcome" && <HikePhotosEditor hikeId={hike.id} photos={photos} t={dict.admin.photos} />}

      {/* Согласие родителей нужно до выхода; после — это шум. */}
      {beforeStart && minors.length > 0 && (
        <p className={calloutClass({ tone: "warning", className: "mt-8 text-sm" })}>
          {fill(t.minors, { n: pluralize(minors.length, t.minorsCount, locale) })}
        </p>
      )}

      {/* ---------- Группа ---------- */}

      {/* Лидеры — одним блоком. Раньше их было два: «Ведут» карточками сверху
          и «Кто ведёт» именами в самом низу, со ссылкой на правку. */}
      {roster.leaders.length > 0 && (
        <section className="mt-10">
          <div className="flex flex-wrap items-baseline justify-between gap-x-4">
            <h2 className="text-xl font-bold">{fill(t.leaders, { n: roster.leaders.length })}</h2>
            <Link
              href={`/admin/hikes/${hike.id}/edit`}
              className="inline-flex min-h-tap items-center text-sm font-semibold text-accent-500"
            >
              {t.changeTeam}
            </Link>
          </div>
          <p className="text-fg-muted">{t.leadersNote}</p>
          <ul className="mt-4 flex flex-col gap-4">
            {roster.leaders.map((entry) => (
              <Participant
                key={entry.userId}
                entry={entry}
                hikeId={hike.id}
                category={hike.category}
                showGear={false}
                canRemove={false}
                queueFrozen={queueFrozen}
                text={rowText}
              />
            ))}
          </ul>
        </section>
      )}

      {(hub !== "draft" || participantsCount > 0) && (
        <section className="mt-10">
          <h2 className="text-xl font-bold">
            {beforeStart
              ? fill(t.going, { n: roster.confirmed.length, capacity: hike.capacity })
              : fill(t.wereSigned, { n: roster.confirmed.length })}
          </h2>
          {beforeStart && (
            <p className="mt-1 text-fg-muted">
              {fill(t.onRoute, { n: roster.confirmed.length + roster.leaders.length })}
              {roster.leaders.length > 0 && t.withLeaders}.
            </p>
          )}
          {/* Сводка, чтобы масштаб был виден до прокрутки: в группе на
              двадцать человек проблема иначе находится только перелистыванием.
              После выхода снаряжение уже не собрать — сводка не нужна. */}
          {beforeStart && gearSummary && (
            <p className="mt-1 text-fg-muted">{fill(t.gear, { summary: gearSummary })}</p>
          )}
          {roster.confirmed.length === 0 ? (
            <p className="mt-3 text-fg-muted">
              {beforeStart ? t.nobodyYet : t.nobodyWas}
            </p>
          ) : (
            <ul className="mt-4 flex flex-col gap-4">
              {roster.confirmed.map((entry) => (
                <Participant
                  key={entry.userId}
                  entry={entry}
                  hikeId={hike.id}
                  category={hike.category}
                  showGear={beforeStart}
                  canRemove={beforeStart}
                  queueFrozen={queueFrozen}
                  text={rowText}
                />
              ))}
            </ul>
          )}
        </section>
      )}

      {showWaitlist && roster.waitlist.length > 0 && (
        <section id="waitlist" className="mt-10 scroll-mt-4">
          <h2 className="text-xl font-bold">
            {fill(t.waitlist, { n: roster.waitlist.length })}
          </h2>
          <p className="mt-1 text-fg-muted">
            {!queueFrozen
              ? t.waitlistAuto
              : freeSpots > 0
                ? fill(t.waitlistFrozenFree, { n: freeSpots })
                : t.waitlistFrozen}
          </p>
          <ul className="mt-4 flex flex-col gap-4">
            {roster.waitlist.map((entry) => (
              <Participant
                key={entry.userId}
                entry={entry}
                hikeId={hike.id}
                category={hike.category}
                waiting
                showGear
                canRemove={beforeStart}
                queueFrozen={queueFrozen}
                take={queueFrozen && freeSpots > 0 ? offer : null}
                text={rowText}
              />
            ))}
          </ul>
        </section>
      )}

      {/* Отметки за этот поход — в любой фазе: поздние отмены случаются до
          выхода, неявки — на сборе, а узнаёт лидер о причине и позже. Пока
          дата отсчёта в настройках не вписана, отметки ни на что не влияют,
          и блока нет. */}
      {strikeSettings?.active && offenders.length > 0 && (
        <section className="mt-10">
          <h2 className="text-xl font-bold">{t.strikesTitle}</h2>
          <p className="mt-1 text-fg-muted">
            {fill(t.strikesNote, {
              late: pluralize(strikeSettings.lateCancelWeight, t.strikesCount, locale),
              noShow: pluralize(strikeSettings.noShowWeight, t.strikesCount, locale),
            })}
          </p>
          <ul className="mt-4 flex flex-col gap-3">
            {offenders.map(({ entry, kind }) => (
              <li
                key={`${entry.userId}:${kind}`}
                className={cardClass({ dense: true, className: "flex flex-wrap items-center justify-between gap-x-4 gap-y-1" })}
              >
                <span className="text-fg">
                  {entry.fullName}
                  <span className="ml-2 text-sm text-fg-muted">
                    {kind === "no_show" ? t.noShow : t.lateCancel}
                  </span>
                </span>
                <ExcuseStrikeButton
                  hikeId={hike.id}
                  userId={entry.userId}
                  kind={kind}
                  excused={excuses.has(`${entry.userId}:${kind}`)}
                  t={controls}
                />
              </li>
            ))}
          </ul>
        </section>
      )}

      {/* Отменившиеся — свёрнуто: это не участники, действий с ними нет, а
          список бывает длиннее самой группы (на «Горельнике» — 23 против 20).
          Нужны до выхода — убрать человека из чата похода; после — нет. */}
      {beforeStart && roster.cancelled.length > 0 && (
        <details className="mt-10 rounded-2xl bg-surface px-4 py-3">
          <summary className="flex min-h-tap cursor-pointer items-center font-semibold text-fg">
            {fill(t.cancelledList, { n: roster.cancelled.length })}
          </summary>
          <p className="text-sm text-fg-muted">{t.cancelledListNote}</p>
          <ul className="mt-3 flex flex-col gap-3 pb-2">
            {roster.cancelled.map((entry) => (
              <li key={entry.userId}>
                <p className="font-medium text-fg">{entry.fullName}</p>
                <p className="mt-0.5 text-sm text-fg-muted">
                  {/* Без рода: «Отменил 13 сентября» стояло у всех подряд. */}
                  {entry.cancelledAt
                    ? fill(t.cancelledAt, { date: formatDateTime(entry.cancelledAt, locale) })
                    : t.cancelledNoDate}
                  {entry.phone && (
                    <span className="whitespace-nowrap">
                      {" · "}
                      {formatPhone(entry.phone)}
                    </span>
                  )}
                </p>
                {/* Поздняя отмена — не упрёк, а факт для набора следующей
                    группы. «Убран лидером» — чтобы снятие не читалось как
                    отказ самого человека: до 21 сентября 2026 их было не
                    отличить. */}
                {entry.cancelledByLeader ? (
                  <p className="mt-0.5 text-sm text-fg-muted">{t.removedByLeader}</p>
                ) : (
                  entry.wasLateCancel && (
                    <p className="mt-0.5 text-sm text-warning">
                      {t.lateNote}
                    </p>
                  )
                )}
              </li>
            ))}
          </ul>
        </details>
      )}

      {/* Обложку можно поставить и заранее — но это не дело набора, поэтому
          внизу, а не наверху, как после похода. */}
      {(hub === "draft" || hub === "recruiting") && (
        <HikePhotosEditor hikeId={hike.id} photos={photos} t={dict.admin.photos} />
      )}

      {/* ---------- Опасные действия ---------- */}

      {hub === "draft" && (
        <section className="mt-10 border-t border-line pt-6">
          {participantsCount === 0 && photos.length === 0 ? (
            <DeleteDraftControl hikeId={hike.id} t={actionsText} />
          ) : (
            <p className="text-sm text-fg-muted">
              {participantsCount > 0 ? t.cantDeleteSignups : t.cantDeletePhotos}
            </p>
          )}
        </section>
      )}

      {beforeStart && (
        /* Разный вес и воздух между ними: снятие с публикации обратимо и
           касается только сайта, отмена — насовсем и для всей группы. Две
           одинаковые красные кнопки вплотную читались как одно и то же
           (замечание автора, 14 сентября 2026). */
        <section className="mt-14 flex flex-col gap-8 border-t border-line pt-8">
          {hub === "recruiting" && (
            <div className="flex flex-col items-start gap-2">
              <p className="text-sm text-fg-muted">{t.unpublishHint}</p>
              <UnpublishHikeControl hikeId={hike.id} t={actionsText} />
            </div>
          )}
          <div className="flex flex-col items-start gap-2">
            <p className="text-sm text-fg-muted">{t.cancelHint}</p>
            <CancelHikeControl hikeId={hike.id} t={actionsText} />
          </div>
        </section>
      )}
    </main>
  );
}

const STEPS: Exclude<HubPhase, "cancelled">[] = ["draft", "recruiting", "departure", "outcome"];

/** Полоска фаз: где поход сейчас и что его ждёт. */
function PhaseSteps({ current, t }: { current: Exclude<HubPhase, "cancelled">; t: GroupText }) {
  const index = STEPS.indexOf(current);

  return (
    <ol aria-label={t.stepsLabel} className="mt-5 grid grid-cols-4 gap-1.5">
      {STEPS.map((step, i) => (
        <li key={step} aria-current={i === index ? "step" : undefined}>
          <span
            className={`block h-1 rounded-full ${
              i < index ? "bg-fg-muted" : i === index ? "bg-accent-500" : "bg-surface-raised"
            }`}
          />
          <span
            className={`mt-1.5 block text-xs font-semibold ${
              i === index ? "text-fg" : "text-fg-muted"
            }`}
          >
            {t.steps[step]}
          </span>
        </li>
      ))}
    </ol>
  );
}

/** Чип статуса по фазе: у прошедшего без итога — жёлтый, к нему надо вернуться. */
function hubChip(
  hub: HubPhase,
  status: Hike["status"],
  t: GroupText,
  common: Dictionary["admin"]["common"],
): { label: string; tone: ChipTone } {
  switch (hub) {
    case "draft":
      return { label: common.status.draft, tone: "accent" };
    case "recruiting":
      return { label: common.status.published, tone: "success" };
    case "departure":
      return { label: t.chipDeparture, tone: "accent" };
    case "outcome":
      return status === "completed"
        ? { label: common.status.completed, tone: "neutral" }
        : { label: common.needsOutcome, tone: "warning" };
    case "cancelled":
      return { label: common.status.cancelled, tone: "danger" };
  }
}

/** Первая буква заглавная — подсказка явки пишется со строчной для строк списка. */
function sentence(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}

/**
 * Одна строка сводки по снаряжению, или null, если говорить не о чем.
 *
 * Каждый человек попадает ровно в одну корзину, по убыванию важности:
 * пересекающиеся счётчики в сводке читаются хуже, чем отсутствие сводки.
 */
function summarizeGear(entries: RosterEntry[], t: GroupText): string | null {
  let missing = 0;
  let promised = 0;
  let unknown = 0;

  for (const entry of entries) {
    if (entry.gear === null) unknown += 1;
    else if (entry.gear.missing.length > 0) missing += 1;
    else if (entry.gear.promised.length > 0) promised += 1;
  }

  const parts = [
    missing > 0 && fill(t.gearMissing, { n: missing }),
    promised > 0 && fill(t.gearPromised, { n: promised }),
    unknown > 0 && fill(t.gearUnknown, { n: unknown }),
  ].filter(Boolean);

  return parts.length > 0 ? parts.join(", ") : null;
}

/**
 * Строка участника.
 *
 * Серверный компонент: телефон и контакты на случай ЧП рендерятся здесь и в
 * клиентский бандл не уезжают. Клиентские только кнопки, и они получают
 * идентификаторы, а не данные.
 */
function Participant({
  entry,
  hikeId,
  category,
  waiting = false,
  showGear,
  canRemove,
  queueFrozen,
  take = null,
  text,
}: {
  entry: RosterEntry;
  /** Тексты экрана и язык: строка рисуется на сервере, словарь под рукой. */
  text: {
    t: GroupText;
    person: Dictionary["admin"]["person"];
    controls: Dictionary["admin"]["attendanceControls"];
    common: Dictionary["admin"]["common"];
    occupation: OccupationLabels;
    locale: Locale;
    orgName: string;
  };
  hikeId: string;
  category: number;
  waiting?: boolean;
  /** У лидеров и после выхода не показываем: собрать рюкзак уже поздно. */
  showGear: boolean;
  /**
   * Обязательный, а не с умолчанием: «Снять с похода» стояло у каждого
   * участника прошедшего похода, и забытый аргумент вернул бы его туда.
   */
  canRemove: boolean;
  /** Очередь стоит: снятие участника место никому не отдаёт само. */
  queueFrozen: boolean;
  /**
   * Человек в очереди, а место свободно и само не займётся: «Написать» с
   * готовым вопросом и «Взять в группу» после ответа.
   */
  take?: { title: string; dateLabel: string } | null;
}) {
  const { t, person, controls, common, locale } = text;
  const occupation = describeOccupation(entry, text.occupation);
  const fitness = entry.fitnessLevel ? person.fitness[String(entry.fitnessLevel) as "1" | "2" | "3"] : null;
  return (
    <li className={cardClass({ dense: true })}>
      <div className="flex flex-wrap items-center justify-between gap-x-4">
        <span className="font-medium text-fg">
          {waiting && entry.waitlistPos && (
            <span className="mr-2 text-fg-muted">{entry.waitlistPos}.</span>
          )}
          {entry.fullName}
        </span>
        {entry.phone && (
          <a
            href={`tel:${entry.phone}`}
            /* Высота под палец, а не строки текста: номер набирают на сборе
               одной рукой, а голая ссылка высотой в строку вставала вплотную
               к номеру на случай ЧП под ней, если имя не переносилось. */
            className="inline-flex min-h-tap items-center whitespace-nowrap text-sm text-accent-500 underline underline-offset-4"
          >
            {formatPhone(entry.phone)}
          </a>
        )}
      </div>

      {/*
        Снаружи — только то, что лидер ищет, пролистывая список: исключения.
        Он сканирует группу в поисках проблем, а не подтверждений, и на
        двадцати пяти карточках курс, опыт и полный набор снаряжения
        превращались в стену, в которой не видно ни одной из них.

        Плашки «нужен родитель» у лидера нет: для ведущего она ничего не
        значит (решение автора, 14 сентября 2026).
      */}
      <div className="mt-1 flex flex-wrap gap-x-3 gap-y-1 text-sm text-fg-muted">
        {entry.isMinor && !entry.asLeader && (
          <span className="font-medium text-warning">
            {fill(t.minorAge, { n: entry.ageOnHike ?? "" })}
          </span>
        )}
        {entry.noShowCount > 0 && <span>{fill(person.noShows, { n: entry.noShowCount })}</span>}
        {/* Отметки — вместо старого счётчика поздних отмен. «Только
            очередь» жёлтым: это значит, что человек стоит в очереди не по
            номеру, и поднять его может только лидер. */}
        {entry.strikes.restricted ? (
          <span className="font-medium text-warning">
            {t.queueOnly}
            {entry.strikes.hikesLeft !== null &&
              fill(t.queueOnlyLeft, { left: pluralize(entry.strikes.hikesLeft, t.hikesCount, locale) })}
          </span>
        ) : (
          entry.strikes.total > 0 && <span>{fill(person.strikes, { n: entry.strikes.total })}</span>
        )}
      </div>

      {/*
        Строка про снаряжение есть всегда, даже когда всё в порядке.

        Раньше у собранного человека не появлялось ничего, и «всё есть» было
        неотличимо от «строка не отрисовалась». Пустота — плохой способ
        сказать «проверено».
      */}
      {showGear &&
        (entry.gear === null ? (
          <p className="mt-2 text-sm text-fg-muted">{t.gearNotFilled}</p>
        ) : entry.gear.missing.length > 0 ? (
          <p className="mt-2 text-sm text-fg">
            {fill(t.gearLacks, { category, items: entry.gear.missing.join(", ").toLowerCase() })}
          </p>
        ) : (
          <p className="mt-2 text-sm text-fg-muted">
            {fill(t.gearOk, { category })}
          </p>
        ))}

      {entry.emergencyContacts.length > 0 && (
        /* Снаружи и не мелким: это читают в поле, в спешке и часто при
           плохом свете — единственная строка в ростере, от которой может
           зависеть много. Под «Подробнее» ей не место по той же причине.

           Номер ссылкой tel:, как и основной: в ту минуту, когда его
           набирают, лишнее переписывание цифр с экрана — не мелочь. */
        <p className="mt-1 text-fg-muted">
          {t.emergency}
          {entry.emergencyContacts.map((contact, index) => (
            <span key={contact.phone}>
              {index > 0 && "; "}
              {contact.fullName}
              {contact.isParent && t.parent},{" "}
              {/* nowrap: без него номер рвётся посередине — «+7» остаётся
                  на строке, остальное уезжает вниз. Переносить должно имя,
                  а не цифры, которые в эту минуту набирают. */}
              <a
                href={`tel:${contact.phone}`}
                className="inline-flex min-h-tap items-center whitespace-nowrap text-accent-500 underline underline-offset-4"
              >
                {formatPhone(contact.phone)}
              </a>
            </span>
          ))}
        </p>
      )}

      {/*
        Всё остальное — под нажатие. Данные уже здесь, раскрытие ничего не
        запрашивает: ростер открывают на точке сбора, где связь слабее всего.
      */}
      <details className="mt-2">
        <summary className="inline-flex h-tap cursor-pointer items-center text-sm text-fg-muted underline underline-offset-4">
          {common.more}
        </summary>

        <div className="flex flex-col gap-2 pb-2 text-sm text-fg-muted">
          <p className="flex flex-wrap gap-x-3">
            {occupation && <span>{occupation}</span>}
            {entry.manualOverride && <span>{t.manual}</span>}
          </p>

          <p>{fill(person.fitnessLabel, { value: fitness ?? person.notSpecified })}</p>

          {/* Опыт до клуба — не у лидеров: своих лидер знает, а вот
              незнакомый новичок в списке из двадцати человек это ровно тот
              случай, ради которого поле и заводилось. */}
          {!entry.asLeader && (
            <p>{fill(person.visitedLabel, { value: entry.visitedPlaces || person.notFilled })}</p>
          )}

          {showGear && entry.gear && (
            <div>
              <p>
                {/* Ноль — не категория: «до 0 категории» печаталось тем,
                    кому не хватает даже на первую. */}
                {entry.gear.readyUpTo === 0 ? t.notReady : fill(t.readyUpTo, { n: entry.gear.readyUpTo })}
              </p>
              <ul className="mt-1 flex flex-col gap-0.5">
                {entry.gear.items.map((item) => (
                  <li key={item.name}>
                    {item.name} - {t.ownership[item.ownership]}
                  </li>
                ))}
              </ul>
            </div>
          )}
        </div>
      </details>

      {/* Лидера снимает не эта кнопка: его запись держится составом похода,
          и отмена по ней всё равно упрётся в LEADER_REGISTRATION. */}
      {take && (
        <div className="mt-3 flex flex-wrap items-center gap-2">
          {entry.phone && (
            <a
              href={waSpotOfferUrl(entry.phone, entry.fullName, text.orgName, take)}
              target="_blank"
              rel="noopener noreferrer"
              className={buttonClass({ variant: "secondary", size: "sm" })}
            >
              {t.message}
            </a>
          )}
          <TakeFromWaitlistButton hikeId={hikeId} userId={entry.userId} t={controls} />
        </div>
      )}

      {canRemove && !entry.asLeader && (
        <div className="mt-3">
          <RemoveParticipantButton
            hikeId={hikeId}
            userId={entry.userId}
            name={entry.fullName}
            queueFrozen={queueFrozen}
            t={controls}
          />
        </div>
      )}
    </li>
  );
}

/**
 * Строка списка действий на экране группы: название, подсказка и стрелка.
 *
 * Вся строка — одна цель нажатия высотой 56px, а не текст с кнопкой внутри:
 * экран открывают на сборе, одной рукой. У выгрузки вместо стрелки значок
 * скачивания — она отдаёт файл, а не открывает экран.
 */
function ActionRow({
  href,
  title,
  hint,
  warn = false,
  download = false,
}: {
  href: string;
  title: string;
  hint: string;
  /** Подсказка жёлтым — к этому лидер обязан вернуться. */
  warn?: boolean;
  download?: boolean;
}) {
  const className =
    "flex min-h-14 items-center justify-between gap-3 py-3 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent-500";

  const content = (
    <>
      <span className="min-w-0">
        <span className="block font-semibold text-fg">{title}</span>
        <span className={`block text-sm ${warn ? "text-warning" : "text-fg-muted"}`}>
          {hint}
        </span>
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
        {download ? <path d="M12 4v11m0 0-4-4m4 4 4-4M5 20h14" /> : <path d="m9 6 6 6-6 6" />}
      </svg>
    </>
  );

  return download ? (
    <a href={href} data-no-progress className={className}>
      {content}
    </a>
  ) : (
    <Link href={href} className={className}>
      {content}
    </Link>
  );
}
