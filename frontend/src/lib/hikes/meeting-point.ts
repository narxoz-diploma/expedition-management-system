import { cache } from "react";

import { api } from "@/lib/api/server";

export type MeetingPoint = {
  /** Можно ли показывать место: записан с местом или лидер события. */
  visible: boolean;
  point: string | null;
  url: string | null;
};

/**
 * Место сбора. Решение «видно или нет» принимает бэкэнд: адрес и время у
 * подъезда не для всех, кто открыл ссылку, и поле вообще не уходит в ответ
 * посторонним.
 */
export const getMeetingPoint = cache(async function getMeetingPoint(hikeId: string): Promise<MeetingPoint> {
  return api<MeetingPoint>(`/events/${hikeId}/meeting-point`);
});
