"use client";

import { useState, useTransition } from "react";

import {
  clearAttendance,
  excuseStrike,
  markAllCompleted,
  markAttendance,
  removeParticipant,
  takeFromWaitlist,
} from "@/app/actions/attendance";
import { buttonClass } from "@/components/ui";
import {
  isSettled,
  type AttendancePhase,
  type AttendanceResult,
} from "@/lib/hikes/attendance-progress";
import type { Dictionary } from "@/lib/i18n/dictionary";
import { fill } from "@/lib/i18n/fill";

type Texts = Dictionary["admin"]["attendanceControls"];

/**
 * Кнопки по фазам.
 *
 * На сборе лидер знает ровно одно: человек тут или нет. Третьей кнопки там
 * не было бы смысла — «сошёл» выясняется через четыре часа, — а «Прошёл» на
 * точке сбора прямо вредна: она выдаёт членство в клубе тому, кто ещё стоит
 * на парковке.
 */
const BY_PHASE: Record<AttendancePhase, { value: AttendanceResult; key: keyof Texts["options"] }[]> = {
  gathering: [
    { value: "arrived", key: "arrived" },
    { value: "no_show", key: "no_show_gathering" },
  ],
  outcome: [
    { value: "completed", key: "completed" },
    { value: "turned_back", key: "turned_back" },
    { value: "no_show", key: "no_show" },
  ],
};

function CheckIcon() {
  return (
    <svg
      aria-hidden
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.5"
      strokeLinecap="round"
      strokeLinejoin="round"
      className="size-4 shrink-0 text-success"
    >
      <path d="m5 13 4 4L19 7" />
    </svg>
  );
}

/**
 * Одна строка на экране явки.
 *
 * Клиентский компонент получает только имя и идентификаторы: телефон,
 * снаряжение и контакты на случай ЧП сюда не приезжают вовсе — на точке
 * сбора они не нужны, ради чего экран и вынесен из ростера.
 *
 * Цвет здесь значит одно и то же, что на сборке чата: зелёное — сделанное,
 * жёлтое — то, к чему надо вернуться. Поэтому «сошёл» жёлтым не красится,
 * хотя человек и не дошёл: с ним всё решено, а вот отмеченный «пришёл»
 * после выхода — это несделанная работа, и выглядеть она должна именно так.
 *
 * И главное: сделанное сжимается в строку, несделанное остаётся карточкой.
 * Невнимание видно по высоте списка, а не по оттенку серого — на 390px это
 * читается боковым зрением, не вчитываясь.
 */
export function AttendanceRow({
  hikeId,
  userId,
  name,
  current,
  phase,
  canMark,
  t,
}: {
  hikeId: string;
  userId: string;
  name: string;
  t: Texts;
  current: AttendanceResult | null;
  phase: AttendancePhase;
  /**
   * Открылось ли окно отметок. Решает всё равно база — она отвечает
   * HIKE_NOT_STARTED, — но кнопка, которая гарантированно вернёт ошибку,
   * должна быть неактивной, а не выглядеть рабочей.
   */
  canMark: boolean;
}) {
  const [value, setValue] = useState<AttendanceResult | null>(current);
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();

  /** Нажатие на выбранную кнопку снимает отметку: промах исправляется ею же. */
  function mark(result: AttendanceResult | null) {
    const clearing = result === null || value === result;

    // Показываем сразу, не дожидаясь сервера: на точке сбора связь слабая,
    // а лидер отмечает людей подряд и ждать не может.
    const previous = value;
    setValue(clearing ? null : result);
    setError(null);

    startTransition(async () => {
      const r =
        clearing || result === null
          ? await clearAttendance(hikeId, userId)
          : await markAttendance(hikeId, userId, result);
      if (!r.ok) {
        setValue(previous);
        setError(r.message ?? t.notSaved);
      }
    });
  }

  // Готовая строка. Короткая, потому что делать с человеком больше нечего —
  // на группе в двадцать пять это половина экрана. Но короткая не значит
  // блёклая: серым в ряду серых сделанное читается как недоделанное.
  if (value !== null && isSettled(value, phase)) {
    const good = value === "arrived" || value === "completed";
    const bad = value === "no_show";

    return (
      <li
        className={`flex min-h-tap items-center justify-between gap-3 rounded-md px-3 ${
          good ? "bg-success/10" : bad ? "bg-danger/10" : "bg-surface-muted"
        }`}
      >
        <span className="flex min-w-0 items-center gap-2 text-fg">
          {good && <CheckIcon />}
          <span className="truncate">{name}</span>
          {!good && (
            <span className="shrink-0 text-sm text-fg-muted">
              {t.done[value]}
            </span>
          )}
        </span>
        <button
          type="button"
          disabled={pending}
          onClick={() => mark(null)}
          className="shrink-0 text-sm text-fg-muted underline underline-offset-4 hover:text-fg"
        >
          {t.clear}
        </button>
      </li>
    );
  }

  // Пришёл на сбор, а итога нет. Единственное состояние, к которому лидер
  // обязан вернуться, — и единственное жёлтое на экране.
  const awaiting = value === "arrived";

  return (
    <li
      className={
        awaiting
          ? "rounded-2xl border border-warning-line bg-warning-tint p-4"
          : "rounded-2xl bg-surface p-4"
      }
    >
      <p className="font-medium text-fg">{name}</p>
      {awaiting && (
        <p className="mt-1 text-sm text-warning">
          {t.awaiting}
        </p>
      )}

      <div
        role="group"
        aria-label={fill(t.groupLabel, { name })}
        className={`mt-3 grid gap-2 ${
          BY_PHASE[phase].length === 2 ? "grid-cols-2" : "grid-cols-3"
        }`}
      >
        {BY_PHASE[phase].map((option) => {
          const active = value === option.value;
          return (
            <button
              key={option.value}
              type="button"
              aria-pressed={active}
              disabled={pending || !canMark}
              onClick={() => mark(option.value)}
              className={`h-tap rounded-xl text-sm font-medium disabled:opacity-40 ${
                active
                  ? "bg-fg font-semibold text-bg"
                  : "bg-surface-raised text-fg-muted"
              }`}
            >
              {t.options[option.key]}
            </button>
          );
        })}
      </div>

      {error && (
        <p role="alert" className="mt-2 text-sm text-danger">
          {error}
        </p>
      )}
    </li>
  );
}

/**
 * «Все дошли» — итог всей группе одним нажатием.
 *
 * В девяти походах из десяти доходят все, а второй заход лидер делает дома и
 * уставшим. Двадцать нажатий он отложит на завтра, а завтра не вернётся —
 * и гости, сходившие в свой первый поход, останутся гостями.
 *
 * Подтверждение со списком имён обязательно: кнопка меняет членство в клубе
 * сразу нескольким людям, и увидеть, кого именно она берёт, лидер должен до
 * нажатия, а не после.
 */
export function MarkAllCompletedButton({
  hikeId,
  names,
  t,
}: {
  hikeId: string;
  t: Texts;
  /** Кто отмечен «пришёл» — только их кнопка и переводит. */
  names: string[];
}) {
  const [confirming, setConfirming] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();

  function run() {
    setError(null);
    startTransition(async () => {
      const r = await markAllCompleted(hikeId);
      if (!r.ok) setError(r.message ?? t.notSaved);
      else setConfirming(false);
    });
  }

  if (!confirming) {
    return (
      <button
        type="button"
        onClick={() => setConfirming(true)}
        className={buttonClass({ variant: "primary" })}
      >
        {t.allCompleted}
      </button>
    );
  }

  return (
    <div className="rounded-xl border border-line bg-surface p-4">
      <p className="font-medium text-fg">
        {fill(t.markCompleted, { n: names.length })}
      </p>
      <ul className="mt-2 flex flex-col gap-1 text-sm text-fg-muted">
        {names.map((name) => (
          <li key={name}>{name}</li>
        ))}
      </ul>
      <p className="mt-3 text-sm text-fg-muted">
        {t.othersStay}
      </p>

      {error && (
        <p role="alert" className="mt-2 text-sm text-danger">
          {error}
        </p>
      )}

      <div className="mt-4 flex gap-2">
        <button
          type="button"
          disabled={pending}
          onClick={run}
          className={buttonClass({ variant: "primary", size: "sm" })}
        >
          {pending ? t.marking : t.allCompletedYes}
        </button>
        <button
          type="button"
          onClick={() => setConfirming(false)}
          className={buttonClass({ variant: "ghost", size: "sm" })}
        >
          {t.cancel}
        </button>
      </div>
    </div>
  );
}

/** Снятие участника: подтверждение обязательно. */
export function RemoveParticipantButton({
  hikeId,
  userId,
  name,
  queueFrozen,
  t,
}: {
  hikeId: string;
  userId: string;
  name: string;
  t: Texts;
  /**
   * После закрытия записи место никому не уходит само — и подтверждение
   * не должно обещать обратного. Обязательный: забытый аргумент вернул бы
   * обещание, которое база уже не выполняет.
   */
  queueFrozen: boolean;
}) {
  const [confirming, setConfirming] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();

  function remove() {
    setError(null);
    startTransition(async () => {
      const r = await removeParticipant(hikeId, userId);
      if (!r.ok) setError(r.message ?? t.failed);
    });
  }

  if (!confirming) {
    return (
      <button
        type="button"
        onClick={() => setConfirming(true)}
        className={buttonClass({ variant: "danger", size: "sm" })}
      >
        {t.remove}
      </button>
    );
  }

  return (
    <div className="flex flex-col gap-2">
      <p className="text-sm text-fg-muted">
        {fill(t.removeQuestion, { name })} {queueFrozen ? t.removeFrozen : t.removeAuto}
      </p>
      {error && (
        <p role="alert" className="text-sm text-danger">
          {error}
        </p>
      )}
      <div className="flex gap-2">
        <button
          type="button"
          disabled={pending}
          onClick={remove}
          className={buttonClass({ variant: "danger", size: "sm" })}
        >
          {pending ? t.removing : t.removeYes}
        </button>
        <button
          type="button"
          onClick={() => setConfirming(false)}
          className={buttonClass({ variant: "ghost", size: "sm" })}
        >
          {t.cancel}
        </button>
      </div>
    </div>
  );
}

/**
 * «Взять» из очереди на свободное место.
 *
 * Без подтверждения: нажимают после разговора в WhatsApp, человек уже
 * сказал «иду». Промах исправляется «Снять с похода» — и место снова свободно,
 * очередь после закрытия записи его не заберёт.
 */
export function TakeFromWaitlistButton({
  hikeId,
  userId,
  t,
}: {
  hikeId: string;
  userId: string;
  t: Texts;
}) {
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();

  function take() {
    setError(null);
    startTransition(async () => {
      const r = await takeFromWaitlist(hikeId, userId);
      if (!r.ok) setError(r.message ?? t.failed);
    });
  }

  return (
    <>
      <button
        type="button"
        disabled={pending}
        onClick={take}
        className={buttonClass({ variant: "primary", size: "sm" })}
      >
        {pending ? t.taking : t.take}
      </button>
      {error && (
        <p role="alert" className="w-full text-sm text-danger">
          {error}
        </p>
      )}
    </>
  );
}

/** «Уважительная причина» у отметки: снимает её и возвращает обратно. */
export function ExcuseStrikeButton({
  hikeId,
  userId,
  kind,
  excused: initial,
  t,
}: {
  hikeId: string;
  userId: string;
  kind: "late_cancel" | "no_show";
  excused: boolean;
  t: Texts;
}) {
  const [excused, setExcused] = useState(initial);
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();

  function toggle() {
    const next = !excused;
    setExcused(next);
    setError(null);
    startTransition(async () => {
      const r = await excuseStrike(hikeId, userId, kind, next);
      if (!r.ok) {
        setExcused(!next);
        setError(r.message ?? t.notSaved);
      }
    });
  }

  return (
    <>
      <button
        type="button"
        disabled={pending}
        onClick={toggle}
        aria-pressed={excused}
        className={buttonClass({ variant: "ghost", size: "sm" })}
      >
        {excused ? t.excused : t.excuse}
      </button>
      {error && (
        <p role="alert" className="w-full text-sm text-danger">
          {error}
        </p>
      )}
    </>
  );
}
