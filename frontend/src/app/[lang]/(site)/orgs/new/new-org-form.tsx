"use client";

import { useActionState } from "react";

import { createOrganization, type OrgFormState } from "@/app/actions/orgs";
import { buttonClass, calloutClass, fieldClass } from "@/components/ui";
import type { Dictionary } from "@/lib/i18n/dictionary";

export function NewOrgForm({ t }: { t: Dictionary["orgs"] }) {
  const [state, action, pending] = useActionState<OrgFormState, FormData>(createOrganization, {});

  return (
    <form action={action} className="mt-8 flex flex-col gap-5" aria-busy={pending}>
      {state.message && (
        <p role="alert" className={calloutClass({ tone: "danger", className: "text-sm text-fg" })}>
          {state.message}
        </p>
      )}

      <Field id="name" label={t.name} error={state.errors?.name}>
        <input
          id="name"
          name="name"
          required
          minLength={2}
          maxLength={120}
          aria-invalid={state.errors?.name ? true : undefined}
          aria-describedby={state.errors?.name ? "name-error" : undefined}
          className={fieldClass(Boolean(state.errors?.name))}
        />
      </Field>

      <Field id="city" label={t.city} error={state.errors?.city}>
        <input id="city" name="city" maxLength={80} className={fieldClass(Boolean(state.errors?.city))} />
      </Field>

      <Field id="address" label={t.address} hint={t.addressHint} error={state.errors?.address}>
        <input
          id="address"
          name="address"
          maxLength={200}
          autoComplete="street-address"
          placeholder={t.addressPlaceholder}
          aria-invalid={state.errors?.address ? true : undefined}
          aria-describedby={state.errors?.address ? "address-error" : "address-hint"}
          className={fieldClass(Boolean(state.errors?.address))}
        />
      </Field>

      <Field id="description" label={t.description} error={state.errors?.description}>
        <textarea
          id="description"
          name="description"
          rows={5}
          maxLength={2000}
          className={fieldClass(Boolean(state.errors?.description))}
        />
      </Field>

      <button type="submit" disabled={pending} className={buttonClass({ variant: "primary", block: true })}>
        {pending ? t.creating : t.submit}
      </button>
    </form>
  );
}

function Field({
  id,
  label,
  hint,
  error,
  children,
}: {
  id: string;
  label: string;
  hint?: string;
  error?: string;
  children: React.ReactNode;
}) {
  return (
    <div>
      <label htmlFor={id} className="mb-2 block text-sm font-medium">
        {label}
      </label>
      {children}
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
