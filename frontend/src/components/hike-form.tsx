"use client";

import { useActionState } from "react";

import { saveHike, type HikeFormState } from "@/app/actions/hikes";
import { buttonClass, calloutClass, cardClass, fieldClass } from "@/components/ui";
import { submitKeepingValues } from "@/lib/form-submit";
import type { Hike } from "@/lib/hikes/types";
import type { Dictionary } from "@/lib/i18n/dictionary";
import { formatRoutePoint } from "@/lib/weather/coords";

const EMPTY: HikeFormState = {};

export function HikeForm({
  hike,
  startsAtLocal,
  registrationOpensAtLocal,
  registrationClosesAtLocal,
  meetingPoint,
  meetingPointUrl,
  t,
  common,
  categories,
}: {
  hike: Hike | null;
  startsAtLocal: string;
  registrationOpensAtLocal: string;
  registrationClosesAtLocal: string;
  /**
   * Отдельными полями, а не из hike: этих колонок в нём больше нет — права
   * на них у клиента отобраны, и адрес приезжает своим запросом.
   */
  meetingPoint: string;
  meetingPointUrl: string;
  /** Куски словаря пропсом: компонент клиентский. */
  t: Dictionary["admin"]["hikeForm"];
  common: Dictionary["admin"]["common"];
  categories: Dictionary["categories"];
}) {
  const [state, formAction, pending] = useActionState(
    saveHike.bind(null, hike?.id ?? null),
    EMPTY,
  );

  const err = (field: string) => state.errors?.[field];

  return (
    /* Форма уже страницы — см. docs/UI.md §1. */
    <form onSubmit={submitKeepingValues(formAction)} className="mt-8 flex max-w-xl flex-col gap-10">
      {state.message && (
        <p
          role="alert"
          className={calloutClass({ tone: "danger", compact: true, className: "text-sm" })}
        >
          {state.message}
        </p>
      )}

      {/* Смысловыми блоками, а не семнадцатью полями одной колонкой: форма
          больше читалась, чем заполнялась (проход по экранам, 13 сентября
          2026). «Открыт для новичков» — в первом блоке, рядом с категорией:
          это решение о том, кто может пойти, а не приписка в конце формы. */}
      <FormSection title={t.sectionWhat}>
        <Field label={t.title} name="title" error={err("title")} required>
          <input
            id="title"
            name="title"
            required
            defaultValue={hike?.title ?? ""}
            placeholder={t.titlePlaceholder}
            className={inputClass(err("title"))}
          />
        </Field>

        <Field
          label={t.route}
          name="routeName"
          error={err("routeName")}
          hint={t.routeHint}
        >
          <input
            id="routeName"
            name="routeName"
            defaultValue={hike?.routeName ?? ""}
            className={inputClass(err("routeName"))}
          />
        </Field>

        <Field
          label={t.summary}
          name="summary"
          error={err("summary")}
          hint={t.summaryHint}
        >
          <textarea
            id="summary"
            name="summary"
            rows={2}
            defaultValue={hike?.summary ?? ""}
            className={inputClass(err("summary"))}
          />
        </Field>

        <div className="grid gap-6 sm:grid-cols-2 sm:gap-4">
          <Field label={t.category} name="category" error={err("category")} required>
            <select
              id="category"
              name="category"
              defaultValue={hike?.category ?? 1}
              className={inputClass(err("category"))}
            >
              {([1, 2, 3, 4, 5] as const).map((n) => (
                <option key={n} value={n}>
                  {n} - {categories[n]}
                </option>
              ))}
            </select>
          </Field>

          <Field
            label={t.capacity}
            name="capacity"
            error={err("capacity")}
            hint={t.capacityHint}
            required
          >
            <input
              id="capacity"
              name="capacity"
              type="number"
              inputMode="numeric"
              min={1}
              max={200}
              required
              defaultValue={hike?.capacity ?? 25}
              className={inputClass(err("capacity"))}
            />
          </Field>
        </div>

        <label className={cardClass({ dense: true, className: "flex items-start gap-3" })}>
          <input
            type="checkbox"
            name="openToNewcomers"
            defaultChecked={hike?.openToNewcomers ?? false}
            className="mt-1 size-5 accent-[var(--color-accent-500)]"
          />
          <span>
            <span className="font-medium text-fg">{t.newcomers}</span>
            <span className="mt-1 block text-sm text-fg-muted">{t.newcomersHint}</span>
          </span>
        </label>

        <div className="grid grid-cols-3 gap-4">
          <Field label={t.km} name="distanceKm" error={err("distanceKm")}>
            <input
              id="distanceKm"
              name="distanceKm"
              type="number"
              inputMode="decimal"
              step="0.1"
              min={0}
              defaultValue={hike?.distanceKm ?? ""}
              className={inputClass(err("distanceKm"))}
            />
          </Field>

          <Field label={t.elevation} name="elevationGainM" error={err("elevationGainM")}>
            <input
              id="elevationGainM"
              name="elevationGainM"
              type="number"
              inputMode="numeric"
              min={0}
              defaultValue={hike?.elevationGainM ?? ""}
              className={inputClass(err("elevationGainM"))}
            />
          </Field>

          <Field label={t.hours} name="durationHours" error={err("durationHours")}>
            <input
              id="durationHours"
              name="durationHours"
              type="number"
              inputMode="decimal"
              step="0.5"
              min={0}
              defaultValue={hike?.durationHours ?? ""}
              className={inputClass(err("durationHours"))}
            />
          </Field>
        </div>

        <Field
          label={t.description}
          name="description"
          error={err("description")}
          hint={t.descriptionHint}
        >
          <textarea
            id="description"
            name="description"
            rows={6}
            defaultValue={hike?.description ?? ""}
            className={inputClass(err("description"))}
          />
        </Field>

      </FormSection>

      <FormSection title={t.sectionWhen}>
        <Field
          label={t.startsAt}
          name="startsAtLocal"
          error={err("startsAtLocal")}
          hint={t.startsAtHint}
          required
        >
          <input
            id="startsAtLocal"
            name="startsAtLocal"
            type="datetime-local"
            required
            defaultValue={startsAtLocal}
            className={inputClass(err("startsAtLocal"))}
          />
        </Field>

        <Field
          label={t.meetingPoint}
          name="meetingPoint"
          error={err("meetingPoint")}
          hint={t.meetingPointHint}
        >
          <input
            id="meetingPoint"
            name="meetingPoint"
            defaultValue={meetingPoint}
            placeholder={t.meetingPointPlaceholder}
            className={inputClass(err("meetingPoint"))}
          />
        </Field>

        <Field
          label={t.mapUrl}
          name="meetingPointUrl"
          error={err("meetingPointUrl")}
          hint={t.mapUrlHint}
        >
          <input
            id="meetingPointUrl"
            name="meetingPointUrl"
            type="url"
            inputMode="url"
            defaultValue={meetingPointUrl}
            className={inputClass(err("meetingPointUrl"))}
          />
        </Field>

      </FormSection>

      <FormSection title={t.sectionSignup}>
        <div className="grid gap-6 sm:grid-cols-2 sm:gap-4">
          <Field
            label={t.opensAt}
            hint={t.opensAtHint}
            name="registrationOpensAtLocal"
            error={err("registrationOpensAtLocal")}
          >
            <input
              id="registrationOpensAtLocal"
              name="registrationOpensAtLocal"
              type="datetime-local"
              defaultValue={registrationOpensAtLocal}
              className={inputClass(err("registrationOpensAtLocal"))}
            />
          </Field>

          <Field
            label={t.closesAt}
            hint={t.closesAtHint}
            name="registrationClosesAtLocal"
            error={err("registrationClosesAtLocal")}
          >
            <input
              id="registrationClosesAtLocal"
              name="registrationClosesAtLocal"
              type="datetime-local"
              defaultValue={registrationClosesAtLocal}
              className={inputClass(err("registrationClosesAtLocal"))}
            />
          </Field>
        </div>

      </FormSection>

      <FormSection
        title={t.sectionWeather}
        hint={t.weatherHint}
      >
        {/* Точка маршрута, а не сбора: сбор в городе, на 800 м, и прогноз по
            нему покажет городскую погоду вместо горной. */}
        <Field
          label={t.routePoint}
          name="routePoint"
          error={err("routePoint")}
          hint={t.routePointHint}
        >
          <input
            id="routePoint"
            name="routePoint"
            inputMode="decimal"
            defaultValue={
              hike?.routeLat !== null && hike?.routeLat !== undefined && hike.routeLon !== null
                ? formatRoutePoint({ lat: hike.routeLat, lon: hike.routeLon })
                : ""
            }
            placeholder="43.12345, 76.98765"
            className={inputClass(err("routePoint"))}
          />
        </Field>

        <Field
          label={t.altitude}
          name="routeAltitudeM"
          error={err("routeAltitudeM")}
          hint={t.altitudeHint}
        >
          <input
            id="routeAltitudeM"
            name="routeAltitudeM"
            type="number"
            inputMode="numeric"
            min={0}
            defaultValue={hike?.routeAltitudeM ?? ""}
            placeholder="2800"
            className={inputClass(err("routeAltitudeM"))}
          />
        </Field>

      </FormSection>

      <FormSection title={t.sectionCost}>
        <div className="grid gap-6 sm:grid-cols-2 sm:gap-4">
          <Field label={t.cost} name="costAmount" error={err("costAmount")}>
            <input
              id="costAmount"
              name="costAmount"
              type="number"
              inputMode="numeric"
              min={0}
              defaultValue={hike?.costAmount ?? ""}
              className={inputClass(err("costAmount"))}
            />
          </Field>

          <Field label={t.costNote} name="costNote" error={err("costNote")}>
            <input
              id="costNote"
              name="costNote"
              defaultValue={hike?.costNote ?? ""}
              placeholder={t.costNotePlaceholder}
              className={inputClass(err("costNote"))}
            />
          </Field>
        </div>

      </FormSection>

      <button
        type="submit"
        disabled={pending}
        className={buttonClass({ variant: "primary", block: true })}
      >
        {pending ? common.saving : hike ? common.save : t.createDraft}
      </button>

      {!hike && (
        <p className="text-sm text-fg-muted">{t.draftNote}</p>
      )}
    </form>
  );
}

/** Отступ здесь, а не в fieldClass: поле всегда идёт под своей подписью. */
function inputClass(error?: string): string {
  return `mt-2 ${fieldClass(Boolean(error))}`;
}

function Field({
  label,
  name,
  error,
  hint,
  required,
  children,
}: {
  label: string;
  name: string;
  error?: string;
  hint?: string;
  required?: boolean;
  children: React.ReactNode;
}) {
  return (
    <div>
      <label htmlFor={name} className="block text-sm font-medium">
        {label}
        {required && <span className="text-fg-muted"> *</span>}
      </label>
      {children}
      {hint && !error && <p className="mt-1 text-sm text-fg-muted">{hint}</p>}
      {error && (
        <p role="alert" className="mt-1 text-sm text-danger">
          {error}
        </p>
      )}
    </div>
  );
}

/** Блок формы: заголовок, необязательная строка пояснения и поля. */
function FormSection({
  title,
  hint,
  children,
}: {
  title: string;
  hint?: string;
  children: React.ReactNode;
}) {
  return (
    <section className="flex flex-col gap-6">
      <div>
        <h2 className="text-lg font-bold">{title}</h2>
        {hint && <p className="mt-1 text-sm text-fg-muted">{hint}</p>}
      </div>
      {children}
    </section>
  );
}
