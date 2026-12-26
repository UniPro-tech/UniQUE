import { randomBytes } from "node:crypto";
import { NextRequest, NextResponse } from "next/server";

const uid = "[0-9A-HJKMNP-TV-Z]{26}";
const purpose = `(?:register|backup|password|password-enable|password-disable|totp-begin|totp-verify|totp-disable|(?:delete-key|end-session):${uid})`;
const allowed: Record<string, RegExp> = {
  GET: new RegExp(`^(?:backup-codes/${uid}|webauthn/(?:settings|credentials)/${uid})$`),
  PUT: new RegExp(`^webauthn/settings/${uid}$`),
  DELETE: new RegExp(`^webauthn/credentials/${uid}$`),
  POST: new RegExp(`^(?:backup-codes/${uid}/regenerate|security/(?:step/${purpose}|ceremony/(?:login|register))/(?:begin|finish))$`),
};

async function handle(req: NextRequest, ctx: { params: Promise<{parts: string[]}> }) {
  const path = (await ctx.params).parts.join("/");
  if (!allowed[req.method]?.test(path)) return new Response(null, {status:404});
  const origin = process.env.NEXT_PUBLIC_FRONTEND_URL;
  if (!origin || (req.method !== "GET" && req.headers.get("origin") !== new URL(origin).origin)) return new Response(null, {status:403});
  const login = path.startsWith("security/ceremony/login/");
  const sid = req.cookies.get("session_jwt")?.value;
  if (!login && !sid) return new Response(null, {status:401});
  const opts = {httpOnly:true,secure:new URL(origin).protocol === "https:",sameSite:"strict" as const,path:"/"};
  const headers = new Headers({"content-type":"application/json"});
	const userAgent=req.headers.get("user-agent");if(userAgent) headers.set("user-agent",userAgent);
  const cookies = ["session_jwt","security_approval"].flatMap(name => {
    const v = req.cookies.get(name)?.value;
    return v && /^[A-Za-z0-9_.-]+$/.test(v) ? [`${name}=${v}`] : [];
  });
  if (!login) headers.set("cookie",cookies.join("; "));
  const ceremony = req.headers.get("X-Ceremony"); if(ceremony && /^[\w-]{43}$/.test(ceremony)) headers.set("X-Ceremony",ceremony);
  const binding = login && path.endsWith("/begin") ? randomBytes(32).toString("base64url") : req.cookies.get("passkey_browser")?.value;
  if (login && binding) headers.set("X-Browser-Binding",binding);
  try {
    const body = req.body ? await req.text() : undefined;
    if (body && body.length > 256 * 1024) return new Response(null,{status:413});
    const r = await fetch(`${process.env.AUTH_API_URL}/internal/${path}`, {method:req.method,headers,body,cache:"no-store",redirect:"error",signal:AbortSignal.timeout(10000)});
    const respHeaders = {"Cache-Control":"no-store"};
    if (!r.ok || r.status === 204) return new Response(null,{status:r.status,headers:respHeaders});
    const data = await r.json();
    if (path.endsWith("/finish") && (login || path.startsWith("security/step/"))) {
      const value = login ? data.session_jwt : data.approval;
      if (typeof value !== "string" || !value) throw new Error("missing authentication result");
      const res = new NextResponse(null,{status:204,headers:respHeaders});
      if (login) {res.cookies.set("session_jwt",value,{...opts,sameSite:"lax"});res.cookies.delete("passkey_browser");}
      else res.cookies.set("security_approval",value,{...opts,maxAge:120});
      return res;
    }
    const res = NextResponse.json(data,{headers:respHeaders});
    if (login && binding) res.cookies.set("passkey_browser",binding,{...opts,maxAge:120});
    return res;
  } catch {return new Response(null,{status:502});}
}

export {handle as GET, handle as POST, handle as DELETE, handle as PUT};
