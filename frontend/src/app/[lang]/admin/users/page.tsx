import Link from "@/components/link";
import { Chip } from "@/components/chip";
import { DeleteProfileButton } from "@/components/delete-profile-button";
import { PlatformRoleToggle } from "@/components/platform-role-toggle";
import { buttonClass, cardClass, fieldClass } from "@/components/ui";
import { api } from "@/lib/api/server";
import { requirePlatformAdminPage } from "@/lib/auth-guards";
import { formatDate } from "@/lib/hikes/format";
import { fill, getDictionary } from "@/lib/i18n/dictionary";
import { getLocale } from "@/lib/i18n/server";

export async function generateMetadata() {
  return { title: getDictionary(await getLocale()).admin.users.title };
}

const PAGE_SIZE = 20;

type AdminUser = {
  id: string;
  email: string;
  fullName: string;
  platformRole: "user" | "admin";
  createdAt: string;
  organizations: number;
};

/**
 * Раздел админа платформы. Админ платформы не правит содержимое организаций
 * - это дело их админов, - а управляет людьми: роль на платформе и
 * удаление аккаунта.
 */
export default async function PlatformUsersPage({
  searchParams,
}: {
  searchParams: Promise<{ q?: string; page?: string }>;
}) {
  const me = await requirePlatformAdminPage();
  const locale = await getLocale();
  const dict = getDictionary(locale).admin;
  const t = dict.users;
  const params = await searchParams;
  const query = (params.q ?? "").trim().slice(0, 80);
  const page = Math.max(1, Number.parseInt(params.page ?? "1", 10) || 1);

  const search = new URLSearchParams({ limit: String(PAGE_SIZE), offset: String((page - 1) * PAGE_SIZE) });
  if (query) search.set("q", query);
  const result = await api<{ items: AdminUser[]; total: number }>(`/admin/users?${search}`);
  const pages = Math.max(1, Math.ceil(result.total / PAGE_SIZE));

  const pageHref = (n: number) => {
    const next = new URLSearchParams();
    if (query) next.set("q", query);
    if (n > 1) next.set("page", String(n));
    const rest = next.toString();
    return rest ? `/admin/users?${rest}` : "/admin/users";
  };

  return (
    <main className="mx-auto w-full max-w-3xl px-6 py-10">
      <h1 className="text-2xl font-bold">{t.title}</h1>
      <p className="mt-2 text-fg-muted">{fill(dict.common.found, { n: result.total })}</p>

      <form role="search" action="/admin/users" className="mt-6 flex gap-2">
        <label htmlFor="user-search" className="sr-only">
          {t.searchLabel}
        </label>
        <input
          id="user-search"
          name="q"
          type="search"
          defaultValue={query}
          placeholder={t.searchPlaceholder}
          maxLength={80}
          className={fieldClass()}
        />
        <button type="submit" className={buttonClass()}>
          {t.search}
        </button>
      </form>

      {result.items.length === 0 ? (
        <p className={cardClass({ className: "mt-6 text-fg-muted" })}>{t.empty}</p>
      ) : (
        <ul className="mt-6 flex flex-col gap-3">
          {result.items.map((user) => (
            <li key={user.id} className={cardClass({ dense: true })}>
              {/* Роль - чипом у имени, а действия - одним рядом внизу. Раньше
                  подпись роли и кнопка висели справа в разных строках, и
                  «Сделать админом» болталось в воздухе посреди карточки. */}
              <div className="flex flex-wrap items-center gap-2">
                <p className="mr-auto min-w-0 font-medium break-words text-fg">{user.fullName}</p>
                {user.platformRole === "admin" && <Chip tone="accent">{t.platformAdmin}</Chip>}
                {user.id === me.id && <Chip tone="outline">{t.you}</Chip>}
              </div>
              <p className="mt-1 break-words text-sm text-fg-muted">{user.email}</p>
              <p className="mt-1 text-sm text-fg-muted">
                {fill(t.since, { date: formatDate(user.createdAt, locale), n: user.organizations })}
              </p>
              {user.id !== me.id && (
                <div className="mt-4 flex flex-wrap items-start gap-2">
                  <PlatformRoleToggle userId={user.id} role={user.platformRole} t={dict.people} common={dict.common} />
                  <DeleteProfileButton userId={user.id} name={user.fullName} scope="account" t={dict.people} common={dict.common} />
                </div>
              )}
            </li>
          ))}
        </ul>
      )}

      {pages > 1 && (
        <nav className="mt-8 flex items-center justify-between gap-4" aria-label={dict.common.pages}>
          {page > 1 ? (
            <Link href={pageHref(page - 1)} className={buttonClass({ variant: "ghost" })}>
              {dict.common.back}
            </Link>
          ) : (
            <span />
          )}
          <span className="text-sm text-fg-muted">
            {fill(dict.common.page, { page, pages })}
          </span>
          {page < pages ? (
            <Link href={pageHref(page + 1)} className={buttonClass({ variant: "ghost" })}>
              {dict.common.next}
            </Link>
          ) : (
            <span />
          )}
        </nav>
      )}
    </main>
  );
}
