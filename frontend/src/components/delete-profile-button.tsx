"use client";

import { useState, useTransition } from "react";

import { deleteAccountByAdmin } from "@/app/actions/account";
import { removeMember } from "@/app/actions/orgs";
import { buttonClass } from "@/components/ui";
import type { Dictionary } from "@/lib/i18n/dictionary";
import { fill } from "@/lib/i18n/fill";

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
  t,
  common,
}: {
  userId: string;
  name: string;
  scope: "account" | "organization";
  t: Dictionary["admin"]["people"];
  common: Dictionary["admin"]["common"];
}) {
  const wholeAccount = scope === "account";
  const [confirming, setConfirming] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();

  function remove() {
    setError(null);
    startTransition(async () => {
      const r = wholeAccount ? await deleteAccountByAdmin(userId) : await removeMember(userId);
      if (!r.ok) setError(r.message ?? common.failed);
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
        {wholeAccount ? t.deleteData : t.removeFromOrg}
      </button>
    );
  }

  return (
    <div className="flex flex-col gap-2">
      <p className="text-sm text-fg-muted">
        {fill(wholeAccount ? t.deleteQuestion : t.removeQuestion, { name })}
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
          {pending ? t.deleting : wholeAccount ? t.deleteYes : t.removeYes}
        </button>
        <button
          type="button"
          onClick={() => setConfirming(false)}
          className={buttonClass({ variant: "ghost", size: "sm" })}
        >
          {common.cancel}
        </button>
      </div>
    </div>
  );
}
