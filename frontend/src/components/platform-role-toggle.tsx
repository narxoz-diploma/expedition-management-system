"use client";

import { useState, useTransition } from "react";

import { setPlatformRole } from "@/app/actions/orgs";
import { buttonClass } from "@/components/ui";

/** Роль на платформе. Себя понизить нельзя: так платформа теряет последнего админа. */
export function PlatformRoleToggle({
  userId,
  role,
  self,
}: {
  userId: string;
  role: "user" | "admin";
  self: boolean;
}) {
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();
  const next = role === "admin" ? "user" : "admin";

  return (
    <div className="flex flex-col items-end gap-1">
      <span className="text-sm text-fg-muted">{role === "admin" ? "Админ платформы" : "Пользователь"}</span>
      {!self && (
        <button
          type="button"
          disabled={pending}
          onClick={() =>
            startTransition(async () => {
              setError(null);
              const result = await setPlatformRole(userId, next);
              if (!result.ok) setError(result.message ?? "Не получилось");
            })
          }
          className={buttonClass({ variant: "ghost", size: "sm" })}
        >
          {pending ? "Сохраняем…" : next === "admin" ? "Сделать админом" : "Снять админа"}
        </button>
      )}
      {error && (
        <p role="alert" className="text-sm text-danger">
          {error}
        </p>
      )}
    </div>
  );
}
