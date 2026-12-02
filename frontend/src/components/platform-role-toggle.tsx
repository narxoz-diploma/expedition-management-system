"use client";

import { useState, useTransition } from "react";

import { setPlatformRole } from "@/app/actions/orgs";
import { buttonClass } from "@/components/ui";
import type { Dictionary } from "@/lib/i18n/dictionary";

/**
 * Роль на платформе. Себе кнопку страница не рисует: так платформа потеряла
 * бы последнего админа.
 */
export function PlatformRoleToggle({
  userId,
  role,
  t,
  common,
}: {
  userId: string;
  role: "user" | "admin";
  t: Dictionary["admin"]["people"];
  common: Dictionary["admin"]["common"];
}) {
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();
  const next = role === "admin" ? "user" : "admin";

  return (
    <div className="flex flex-col gap-1">
      <button
        type="button"
        disabled={pending}
        onClick={() =>
          startTransition(async () => {
            setError(null);
            const result = await setPlatformRole(userId, next);
            if (!result.ok) setError(result.message ?? common.failed);
          })
        }
        className={buttonClass({ size: "sm" })}
      >
        {pending ? common.saving : next === "admin" ? t.makeAdmin : t.revokeAdmin}
      </button>
      {error && (
        <p role="alert" className="text-sm text-danger">
          {error}
        </p>
      )}
    </div>
  );
}
