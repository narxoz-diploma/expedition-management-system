import { cache } from "react";

import { api } from "@/lib/api/server";

import type { AttendanceResult } from "./attendance-progress.ts";

export type AttendancePerson = {
  userId: string;
  fullName: string;
  result: AttendanceResult | null;
};

/**
 * Состав похода для экрана явки: имя и отметка, больше ничего.
 *
 * Отдельным запросом, а не через getRoster(): тот тянет снаряжение,
 * экстренные контакты и телефоны — то есть ровно то, ради ненадобности чего
 * экран явки и вынесен из ростера. На точке сбора нужны имя и три кнопки.
 *
 * Идущие лидеры сюда не попадают, как и в ростере: явку им никто не
 * отмечает, их присутствие подтверждено тем, что они ведут.
 *
 * Проверки прав здесь нет: политики RLS отдают чужие записи только лидеру
 * этого похода, и забытая проверка вернёт пустоту, а не чужой состав. Но
 * страница всё равно проверяет доступ до вызова — пустой список выглядел бы
 * как «никто не записался», а это другая правда.
 */
export const getAttendanceRoster = cache(async function getAttendanceRoster(
  hikeId: string,
): Promise<AttendancePerson[]> {
  return api<AttendancePerson[]>(`/events/${hikeId}/attendance`);
});
