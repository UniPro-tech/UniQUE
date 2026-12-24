// Run inside the disposable security Compose project. Do not log credentials.
import assert from "node:assert/strict";

const auth = "http://auth:8080/internal";
const origin = process.env.NEXT_PUBLIC_FRONTEND_URL!;
const post = (url: string, body: object, headers: Record<string,string> = {}) =>
  fetch(url, { method: "POST", headers: { "content-type": "application/json", ...headers }, body: JSON.stringify(body), redirect: "error" });
const username = "test-user";
const login = await post(`${auth}/authentication`, { type: "password", username, password: "testpassword" });
assert.equal(login.status, 200);
const { session_jwt } = await login.json();
const { user_id } = JSON.parse(Buffer.from(session_jwt.split(".")[1], "base64url").toString());
const sessionCookie = `session_jwt=${session_jwt}`;
const issueUrl = `${auth}/backup-codes/${user_id}/regenerate`;
assert.equal((await post(issueUrl, {}, { cookie: sessionCookie })).status, 403);
const step = await post(`${auth}/security/step/backup/finish`, { secret: "testpassword" }, { cookie: sessionCookie });
assert.equal(step.status, 200);
const { approval } = await step.json();
const issue = await post(issueUrl, {}, { cookie: `${sessionCookie}; security_approval=${approval}` });
assert.equal(issue.status, 200);
const { codes } = await issue.json();
assert.equal(codes.length, 10);
const recover = (code: string, from = origin) => post("http://gateway:13000/api/auth/recovery", { username, code }, { origin: from });
assert.equal((await recover(codes[0], "https://other.example")).status, 403);
const accepted = await recover(codes[0]);
assert.equal(accepted.status, 204);
assert.equal(await accepted.text(), "");
const cookie = accepted.headers.get("set-cookie") ?? "";
assert.ok(cookie.startsWith("session_jwt=") && /;\s*httponly/i.test(cookie));
assert.equal((await recover(codes[0])).status, 401);
for (let i=1;i<8;i++) assert.equal((await recover(codes[0])).status, 401);
assert.equal((await recover(codes[1])).status, 401);
console.log("PASS: recovery through gateway, Origin, HttpOnly cookie, consumption and attempt limit");
