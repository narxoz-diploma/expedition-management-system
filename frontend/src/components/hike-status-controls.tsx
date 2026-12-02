"use client";

import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";

import { deleteDraftHike, publishHike, unpublishHike } from "@/app/actions/hikes";
import { buttonClass } from "@/components/ui";
import type { Dictionary } from "@/lib/i18n/dictionary";

type Texts = Dictionary["admin"]["hikeActions"];

/**
 * Смена статуса похода — на экране группы, а не в строке списка.
 *
 * До 14 сентября 2026 «Опубликовать» и «Снять с публикации» стояли в строке
 * списка походов, тем же весом и рядом с «Посмотреть», без подтверждения:
 * промах прятал поход с записавшимися людьми. Публикация — главное дело
 * черновика, поэтому здесь она главная кнопка; снятие и удаление — опасные,
 * поэтому с подтверждением.
 */

export function PublishHikeButton({ hikeId, t }: { hikeId: string; t: Texts }) {
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const [error, setError] = useState<string | null>(null);

  function publish() {
    setError(null);
    startTransition(async () => {
      const result = await publishHike(hikeId);
      if (result.message) setError(result.message);
      else router.refresh();
    });
  }

  return (
    <>
      <button
        type="button"
        disabled={pending}
        onClick={publish}
        className={buttonClass({ variant: "primary", block: true })}
      >
        {pending ? t.publishing : t.publish}
      </button>
      {error && (
        <p role="alert" className="mt-2 text-sm text-danger">
          {error}
        </p>
      )}
    </>
  );
}

export function UnpublishHikeControl({ hikeId, t }: { hikeId: string; t: Texts }) {
  const router = useRouter();
  const [confirming, setConfirming] = useState(false);
  const [pending, startTransition] = useTransition();
  const [error, setError] = useState<string | null>(null);

  function unpublish() {
    setError(null);
    startTransition(async () => {
      const result = await unpublishHike(hikeId);
      if (result.message) setError(result.message);
      else {
        setConfirming(false);
        router.refresh();
      }
    });
  }

  if (!confirming) {
    return (
      <button
        type="button"
        onClick={() => setConfirming(true)}
        className={buttonClass({ variant: "secondary", size: "sm" })}
      >
        {t.unpublish}
      </button>
    );
  }

  return (
    <div className="flex flex-col gap-2">
      <p className="text-sm text-fg-muted">{t.unpublishNote}</p>
      {error && (
        <p role="alert" className="text-sm text-danger">
          {error}
        </p>
      )}
      <div className="flex flex-wrap gap-2">
        <button
          type="button"
          disabled={pending}
          onClick={unpublish}
          className={buttonClass({ variant: "danger", size: "sm" })}
        >
          {pending ? t.unpublishing : t.unpublishYes}
        </button>
        <button
          type="button"
          disabled={pending}
          onClick={() => setConfirming(false)}
          className={buttonClass({ variant: "ghost", size: "sm" })}
        >
          {t.unpublishNo}
        </button>
      </div>
    </div>
  );
}

export function DeleteDraftControl({ hikeId, t }: { hikeId: string; t: Texts }) {
  const [confirming, setConfirming] = useState(false);
  const [pending, startTransition] = useTransition();
  const [error, setError] = useState<string | null>(null);

  function remove() {
    setError(null);
    startTransition(async () => {
      // При успехе действие само уводит в список походов: этого экрана
      // больше нет, возвращать сюда нечего.
      const result = await deleteDraftHike(hikeId);
      if (result?.message) setError(result.message);
    });
  }

  if (!confirming) {
    return (
      <button
        type="button"
        onClick={() => setConfirming(true)}
        className={buttonClass({ variant: "danger", size: "sm" })}
      >
        {t.deleteDraft}
      </button>
    );
  }

  return (
    <div className="flex flex-col gap-2">
      <p className="text-sm text-fg-muted">{t.deleteDraftNote}</p>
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
          {pending ? t.deleting : t.deleteYes}
        </button>
        <button
          type="button"
          disabled={pending}
          onClick={() => setConfirming(false)}
          className={buttonClass({ variant: "ghost", size: "sm" })}
        >
          {t.deleteNo}
        </button>
      </div>
    </div>
  );
}
