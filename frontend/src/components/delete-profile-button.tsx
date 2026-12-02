"use client";

import { useState, useTransition } from "react";

import { deleteAccountByAdmin } from "@/app/actions/account";
import { removeMember } from "@/app/actions/orgs";
import { buttonClass } from "@/components/ui";

/**
 * Удаление по сроку хранения. Два шага: откатить нечего.
 *
 * Стереть аккаунт целиком может только админ платформы: человек бывает в
 * нескольких организациях. Админ организации убирает его только из своей.
 */
export function DeleteProfileButton({
  userId,
  name,
  scope,
}: {
  userId: string;
  name: string;
  scope: "account" | "organization";
}) {
  const wholeAccount = scope === "account";
  const [confirming, setConfirming] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();

  function remove() {
    setError(null);
    startTransition(async () => {
      const r = wholeAccount ? await deleteAccountByAdmin(userId) : await removeMember(userId);
      if (!r.ok) setError(r.message ?? "Не получилось");
    });
  }

  if (!confirming) {
    return (
      /* danger: то же необратимое действие, только чужими руками. */
      <button
        type="button"
        onClick={() => setConfirming(true)}
        className={buttonClass({ variant: "danger", size: "sm" })}
      >
        {wholeAccount ? "Удалить данные" : "Убрать из организации"}
      </button>
    );
  }

  return (
    <div className="flex flex-col gap-2">
      <p className="text-sm text-fg-muted">
        {wholeAccount
          ? `Стереть все данные — ${name}? Вернуть будет нечем.`
          : `Убрать ${name} из организации? Записи на будущие события останутся.`}
      </p>
      {error && (
        <p role="alert" className="text-sm text-danger">
          {error}
        </p>
      )}
      <div className="flex flex-wrap gap-2">
        <button
          type="button"
          disabled={pending}
          onClick={remove}
          className={buttonClass({ variant: "danger", size: "sm" })}
        >
          {pending ? "Удаляем…" : wholeAccount ? "Да, стереть" : "Да, убрать"}
        </button>
        <button
          type="button"
          onClick={() => setConfirming(false)}
          className={buttonClass({ variant: "ghost", size: "sm" })}
        >
          Отмена
        </button>
      </div>
    </div>
  );
}
