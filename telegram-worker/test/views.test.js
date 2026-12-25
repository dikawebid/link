import { test, beforeEach } from "node:test";
import assert from "node:assert/strict";
import worker from "../src/index.js";
import { _resetViewsMemory, allowedOrigins } from "../src/views.js";

function fakeKV() {
  const m = new Map();
  return {
    m,
    async get(k) { return m.has(k) ? m.get(k).v : null; },
    async put(k, v, opts = {}) { m.set(k, { v, metadata: opts.metadata }); },
    async list({ prefix = "" } = {}) {
      return { keys: [...m.keys()].filter((k) => k.startsWith(prefix)).map((name) => ({ name, metadata: m.get(name).metadata })), list_complete: true };
    },
  };
}

const UA = "Mozilla/5.0 (X11; Linux x86_64) Firefox/140.0";
let env;
beforeEach(() => {
  _resetViewsMemory();
  env = { SITE_URL: "https://dika.web.id/link/", VIEWS: fakeKV() };
});

function hit(slug, { origin = "https://dika.web.id", ua = UA, ip = "1.2.3.4", method = "POST" } = {}) {
  const headers = { "user-agent": ua, "cf-connecting-ip": ip };
  if (origin) headers.origin = origin;
  return worker.fetch(new Request(`https://w.example/hit/${slug}`, { method, headers }), env);
}

test("allowed origins default to SITE_URL host, http and https", () => {
  assert.deepEqual(allowedOrigins({ SITE_URL: "https://dika.web.id/link/" }), ["https://dika.web.id", "http://dika.web.id"]);
  assert.deepEqual(allowedOrigins({ SITE_URL: "x", VIEWS_ALLOWED_ORIGINS: "https://a.test/, https://b.test" }), ["https://a.test", "https://b.test"]);
});

test("a hit is counted once per visitor per day", async () => {
  let res = await hit("pectin");
  assert.equal(res.status, 200);
  assert.deepEqual(await res.json(), { counted: true, views: 1 });
  assert.equal(res.headers.get("access-control-allow-origin"), "https://dika.web.id");

  res = await hit("pectin");
  assert.equal((await res.json()).counted, false);

  res = await hit("pectin", { ip: "5.6.7.8" });
  assert.equal((await res.json()).views, 2);
  res = await hit("once-home", { origin: "http://dika.web.id" });
  assert.equal((await res.json()).views, 1);
  assert.equal(env.VIEWS.m.get("views:pectin").v, "2");
  assert.deepEqual(env.VIEWS.m.get("views:pectin").metadata, { n: 2 });
});

test("bots, foreign origins, bad slugs and GET are not counted", async () => {
  assert.equal((await hit("pectin", { ua: "Googlebot/2.1" })).status, 202);
  assert.equal((await hit("pectin", { ua: "" })).status, 202);
  assert.equal((await hit("pectin", { origin: "https://evil.test" })).status, 403);
  assert.equal((await hit("pectin", { origin: "" })).status, 403);
  assert.equal((await hit("..%2Fsecret")).status, 400);
  assert.equal((await hit("Pectin")).status, 400);
  assert.equal((await hit("pectin", { method: "GET" })).status, 405);
  assert.equal(env.VIEWS.m.size, 0);
});

test("/views returns all counts with CORS", async () => {
  await hit("pectin");
  await hit("pectin", { ip: "9.9.9.9" });
  await hit("once-home");
  const res = await worker.fetch(new Request("https://w.example/views", { headers: { origin: "https://dika.web.id" } }), env);
  assert.equal(res.status, 200);
  assert.equal(res.headers.get("access-control-allow-origin"), "https://dika.web.id");
  const body = await res.json();
  assert.deepEqual(body.views, { pectin: 2, "once-home": 1 });
  const other = await worker.fetch(new Request("https://w.example/views"), env);
  assert.equal(other.headers.get("access-control-allow-origin"), "*");
});

test("without the VIEWS binding both routes are off", async () => {
  delete env.VIEWS;
  assert.equal((await hit("pectin")).status, 404);
  const res = await worker.fetch(new Request("https://w.example/views"), env);
  assert.equal(res.status, 404);
  // Other paths still go to the form (503 here because FORM_PASSWORD is empty)
  const form = await worker.fetch(new Request("https://w.example/"), env);
  assert.match(form.headers.get("content-type") || "", /html/);
});

test("preflight answers with CORS headers", async () => {
  const res = await worker.fetch(new Request("https://w.example/hit/pectin", { method: "OPTIONS", headers: { origin: "https://dika.web.id" } }), env);
  assert.equal(res.status, 204);
  assert.match(res.headers.get("access-control-allow-methods"), /POST/);
});
