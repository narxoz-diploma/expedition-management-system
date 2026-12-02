import { fetchMedia } from "@/lib/media";

export async function GET(_request: Request, { params }: { params: Promise<{ key: string[] }> }) {
  const { key } = await params;
  return (await fetchMedia(key.join("/"))) ?? new Response("Not found", { status: 404 });
}
