// Run inside the disposable security Compose project.
import assert from "node:assert/strict";

const auth = "http://auth:8080";
const api = "http://api:8080";
const frontend = "http://gateway:13000";
const redirectUri = "https://example.invalid/callback";
const clientSecret = "consent-regression-client";
const request = (url: string, init?: RequestInit) =>
  fetch(url, { ...init, redirect: "manual" });
const post = (url: string, body: object, headers?: Record<string, string>) =>
  request(url, {
    method: "POST",
    headers: { "content-type": "application/json", ...headers },
    body: JSON.stringify(body),
  });

async function signIn() {
  const response = await post(`${auth}/internal/authentication`, {
    type: "password",
    username: "test",
    password: "testpassword",
  });
  assert.equal(response.status, 200);
  const { session_jwt: token } = await response.json();
  const { sub, user_id: userId } = JSON.parse(
    Buffer.from(token.split(".")[1], "base64url").toString(),
  );
  return { token, userId, sessionId: sub.slice(4) };
}

function redirectLocation(response: Response, base: string) {
  assert.ok(response.status >= 300 && response.status < 400, `expected redirect, got ${response.status}`);
  const location = response.headers.get("location");
  assert.ok(location);
  return new URL(location, base);
}

const firstSession = await signIn();
const app = await post(`${api}/applications`, {
  name: "Consent regression",
  client_secret: clientSecret,
  user_id: firstSession.userId,
}, { authorization: `Bearer ${firstSession.token}` });
assert.equal(app.status, 201);
const { id: clientId } = await app.json();
const uri = await post(`${api}/applications/${clientId}/redirect_uris`, { uri: redirectUri }, {
  authorization: `Bearer ${firstSession.token}`,
});
assert.equal(uri.status, 201);

async function authorize(scope = "openid profile", prompt?: string) {
  const query = new URLSearchParams({
    client_id: clientId,
    response_type: "code",
    redirect_uri: redirectUri,
    scope,
    state: "consent-regression",
  });
  if (prompt) query.set("prompt", prompt);
  const location = redirectLocation(await request(`${auth}/authorization?${query}`), frontend);
  const requestId = location.searchParams.get("auth_request_id");
  assert.ok(requestId);
  return { requestId, page: `${frontend}${location.pathname}${location.search}` };
}

const view = (page: string, token: string) =>
  request(page, { headers: { cookie: `session_jwt=${token}` } });
async function expectConsentPage(page: string, token: string) {
  const response = await view(page, token);
  assert.equal(response.status, 200);
  assert.match(await response.text(), /アクセスを許可しますか/);
}

const initial = await authorize();
await expectConsentPage(initial.page, firstSession.token);
const consent = await request(`${auth}/authorization`, {
  method: "POST",
  body: new URLSearchParams({
    auth_request_id: initial.requestId,
    session_jwt: firstSession.token,
  }),
});
assert.equal(consent.status, 303);
assert.equal(consent.headers.get("cache-control"), "no-store");
assert.equal(redirectLocation(consent, auth).pathname, "/consented");
const firstConsented = redirectLocation(consent, auth);
const firstCallbackResponse = await request(`${auth}${firstConsented.pathname}${firstConsented.search}`);
assert.equal(firstCallbackResponse.status, 302);
assert.equal(firstCallbackResponse.headers.get("cache-control"), "no-store");
const firstCode = redirectLocation(firstCallbackResponse, auth).searchParams.get("code");
assert.ok(firstCode);
const revokedRequest = await authorize();

const endSession = await request(`${auth}/internal/sessions/${firstSession.sessionId}`, {
  method: "DELETE",
  headers: { cookie: `session_jwt=${firstSession.token}` },
});
assert.equal(endSession.status, 204);
const rejectedConsent = await request(`${auth}/authorization`, {
  method: "POST",
  body: new URLSearchParams({
    auth_request_id: revokedRequest.requestId,
    session_jwt: firstSession.token,
  }),
});
assert.equal(redirectLocation(rejectedConsent, auth).pathname, "/signin");
const revokedExchange = await request(`${auth}/token`, {
  method: "POST",
  body: new URLSearchParams({
    grant_type: "authorization_code",
    client_id: clientId,
    client_secret: clientSecret,
    redirect_uri: redirectUri,
    code: firstCode,
  }),
});
assert.equal(revokedExchange.status, 400);
assert.equal(revokedExchange.headers.get("cache-control"), "no-store");
assert.equal((await revokedExchange.json()).error, "invalid_grant");
const afterSignIn = await authorize("openid");
assert.equal(redirectLocation(await view(afterSignIn.page, firstSession.token), frontend).pathname, "/signin");

const secondSession = await signIn();
assert.notEqual(secondSession.sessionId, firstSession.sessionId);
const completed = redirectLocation(await view(afterSignIn.page, secondSession.token), frontend);
assert.equal(completed.pathname, "/consented");
const callback = redirectLocation(await request(`${auth}${completed.pathname}${completed.search}`), auth);
assert.equal(callback.searchParams.get("state"), "consent-regression");
const code = callback.searchParams.get("code");
assert.ok(code);
const exchangeCode = () => request(`${auth}/token`, {
  method: "POST",
  body: new URLSearchParams({
    grant_type: "authorization_code",
    client_id: clientId,
    client_secret: clientSecret,
    redirect_uri: redirectUri,
    code,
  }),
});
// Race two redemptions with a saved-consent retry for the same request.
const [first, second, retry] = await Promise.all([
  exchangeCode(),
  exchangeCode(),
  request(`${auth}/internal/auth-requests/${afterSignIn.requestId}/consented`, {
    method: "POST",
    headers: { authorization: `Bearer ${secondSession.token}` },
  }),
]);
assert.equal(retry.status, 400);
const [exchange, duplicate] = [first, second].sort((a, b) => a.status - b.status);
assert.equal(exchange.status, 200);
assert.equal(duplicate.status, 400);
assert.equal((await duplicate.json()).error, "invalid_grant");
assert.equal(exchange.headers.get("cache-control"), "no-store");
assert.ok((await exchange.json()).access_token);

await expectConsentPage((await authorize("openid profile", "consent")).page, secondSession.token);
await expectConsentPage((await authorize("openid profile email")).page, secondSession.token);
const silent = await authorize("openid profile email", "none");
const denied = redirectLocation(await view(silent.page, secondSession.token), frontend);
assert.equal(denied.searchParams.get("error"), "consent_required");
assert.equal(denied.searchParams.get("state"), "consent-regression");

console.log("PASS: saved consent survives session replacement, the code exchanges, and new scopes or forced consent require approval");
