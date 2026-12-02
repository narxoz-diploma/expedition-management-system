import { cache } from "react";

import { api } from "@/lib/api/server";

import { chatRoster, type ChatRoster, type ChatStatus } from "./chat-roster.ts";

/**
 * Состав похода для сборки чата в WhatsApp.
 *
 * Отдельным запросом, а не через getRoster(): тому нужны снаряжение, отметки
 * явки и экстренные контакты, а здесь достаточно имени и номера — зато нужны
 * отменённые записи, которые getRoster отбрасывает намеренно.
 *
 * Проверки прав здесь нет: политики RLS отдают чужие записи только лидеру
 * этого похода, и забытая проверка вернёт пустоту, а не чужие телефоны.
 */
export const getChatRoster = cache(async function getChatRoster(
  hikeId: string,
  viewerId: string,
): Promise<ChatRoster> {
  const rows = await api<
    {
      userId: string;
      fullName: string;
      phone: string | null;
      status: "confirmed" | "waitlist" | "cancelled";
      asLeader: boolean;
      chatStatus: ChatStatus | null;
      chatStatusAt: string | null;
      promotedAt: string | null;
      createdAt: string;
      cancelledAt: string | null;
    }[]
  >(`/events/${hikeId}/chat-roster`);

  return chatRoster(
    rows.map((row) => ({
      userId: row.userId,
      fullName: row.fullName,
      phone: row.phone,
      status: row.status,
      asLeader: row.asLeader,
      chatStatus: row.chatStatus,
      chatStatusAt: row.chatStatusAt,
      promotedAt: row.promotedAt,
      createdAt: row.createdAt,
      cancelledAt: row.cancelledAt,
    })),
    viewerId,
  );
});
