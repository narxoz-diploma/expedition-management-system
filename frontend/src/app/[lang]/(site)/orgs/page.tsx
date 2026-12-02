import type { Metadata } from "next";

import { selectOrganization } from "@/app/actions/orgs";
import Link from "@/components/link";
import { buttonClass, cardClass, fieldClass } from "@/components/ui";
import { fill, getDictionary } from "@/lib/i18n/dictionary";
import { getLocale } from "@/lib/i18n/server";
import { currentOrgSlug } from "@/lib/api/server";
import { listOrganizations } from "@/lib/org";
import { getCurrentProfile } from "@/lib/profile";

const PAGE_SIZE = 6;

export async function generateMetadata(): Promise<Metadata> {
  const t = getDictionary(await getLocale()).orgs;
  return { title: t.metaTitle };
}

/**
 * Каталог организаций: поиск, страницы, выбор текущей. Отсюда начинается
 * человек, пришедший на платформу без ссылки на конкретный клуб.
 */
export default async function OrganizationsPage({
  searchParams,
}: {
  searchParams: Promise<{ q?: string; page?: string }>;
}) {
  const params = await searchParams;
  const query = (params.q ?? "").trim().slice(0, 80);
  const page = Math.max(1, Number.parseInt(params.page ?? "1", 10) || 1);

  const [locale, current, profile, result] = await Promise.all([
    getLocale(),
    currentOrgSlug(),
    getCurrentProfile(),
    listOrganizations(query, PAGE_SIZE, (page - 1) * PAGE_SIZE),
  ]);
  const t = getDictionary(locale).orgs;
  const pages = Math.max(1, Math.ceil(result.total / PAGE_SIZE));

  const pageHref = (n: number) => {
    const search = new URLSearchParams();
    if (query) search.set("q", query);
    if (n > 1) search.set("page", String(n));
    const rest = search.toString();
    return rest ? `/orgs?${rest}` : "/orgs";
  };

  return (
    <main className="mx-auto w-full max-w-3xl px-6 py-10">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="text-3xl font-bold">{t.title}</h1>
          <p className="mt-3 max-w-xl text-fg-muted">{t.lead}</p>
        </div>
        <Link
          href={profile ? "/orgs/new" : "/login?next=/orgs/new"}
          className={buttonClass({ variant: "primary" })}
        >
          {t.create}
        </Link>
      </div>

      <form role="search" action="/orgs" className="mt-8 flex gap-2">
        <label htmlFor="org-search" className="sr-only">
          {t.searchLabel}
        </label>
        <input
          id="org-search"
          name="q"
          type="search"
          defaultValue={query}
          maxLength={80}
          placeholder={t.searchPlaceholder}
          className={fieldClass()}
        />
        <button type="submit" className={buttonClass()}>
          {t.search}
        </button>
      </form>

      <p className="mt-4 text-sm text-fg-muted" aria-live="polite">
        {fill(t.found, { n: result.total })}
      </p>

      {result.items.length === 0 ? (
        <div className={cardClass({ className: "mt-6" })}>
          <p className="text-fg-muted">{t.empty}</p>
        </div>
      ) : (
        <ul className="mt-6 flex flex-col gap-4">
          {result.items.map((org) => (
            <li key={org.id} className={cardClass()}>
              <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="min-w-0 flex-1">
                  <h2 className="text-xl font-semibold">{org.name}</h2>
                  {(org.city || org.address) && (
                    <p className="mt-1 text-sm break-words text-fg-muted">
                      {[org.city, org.address].filter(Boolean).join(", ")}
                    </p>
                  )}
                  {org.description && (
                    <p className="mt-3 line-clamp-3 break-words text-fg-muted">{org.description}</p>
                  )}
                  <p className="mt-3 text-sm text-fg-muted">
                    {fill(t.members, { n: org.membersCount })} · {fill(t.upcoming, { n: org.upcomingEvents })}
                  </p>
                </div>
                {org.slug === current ? (
                  <span className={buttonClass({ selected: true, size: "sm" })} aria-current="true">
                    {t.current}
                  </span>
                ) : (
                  <form action={selectOrganization.bind(null, org.slug)}>
                    <button type="submit" className={buttonClass({ size: "sm" })}>
                      {t.choose}
                    </button>
                  </form>
                )}
              </div>
            </li>
          ))}
        </ul>
      )}

      {pages > 1 && (
        <nav className="mt-8 flex items-center justify-between gap-4" aria-label={fill(t.page, { page, pages })}>
          {page > 1 ? (
            <Link href={pageHref(page - 1)} className={buttonClass({ variant: "ghost" })}>
              {t.prev}
            </Link>
          ) : (
            <span />
          )}
          <span className="text-sm text-fg-muted">{fill(t.page, { page, pages })}</span>
          {page < pages ? (
            <Link href={pageHref(page + 1)} className={buttonClass({ variant: "ghost" })}>
              {t.next}
            </Link>
          ) : (
            <span />
          )}
        </nav>
      )}
    </main>
  );
}
