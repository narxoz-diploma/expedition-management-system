"use client";

import { usePathname, useSearchParams } from "next/navigation";
import { useEffect, useRef } from "react";

import { pathWithoutLocale } from "@/lib/i18n/locales";

// Растёт быстро в начале и почти встаёт к 90%: честного прогресса у нас нет,
// есть только «идёт». До края полоска доходит лишь тогда, когда страница
// уже приехала, иначе за полной полосой следовало бы пустое ожидание.
const GROW ="transform 4s cubic-bezier(0.15, 0.85, 0.25, 1)";
const FINISH = "transform 0.2s ease-out, opacity 0.3s ease 0.2s";

/**
 * Полоска на нижней границе шапки, пока идёт переход.
 *
 * Между нажатием и новой страницей проходит около 0,4 секунды (замеры — в
 * docs/PERF.md), а порог, за которым человек перестаёт связывать нажатие с
 * результатом, примерно 0,3. Без отклика в этом промежутке не происходит
 * ничего, и непонятно, засчиталось ли касание.
 *
 * Слушаем клики по ссылкам, а не состояние роутера: в App Router нет событий
 * навигации, а `useLinkStatus` знает только про свою ссылку. Ловим на фазе
 * погружения, чтобы успеть раньше, чем обработчик ссылки уведёт страницу.
 *
 * Приезд страницы узнаём по адресу вместе с query. Раньше смотрели только на
 * путь, и вкладка «Прошедшие» (`/hikes?tab=past`) оставляла полоску висеть на
 * 90% до страховочного таймера: путь не менялся, гасить было нечему.
 *
 * Стили ставятся прямо в DOM, а не через состояние: по приезде полоска
 * дотягивается до конца от того места, где была, и гаснет. Переход CSS
 * считает это сам, а через перерисовку с новой анимацией она прыгала бы.
 */
export function NavProgress() {
  // Без приставки языка: usePathname() после rewrite в proxy может отдавать
  // внутренний /ru/…, а location.pathname — адрес из браузера.
  const address = `${pathWithoutLocale(usePathname())}?${useSearchParams()}`;
  const bar = useRef<HTMLSpanElement>(null);
  const running = useRef(false);
  const stuck = useRef(0);

  useEffect(() => {
    finish(bar.current, running, stuck);
  }, [address]);

  useEffect(() => {
    function onClick(event: MouseEvent) {
      // Клик с модификатором или не левой кнопкой открывает вкладку, а не
      // уводит эту страницу.
      if (
        event.defaultPrevented ||
        event.button !== 0 ||
        event.metaKey ||
        event.ctrlKey ||
        event.shiftKey ||
        event.altKey
      ) {
        return;
      }

      const link = (event.target as Element | null)?.closest?.("a");
      if (!link) return;

      // Скачивание файла страницу не меняет: адрес останется прежним, и
      // погасить полоску будет нечему. Такие ссылки помечены в разметке.
      if (link.hasAttribute("data-no-progress")) return;
      if (link.hasAttribute("download") || link.target === "_blank") return;

      // `link.href` не гарантированно валиден: «на карте» строится из
      // свободного текста. Полоска — украшение, и падать из-за чужой опечатки
      // в ссылке ей нельзя (найдено 7 сентября 2026: SyntaxError у new URL()
      // валил всю страницу в error.tsx).
      let url: URL;
      try {
        url = new URL(link.href, location.href);
      } catch {
        return;
      }
      if (url.origin !== location.origin) return;
      if (url.pathname === location.pathname && url.search === location.search) {
        return;
      }

      start(bar.current, running);
      // Страховка: если переход не состоялся, адрес не сменится. Десять
      // секунд заведомо больше любого честного перехода.
      window.clearTimeout(stuck.current);
      stuck.current = window.setTimeout(() => finish(bar.current, running, stuck), 10_000);
    }

    document.addEventListener("click", onClick, { capture: true });
    return () => {
      window.clearTimeout(stuck.current);
      document.removeEventListener("click", onClick, { capture: true });
    };
  }, []);

  return (
    <span
      ref={bar}
      aria-hidden
      className="pointer-events-none absolute inset-x-0 bottom-0 h-0.5 origin-left scale-x-0 bg-accent-500 opacity-0"
    />
  );
}

function start(el: HTMLSpanElement | null, running: { current: boolean }) {
  if (!el) return;
  running.current = true;
  el.style.transition = "none";
  el.style.transform = "scaleX(0)";
  el.style.opacity = "1";
  // Чтение раскладки фиксирует нулевую ширину, иначе браузер склеит два
  // присваивания и рост начнётся не с нуля.
  void el.offsetWidth;
  el.style.transition = GROW;
  el.style.transform = "scaleX(0.9)";
}

function finish(
  el: HTMLSpanElement | null,
  running: { current: boolean },
  stuck: { current: number },
) {
  window.clearTimeout(stuck.current);
  if (!el || !running.current) return;
  running.current = false;
  el.style.transition = FINISH;
  el.style.transform = "scaleX(1)";
  el.style.opacity = "0";
}
