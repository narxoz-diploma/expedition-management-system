import { NextResponse } from "next/server";

import { getHikeBySlug } from "@/lib/hikes/queries";
import { isWaiverKind } from "@/lib/hikes/waiver";
import { getWaiverForms } from "@/lib/waiver-forms";

/**
 * Бланк расписки со страницы события. Бланк общий на организацию, поэтому
 * берётся у организации самого события, а не у той, что выбрана сейчас.
 */
export async function GET(request: Request, { params }: { params: Promise<{ slug: string; kind: string }> }) {
  const { slug, kind } = await params;
  const back = NextResponse.redirect(new URL(`/hikes/${slug}`, request.url));

  if (!isWaiverKind(kind)) return back;
  const hike = await getHikeBySlug(slug);
  if (!hike) return back;

  const url = (await getWaiverForms(hike.organizationSlug))[kind];
  return url ? NextResponse.redirect(new URL(url, request.url)) : back;
}
