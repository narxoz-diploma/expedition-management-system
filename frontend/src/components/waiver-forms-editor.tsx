"use client";

import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";

import { removeWaiverForm, uploadWaiverForm } from "@/app/actions/waivers";
import { buttonClass, calloutClass, cardClass } from "@/components/ui";
import {
  WAIVER_KINDS,
  waiverFileProblem,
  type WaiverKind,
} from "@/lib/hikes/waiver";
import type { Dictionary } from "@/lib/i18n/dictionary";
import { fill } from "@/lib/i18n/fill";
import type { WaiverForms } from "@/lib/waiver-forms";

/**
 * Бланки расписки: два файла на всю организацию. Файл уходит через
 * server action на бэкэнд: токен в httpOnly-куке, напрямую браузер в API
 * не ходит.
 */
export function WaiverFormsEditor({ forms, t }: { forms: WaiverForms; t: Dictionary["admin"]["waiverEditor"] }) {
  const router = useRouter();
  const [message, setMessage] = useState<string | null>(null);
  const [uploading, setUploading] = useState<WaiverKind | null>(null);
  const [pending, startTransition] = useTransition();

  async function onPick(
    kind: WaiverKind,
    event: React.ChangeEvent<HTMLInputElement>,
  ) {
    const file = event.target.files?.[0];
    // Сбрасываем поле сразу: иначе повторный выбор того же файла не даст
    // события — значение не изменилось.
    event.target.value = "";
    if (!file) return;

    const problem = waiverFileProblem(file, t.problems);
    if (problem) {
      setMessage(problem);
      return;
    }

    setMessage(null);
    setUploading(kind);
    try {
      const form = new FormData();
      form.append("file", file, file.name);
      const result = await uploadWaiverForm(kind, form);
      if (result.message) {
        setMessage(result.message);
        return;
      }
      router.refresh();
    } catch (error) {
      console.error("Не удалось загрузить бланк расписки", error);
      setMessage(t.uploadFailed);
    } finally {
      setUploading(null);
    }
  }

  function remove(kind: WaiverKind) {
    startTransition(async () => {
      const result = await removeWaiverForm(kind);
      if (result.message) setMessage(result.message);
      router.refresh();
    });
  }

  const busy = uploading !== null || pending;

  return (
    <section className="mt-8">
      {message && (
        <p
          role="alert"
          className={calloutClass({
            tone: "danger",
            compact: true,
            className: "mb-4 text-sm",
          })}
        >
          {message}
        </p>
      )}

      <ul className="flex flex-col gap-4">
        {WAIVER_KINDS.map((kind) => (
          <li key={kind} className={cardClass({ dense: true })}>
            <p className="font-medium text-fg">{t.labels[kind]}</p>

            {forms[kind] ? (
              /* Человеческое имя и «Открыть», а не служебное
                 «adult-6a10c83b-….docx», которое нельзя было проверить. */
              <div className="mt-2 flex flex-wrap items-center gap-2">
                <span className="mr-auto text-sm text-fg-muted">
                  {fill(t.uploaded, { format: extensionOf(forms[kind], t.word) })}
                </span>
                <a
                  href={`/admin/waivers/${kind}`}
                  data-no-progress
                  className={buttonClass({ size: "sm" })}
                >
                  {t.download}
                </a>
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => remove(kind)}
                  className={buttonClass({ variant: "danger", size: "sm" })}
                >
                  {t.remove}
                </button>
              </div>
            ) : (
              /* Не «этот бланк не покажется», как было у похода: расписка
                 нужна всегда, и участник увидит требование в любом случае.
                 Не увидит он только кнопки скачивания — и придёт без бумаги,
                 а на сборе его развернут. */
              <p className="mt-2 text-sm text-warning">
                {t.missing}
              </p>
            )}

            {/* Своя подпись вместо системного поля: браузер пишет его на языке
                системы — «Choose File / No file chosen». Подпись оборачивает
                скрытое поле, поэтому нажатие по ней открывает выбор файла. */}
            <label
              className={buttonClass({
                size: "sm",
                className: "mt-3 cursor-pointer has-disabled:pointer-events-none has-disabled:opacity-60",
              })}
            >
              {uploading === kind ? t.uploading : forms[kind] ? t.replace : t.choose}
              <input
                type="file"
                accept=".pdf,.doc,.docx"
                disabled={busy}
                onChange={(event) => onPick(kind, event)}
                className="sr-only"
              />
            </label>

            {uploading === kind && (
              <p className="mt-2 text-sm text-fg-muted" aria-live="polite">
                {t.uploading}
              </p>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}

/**
 * Формат загруженного файла словами — «файл Word», «PDF».
 *
 * Не имя из бакета: там «adult-6a10c83b-….docx», случайная часть лидеру ничего
 * не говорит, а исходное имя при загрузке не сохраняется. Что именно лежит,
 * проверяется кнопкой «Открыть».
 */
function extensionOf(path: string | null, word: string): string {
  if (!path) return "";
  const ext = path.slice(path.lastIndexOf(".") + 1).toLowerCase();
  if (ext === "pdf") return "PDF";
  if (ext === "doc" || ext === "docx") return word;
  return ext;
}
