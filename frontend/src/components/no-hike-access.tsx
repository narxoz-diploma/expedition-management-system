import Link from "@/components/link";

import { buttonClass, calloutClass } from "@/components/ui";
import { fill, getDictionary, type Dictionary } from "@/lib/i18n/dictionary";
import { getLocale } from "@/lib/i18n/server";

/**
 * «Это не твой поход» вместо молчаливого редиректа.
 *
 * Раньше лидер, не входящий в состав чужого похода, нажимал «Править» и просто
 * оказывался обратно в списке — без единого слова о том, что произошло.
 * Догадаться, что дело в правах, а не в поломке, было неоткуда.
 *
 * Прятать кнопку вместо этого не годится: скрытая кнопка оставляет человека в
 * тех же догадках, просто тише. Лучше сказать, кто ведёт поход, — тогда видно
 * и что делать дальше: написать этому человеку.
 */
export async function NoHikeAccess({
  what,
  leaderNames,
}: {
  /** Что именно недоступно: править поход, смотреть группу и так далее. */
  what: keyof Dictionary["admin"]["noAccess"]["what"];
  leaderNames: string[];
}) {
  const dict = getDictionary(await getLocale()).admin;
  const t = dict.noAccess;
  return (
    <main className="mx-auto w-full max-w-3xl px-6 py-10">
      <h1 className="text-2xl font-bold">{t.title}</h1>

      <div className={calloutClass({ tone: "warning", className: "mt-6" })}>
        <p className="font-medium text-fg">{t.what[what]}</p>
        <p className="mt-2 text-fg-muted">
          {leaderNames.length > 0 ? fill(t.ledBy, { names: leaderNames.join(", ") }) : t.noLeaders}
        </p>
        <Link href="/admin/hikes" className={buttonClass({ className: "mt-4" })}>
          {dict.common.allHikes}
        </Link>
      </div>
    </main>
  );
}
