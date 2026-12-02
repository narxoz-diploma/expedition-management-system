import { cache } from "react";

import { loadTeam, type PublicLeader } from "@/lib/club-stats";
import { listPastHikes, listUpcomingHikes } from "@/lib/hikes/queries";
import type { Hike } from "@/lib/hikes/types";
import { getCurrentProfile } from "@/lib/profile";

export type TeamMember = PublicLeader & {
  /** Ближайшие опубликованные походы, которые человек ведёт. */
  upcoming: Hike[];
  /** Последние прошедшие, не больше трёх. */
  recent: Hike[];
};

const RECENT_LIMIT = 3;

/**
 * Команда клуба для страницы /team.
 *
 * Общего «провёл N походов» здесь нет намеренно: прошедшие походы читаются с
 * потолком (listPastHikes, 50 штук), и число из обрезанной выборки молча
 * врало бы у самых опытных — ровно у тех, ради кого его показывают. Три
 * последних похода по этой выборке честны всегда.
 */
export const listTeam = cache(async function listTeam(): Promise<TeamMember[]> {
  const [team, upcoming, past] = await Promise.all([loadTeam(), listUpcomingHikes(), listPastHikes()]);

  return team.map((leader) => {
    const mine = new Set(leader.eventIds);
    return {
      ...leader,
      upcoming: upcoming.filter((hike) => mine.has(hike.id)),
      // Повторы одного маршрута в карточке не нужны: «был на Кок-Жайляу»
      // говорит о человеке столько же, сколько «был трижды».
      recent: past
        .filter((hike) => hike.status === "completed" && mine.has(hike.id))
        .filter(
          (hike, index, list) =>
            list.findIndex(
              (other) => (other.routeName ?? other.title) === (hike.routeName ?? hike.title),
            ) === index,
        )
        .slice(0, RECENT_LIMIT),
    };
  });
});

export async function getMyTeamCard(): Promise<{ bio: string; instagram: string }> {
  const profile = await getCurrentProfile();
  return { bio: profile?.bio ?? "", instagram: profile?.instagram ?? "" };
}
