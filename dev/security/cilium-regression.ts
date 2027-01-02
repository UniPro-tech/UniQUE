// Run inside the Front Pod of a disposable Kubernetes deployment.
import assert from "node:assert/strict";

const id = "01KWMB8BJ6W895W6SJ6NMJSV17";
const backup = "http://auth/internal/backup-codes";

async function check(method: string, url: string, status: number, upstream: boolean) {
  const res = await fetch(url, { method, redirect: "error", signal: AbortSignal.timeout(5000) });
  await res.body?.cancel();
  assert.equal(res.status, status, `${method} ${url} returned ${res.status}`);
  assert.equal(res.headers.has("x-request-id"), upstream, `${method} ${url}: unexpected enforcement layer`);
}

// Empty requests must reach Auth only for the three supported operations.
await check("POST", `${backup}/authenticate`, 400, true);
await check("GET", `${backup}/${id}`, 401, true);
await check("POST", `${backup}/${id}/regenerate`, 401, true);
for (const method of ["GET", "PUT", "DELETE"]) {
  await check(method, `${backup}/authenticate`, 403, false);
}
await check("POST", `${backup}/${id}`, 403, false);
await check("GET", `${backup}/${id}/regenerate`, 403, false);
await check("POST", `${backup}/authenticate/regenerate`, 403, false);

for (const base of ["http://api/users", "http://api/applications", backup]) {
  for (const bad of [id.slice(1), id + "0", id.toLowerCase(), "8" + id.slice(1)]) {
    await check("GET", `${base}/${bad}`, 403, false);
  }
}
for (const letter of "ILOU") {
  const bad = id.slice(0, -1) + letter;
  await check("GET", `http://api/users/${bad}`, 403, true);
  await check("GET", `${backup}/${bad}`, 403, true);
  await check("POST", `${backup}/${bad}/regenerate`, 403, true);
}
console.log("PASS: Cilium method and path restrictions, API and Auth ULID checks");
