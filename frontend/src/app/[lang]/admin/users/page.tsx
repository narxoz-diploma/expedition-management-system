import Link from "@/components/link";
import { DeleteProfileButton } from "@/components/delete-profile-button";
import { PlatformRoleToggle } from "@/components/platform-role-toggle";
import { buttonClass, cardClass, fieldClass } from "@/components/ui";
import { api } from "@/lib/api/server";
import { requirePlatformAdminPage } from "@/lib/auth-guards";
import { formatDate } from "@/lib/hikes/format";

export const metadata = { title: "Пользователи платформы" };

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
      <h1 className="text-2xl font-bold">Пользователи платформы</h1>
      <p className="mt-2 text-fg-muted">Найдено: {result.total}</p>

      <form role="search" action="/admin/users" className="mt-6 flex gap-2">
        <label htmlFor="user-search" className="sr-only">
          Поиск по имени и почте
        </label>
        <input
          id="user-search"
          name="q"
          type="search"
          defaultValue={query}
          placeholder="Имя или почта"
          maxLength={80}
          className={fieldClass()}
        />
        <button type="submit" className={buttonClass()}>
          Найти
        </button>
      </form>

      {result.items.length === 0 ? (
        <p className={cardClass({ className: "mt-6 text-fg-muted" })}>Никого не нашли.</p>
      ) : (
        <ul className="mt-6 flex flex-col gap-3">
          {result.items.map((user) => (
            <li key={user.id} className={cardClass({ dense: true })}>
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0">
                  <p className="font-medium text-fg">{user.fullName}</p>
                  <p className="mt-1 break-words text-sm text-fg-muted">{user.email}</p>
                  <p className="mt-1 text-sm text-fg-muted">
                    С {formatDate(user.createdAt)} · организаций: {user.organizations}
                  </p>
                </div>
                <PlatformRoleToggle userId={user.id} role={user.platformRole} self={user.id === me.id} />
              </div>
              {user.id !== me.id && (
                <div className="mt-3">
                  <DeleteProfileButton userId={user.id} name={user.fullName} scope="account" />
                </div>
              )}
            </li>
          ))}
        </ul>
      )}

      {pages > 1 && (
        <nav className="mt-8 flex items-center justify-between gap-4" aria-label="Страницы">
          {page > 1 ? (
            <Link href={pageHref(page - 1)} className={buttonClass({ variant: "ghost" })}>
              Назад
            </Link>
          ) : (
            <span />
          )}
          <span className="text-sm text-fg-muted">
            Страница {page} из {pages}
          </span>
          {page < pages ? (
            <Link href={pageHref(page + 1)} className={buttonClass({ variant: "ghost" })}>
              Дальше
            </Link>
          ) : (
            <span />
          )}
        </nav>
      )}
    </main>
  );
}
