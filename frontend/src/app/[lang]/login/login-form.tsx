"use client";

import { useActionState, useState } from "react";

import { login, register, type AuthFormState } from "@/app/actions/auth";
import { LanguageSelect } from "@/components/language-select";
import Link from "@/components/link";
import { LogoMark } from "@/components/logo";
import { buttonClass, calloutClass, fieldClass } from "@/components/ui";
import type { Dictionary } from "@/lib/i18n/dictionary";
import type { Locale } from "@/lib/i18n/locales";

type Mode = "login" | "register";

/**
 * Вход и регистрация на одном экране. Проверки в браузере - атрибутами
 * полей, окончательные - в server action и на бэкэнде; ошибки сервера
 * приходят обратно в форму и встают под своими полями.
 */
export function LoginForm({
  mode: initialMode,
  next,
  t,
  locale,
  languageLabel,
}: {
  mode: Mode;
  next: string;
  t: Dictionary["auth"];
  locale: Locale;
  languageLabel: string;
}) {
  const [mode, setMode] = useState<Mode>(initialMode);
  const [loginState, loginAction, loginPending] = useActionState<AuthFormState, FormData>(login, {});
  const [registerState, registerAction, registerPending] = useActionState<AuthFormState, FormData>(register, {});

  const isLogin = mode === "login";
  const state = isLogin ? loginState : registerState;
  const pending = isLogin ? loginPending : registerPending;

  return (
    <main className="mx-auto flex min-h-dvh max-w-md flex-col px-6 py-6">
      <div className="flex items-center justify-between gap-4">
        <Link
          href="/"
          className="flex h-tap items-center gap-2 font-display text-lg font-bold tracking-tight text-fg"
        >
          <LogoMark className="h-6 w-auto shrink-0" />
          Expeditions
        </Link>
        <LanguageSelect locale={locale} label={languageLabel} />
      </div>

      <div className="mt-12 flex flex-col">
        <div role="tablist" aria-label={t.loginTab} className="flex gap-2">
          {(["login", "register"] as const).map((tab) => (
            <button
              key={tab}
              type="button"
              role="tab"
              aria-selected={mode === tab}
              onClick={() => setMode(tab)}
              className={buttonClass({ selected: mode === tab, size: "sm" })}
            >
              {tab === "login" ? t.loginTab : t.registerTab}
            </button>
          ))}
        </div>

        <h1 className="mt-8 text-3xl font-bold">{isLogin ? t.loginTab : t.registerTab}</h1>
        <p className="mt-3 text-fg-muted">{isLogin ? t.loginLead : t.registerLead}</p>

        {state.message && (
          <p role="alert" className={calloutClass({ tone: "danger", className: "mt-6 text-sm text-fg" })}>
            {state.message}
          </p>
        )}

        <form
          key={mode}
          action={isLogin ? loginAction : registerAction}
          className="mt-6 flex flex-col gap-4"
          aria-busy={pending}
        >
          <input type="hidden" name="next" value={next} />

          {!isLogin && (
            <Field
              id="fullName"
              label={t.fullName}
              error={state.errors?.fullName}
              input={{
                name: "fullName",
                type: "text",
                autoComplete: "name",
                required: true,
                minLength: 2,
                maxLength: 120,
                defaultValue: state.values?.fullName,
              }}
            />
          )}

          <Field
            id="email"
            label={t.email}
            error={state.errors?.email}
            input={{
              name: "email",
              type: "email",
              autoComplete: "email",
              inputMode: "email",
              required: true,
              defaultValue: state.values?.email,
              placeholder: "you@example.com",
            }}
          />

          <Field
            id="password"
            label={t.password}
            hint={isLogin ? undefined : t.passwordHint}
            error={state.errors?.password}
            input={{
              name: "password",
              type: "password",
              autoComplete: isLogin ? "current-password" : "new-password",
              required: true,
              minLength: isLogin ? undefined : 8,
            }}
          />

          <button type="submit" disabled={pending} className={buttonClass({ block: true, className: "mt-2" })}>
            {pending ? t.working : isLogin ? t.loginSubmit : t.registerSubmit}
          </button>
        </form>

        <button
          type="button"
          onClick={() => setMode(isLogin ? "register" : "login")}
          className={buttonClass({ variant: "ghost", size: "sm", className: "mt-4 -ml-4 self-start" })}
        >
          {isLogin ? t.toRegister : t.toLogin}
        </button>
      </div>
    </main>
  );
}

function Field({
  id,
  label,
  hint,
  error,
  input,
}: {
  id: string;
  label: string;
  hint?: string;
  error?: string;
  input: React.InputHTMLAttributes<HTMLInputElement>;
}) {
  const describedBy = error ? `${id}-error` : hint ? `${id}-hint` : undefined;
  return (
    <div>
      <label htmlFor={id} className="block text-sm font-medium">
        {label}
      </label>
      <input
        id={id}
        {...input}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy}
        className={`mt-2 ${fieldClass(Boolean(error))}`}
      />
      {error ? (
        <p id={`${id}-error`} className="mt-1 text-sm text-danger">
          {error}
        </p>
      ) : (
        hint && (
          <p id={`${id}-hint`} className="mt-1 text-sm text-fg-muted">
            {hint}
          </p>
        )
      )}
    </div>
  );
}
