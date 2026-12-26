import { NextResponse } from "next/server";

// This is a single login operation, not a proxy for arbitrary /internal paths.
export async function POST(request: Request) {
  const origin = process.env.NEXT_PUBLIC_FRONTEND_URL;
  if (!origin || request.headers.get("origin") !== new URL(origin).origin) {
    return new Response(null, { status: 403 });
  }
  if (request.headers.get("content-type")?.split(";")[0] !== "application/json") {
    return new Response(null, { status: 415 });
  }
  const input = await request.json().catch(() => null);
  if (typeof input?.username !== "string" || input.username.length > 50 ||
      typeof input?.code !== "string" || !/^[0-9a-f]{8}-[0-9a-f]{8}$/i.test(input.code.trim())) {
    return new Response(null, { status: 400 });
  }
  try {
    const upstream = await fetch(`${process.env.AUTH_API_URL}/internal/backup-codes/authenticate`, {
      method: "POST", headers: { "content-type": "application/json", "user-agent": request.headers.get("user-agent") ?? "" },
      body: JSON.stringify({ username: input.username, code: input.code.trim() }),
      cache: "no-store", redirect: "error", signal: AbortSignal.timeout(10000),
    });
    if (!upstream.ok) return new Response(null, { status: upstream.status === 401 ? 401 : 502 });
    const { session_jwt } = await upstream.json();
    if (typeof session_jwt !== "string" || !session_jwt) throw new Error("missing session");
    const res = new NextResponse(null, { status: 204, headers: { "Cache-Control": "no-store" } });
    res.cookies.set("session_jwt", session_jwt, { httpOnly: true, sameSite: "lax", secure: new URL(origin).protocol === "https:", path: "/" });
    return res;
  } catch {
    return new Response(null, { status: 502 });
  }
}
