import Link from "@/components/link";

import { getDictionary } from "@/lib/i18n/dictionary";
import { getLocale } from "@/lib/i18n/server";

/**
 * Подвал: ссылки и строка клуба.
 *
 * Ссылки здесь остаются, хотя у своих те же есть в меню аккаунта: гостю меню
 * не показывается, а правила и снаряжение — самое пересылаемое после карточки
 * похода. Но знака клуба тут быть не должно, он уже есть в закреплённой шапке,
 * которая никуда не уезжает: подвал со вторым логотипом оказывался пересказом
 * шапки, да ещё и крупнее её.
 *
 * До 15 сентября 2026 подвал был одной строкой с переносом, и на телефоне
 * ссылки рвались рваными кусками по левому краю, а сам он сливался со
 * страницей (замечание автора). Теперь это блок на поверхности карточки,
 * ссылки на телефоне — ровной сеткой в две колонки, на широком — в строку.
 */
export async function SiteFooter() {
  const t = getDictionary(await getLocale()).footer;

  return (
    <footer className="mt-auto border-t border-line bg-surface">
      {/* Нижний отступ с запасом под полоску жестов iPhone: без него
          последняя строка уходила под неё. */}
      <div className="mx-auto w-full max-w-3xl px-6 pt-6 pb-[max(1.5rem,env(safe-area-inset-bottom))] text-sm">
        {/* grid, а с sm — flex: одно свойство display, но вариант в стилях
            Tailwind идёт позже базовой утилиты и побеждает. */}
        {/* Сетка заполняется по столбцам (grid-flow-col): слева справочное —
            правила и снаряжение, справа про людей — команда и инстаграм
            (решение автора, 15 сентября 2026). Порядок разметки при этом
            годится и для строки на широком экране. */}
        <nav
          aria-label={t.navLabel}
          className="grid grid-flow-col grid-cols-2 grid-rows-2 gap-x-4 sm:flex sm:flex-wrap sm:gap-x-6"
        >
          {/* min-h-tap, а не h-tap: «Правила и безопасность» в половине
              экрана телефона переносится на две строки, и жёсткая высота
              наложила бы строки на соседнюю ссылку. */}
          <Link href="/rules" className="flex min-h-tap items-center text-fg-muted hover:text-fg">
            {t.rules}
          </Link>
          <Link href="/gear-guide" className="flex min-h-tap items-center text-fg-muted hover:text-fg">
            {t.gearGuide}
          </Link>
          <Link href="/team" className="flex min-h-tap items-center text-fg-muted hover:text-fg">
            {t.team}
          </Link>
          <Link href="/orgs" className="flex min-h-tap items-center text-fg-muted hover:text-fg">
            {t.orgs}
          </Link>
        </nav>

        <p className="mt-3 border-t border-line pt-4 text-center text-fg-subtle sm:text-left">
          {t.club}
        </p>
      </div>
    </footer>
  );
}
