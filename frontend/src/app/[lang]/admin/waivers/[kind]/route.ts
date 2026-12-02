import { NextResponse } from "next/server";

import { isWaiverKind } from "@/lib/hikes/waiver";
import { getCurrentProfile } from "@/lib/profile";
import { getWaiverForms } from "@/lib/waiver-forms";

/** Посмотреть загруженный бланк из админки: перенаправление на сам файл. */
export async function GET(request: Request, { params }: { params: Promise<{ kind: string }> }) {
  const { kind } = await params;
  const back = NextResponse.redirect(new URL("/admin/waivers", request.url));

  const profile = await getCurrentProfile();
  if (profile?.role !== "leader" && profile?.role !== "admin") {
    return NextResponse.redirect(new URL("/login?next=/admin/waivers", request.url));
  }
  if (!isWaiverKind(kind)) return back;

  const url = (await getWaiverForms())[kind];
  return url ? NextResponse.redirect(new URL(url, request.url)) : back;
}
