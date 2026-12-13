import { api, currentOrgSlug, orgPath } from "@/lib/api/server";

export const DASHBOARD_PERIODS = [3, 6, 12, 0] as const;
export type DashboardPeriod = (typeof DASHBOARD_PERIODS)[number];

export type AttendanceOutcome = "completed" | "turned_back" | "no_show" | "arrived" | "unmarked";

export type Dashboard = {
  months: DashboardPeriod;
  totals: {
    eventsHeld: number;
    eventsCancelled: number;
    participations: number;
    uniqueParticipants: number;
    newMembers: number;
    lateCancels: number;
    distanceKm: number;
    elevationM: number;
    personKm: number;
    fillPercent: number;
  };
  outcomes: { result: AttendanceOutcome; count: number }[];
  byMonth: { month: string; events: number; participants: number }[];
  categories: { category: number; events: number }[];
  routes: { route: string; events: number; participants: number }[];
  topParticipants: { fullName: string; count: number }[];
  leaders: { fullName: string; count: number }[];
  recent: {
    title: string;
    slug: string;
    startsAt: string;
    category: number;
    capacity: number;
    confirmed: number;
    completed: number;
    noShows: number;
    turnedBack: number;
  }[];
};

export function parsePeriod(value: string | undefined): DashboardPeriod {
  const n = Number(value);
  return (DASHBOARD_PERIODS as readonly number[]).includes(n) ? (n as DashboardPeriod) : 12;
}

/** Статистика проведённых событий текущей организации. Бэкэнд пускает только лидеров. */
export async function getDashboard(months: DashboardPeriod): Promise<Dashboard | null> {
  const org = await currentOrgSlug();
  if (!org) return null;
  return api<Dashboard>(orgPath(org, `/dashboard?months=${months}`));
}
